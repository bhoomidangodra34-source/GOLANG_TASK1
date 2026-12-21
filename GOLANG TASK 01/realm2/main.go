package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

// ---------- 1. Structs ----------

type User struct {
	ID           bson.ObjectID `bson:"_id,omitempty"`
	Email        string        `bson:"email"`
	PasswordHash string        `bson:"password_hash"`
	Role         string        `bson:"role"`
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// ---------- 2. Globals ----------

var (
	jwtSecret []byte
	usersColl *mongo.Collection
)

type ctxKey string

const claimsKey ctxKey = "claims"

// ---------- 3. Response helpers ----------

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func sendSuccess(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, map[string]any{"success": true, "data": data})
}

func sendError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"success": false, "error": msg})
}

// ---------- 4. Token functions ----------

func generateToken(userID, role, tokenType string, ttl time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"type":    tokenType,
		"exp":     time.Now().Add(ttl).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func validateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return jwtSecret, nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// ---------- 5. Middleware ----------

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenString := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")

		claims, err := validateToken(tokenString)
		if err != nil || claims["type"] != "access" {
			sendError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		ctx := context.WithValue(r.Context(), claimsKey, claims)
		next(w, r.WithContext(ctx))
	}
}

func adminOnly(next http.HandlerFunc) http.HandlerFunc {
	return authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		claims := r.Context().Value(claimsKey).(jwt.MapClaims)
		if claims["role"] != "admin" {
			sendError(w, http.StatusForbidden, "admin only")
			return
		}
		next(w, r)
	})
}

// ---------- 6. Handlers ----------

func register(w http.ResponseWriter, r *http.Request) {
	var req credentials
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.Email == "" || len(req.Password) < 6 {
		sendError(w, http.StatusBadRequest, "email required and password must be at least 6 characters")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// email pehle se hai?
	err := usersColl.FindOne(ctx, bson.M{"email": req.Email}).Err()
	if err == nil {
		sendError(w, http.StatusConflict, "email already registered")
		return
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		sendError(w, http.StatusInternalServerError, "database error")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	u := User{Email: req.Email, PasswordHash: string(hash), Role: "user"}
	res, err := usersColl.InsertOne(ctx, u)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "could not create user")
		return
	}

	id := res.InsertedID.(bson.ObjectID)
	sendSuccess(w, http.StatusCreated, map[string]string{"id": id.Hex(), "email": u.Email})
}

func login(w http.ResponseWriter, r *http.Request) {
	var req credentials
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var u User
	err := usersColl.FindOne(ctx, bson.M{"email": req.Email}).Decode(&u)
	if err != nil {
		fmt.Println("Error finding user:", err)
		// email nahi mila ya password galat, dono ke liye same message
		sendError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password))
	if err != nil {
		sendError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	access, err := generateToken(u.ID.Hex(), u.Role, "access", 15*time.Minute)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "could not create token")
		return
	}
	refreshToken, err := generateToken(u.ID.Hex(), u.Role, "refresh", 7*24*time.Hour)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "could not create token")
		return
	}

	sendSuccess(w, http.StatusOK, map[string]string{
		"access_token":  access,
		"refresh_token": refreshToken,
	})
}

func refresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	claims, err := validateToken(req.RefreshToken)
	if err != nil || claims["type"] != "refresh" {
		sendError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}

	userID, ok1 := claims["user_id"].(string)
	role, ok2 := claims["role"].(string)
	if !ok1 || !ok2 {
		sendError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}

	access, err := generateToken(userID, role, "access", 15*time.Minute)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "could not create token")
		return
	}
	sendSuccess(w, http.StatusOK, map[string]string{"access_token": access})
}

func me(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(claimsKey).(jwt.MapClaims)
	sendSuccess(w, http.StatusOK, map[string]any{
		"user_id": claims["user_id"],
		"role":    claims["role"],
	})
}

func adminUsers(w http.ResponseWriter, r *http.Request) {
	sendSuccess(w, http.StatusOK, "welcome admin")
}

// ---------- 7. main ----------

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("could not load .env file")
	}
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) == 0 {
		log.Fatal("JWT_SECRET is empty")
	}

	client, err := mongo.Connect(options.Client().ApplyURI(os.Getenv("MONGO_URI")))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())
	usersColl = client.Database("authdb").Collection("users")

	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", register)
	mux.HandleFunc("POST /login", login)
	mux.HandleFunc("POST /refresh", refresh)
	mux.HandleFunc("GET /me", authMiddleware(me))
	mux.HandleFunc("GET /admin/users", adminOnly(adminUsers))

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
