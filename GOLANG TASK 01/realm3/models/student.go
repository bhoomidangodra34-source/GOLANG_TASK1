package models

import (
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Student struct {
	ID     bson.ObjectID `json:"id" bson:"_id,omitempty"`
	Name   string        `json:"name" bson:"name"`
	Age    int           `json:"age" bson:"age"`
	Course string        `json:"course" bson:"course"`
}

var (
	ErrNotFound     = errors.New("student not found")
	ErrInvalidID    = errors.New("invalid id")
	ErrInvalidInput = errors.New("name and valid age required")
)
