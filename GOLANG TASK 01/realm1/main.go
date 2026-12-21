package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// ---------- Models ----------

type Student struct {
	ID     bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name   string        `bson:"name" json:"name"`
	Age    int           `bson:"age" json:"age"`
	Course string        `bson:"course" json:"course"`
}

// Response is the one JSON envelope used for every reply (Q1.4).
type Response struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

var studentsColl *mongo.Collection

// ---------- Response helpers ----------

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func sendSuccess(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, Response{Success: true, Data: data})
}

func sendError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, Response{Success: false, Error: msg})
}

// ---------- Handlers ----------

// POST /students
func createStudent(w http.ResponseWriter, r *http.Request) {
	var s Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		sendError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if s.Name == "" || s.Age <= 0 {
		sendError(w, http.StatusBadRequest, "name and valid age required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	res, err := studentsColl.InsertOne(ctx, s)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "could not save")
		return
	}

	s.ID = res.InsertedID.(bson.ObjectID)
	sendSuccess(w, http.StatusCreated, s)
}

// GET /students/{id}
func getStudent(w http.ResponseWriter, r *http.Request) {
	id, err := bson.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		sendError(w, http.StatusBadRequest, "invalid id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var s Student
	err = studentsColl.FindOne(ctx, bson.M{"_id": id}).Decode(&s)
	if errors.Is(err, mongo.ErrNoDocuments) {
		sendError(w, http.StatusNotFound, "student not found")
		return
	}
	if err != nil {
		sendError(w, http.StatusInternalServerError, "server error")
		return
	}

	sendSuccess(w, http.StatusOK, s)
}

// GET /students
func listStudents(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	cursor, err := studentsColl.Find(ctx, bson.M{})
	if err != nil {
		sendError(w, http.StatusInternalServerError, "could not fetch")
		return
	}

	var students []Student
	if err := cursor.All(ctx, &students); err != nil {
		sendError(w, http.StatusInternalServerError, "could not read")
		return
	}
	if students == nil {
		students = []Student{} // JSON [] instead of null
	}

	sendSuccess(w, http.StatusOK, students)
}

// PUT /students/{id}
func updateStudent(w http.ResponseWriter, r *http.Request) {
	id, err := bson.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		sendError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var s Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		sendError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if s.Name == "" || s.Age <= 0 {
		sendError(w, http.StatusBadRequest, "name and valid age required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	update := bson.M{"$set": bson.M{"name": s.Name, "age": s.Age, "course": s.Course}}
	res, err := studentsColl.UpdateOne(ctx, bson.M{"_id": id}, update)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "could not update")
		return
	}
	if res.MatchedCount == 0 {
		sendError(w, http.StatusNotFound, "student not found")
		return
	}

	s.ID = id
	sendSuccess(w, http.StatusOK, s)
}

// DELETE /students/{id}
func deleteStudent(w http.ResponseWriter, r *http.Request) {
	id, err := bson.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		sendError(w, http.StatusBadRequest, "invalid id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	res, err := studentsColl.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		sendError(w, http.StatusInternalServerError, "could not delete")
		return
	}
	if res.DeletedCount == 0 {
		sendError(w, http.StatusNotFound, "student not found")
		return
	}

	sendSuccess(w, http.StatusOK, map[string]string{"message": "student deleted"})
}

// ---------- main ----------

func main() {
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal(err)
	}
	studentsColl = client.Database("school").Collection("students")

	mux := http.NewServeMux()
	mux.HandleFunc("POST /students", createStudent)
	mux.HandleFunc("GET /students", listStudents)
	mux.HandleFunc("GET /students/{id}", getStudent)
	mux.HandleFunc("PUT /students/{id}", updateStudent)
	mux.HandleFunc("DELETE /students/{id}", deleteStudent)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
