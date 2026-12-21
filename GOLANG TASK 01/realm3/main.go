package main

import (
	"context"
	"log"
	"net/http"

	"layered-api/handlers"
	"layered-api/repositories"
	"layered-api/services"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	coll := client.Database("school").Collection("students")

	repo := repositories.NewStudentRepository(coll)
	svc := services.NewStudentService(repo)
	h := handlers.NewStudentHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /students", h.Create)
	mux.HandleFunc("GET /students", h.GetAll)
	mux.HandleFunc("GET /students/{id}", h.GetByID)
	mux.HandleFunc("PUT /students/{id}", h.Update)
	mux.HandleFunc("DELETE /students/{id}", h.Delete)

	log.Println("Server running on :8081")
	log.Fatal(http.ListenAndServe(":8081", mux))
}
