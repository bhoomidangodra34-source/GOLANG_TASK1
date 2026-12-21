package repositories

import (
	"context"
	"errors"
	"time"

	"layered-api/models"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type StudentRepository interface {
	Create(s models.Student) (models.Student, error)
	GetAll() ([]models.Student, error)
	GetByID(id string) (models.Student, error)
	Update(id string, s models.Student) (models.Student, error)
	Delete(id string) error
}

type mongoStudentRepo struct {
	coll *mongo.Collection
}

func NewStudentRepository(coll *mongo.Collection) StudentRepository {
	return &mongoStudentRepo{coll: coll}
}

func newCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 5*time.Second)
}

func (r *mongoStudentRepo) Create(s models.Student) (models.Student, error) {
	ctx, cancel := newCtx()
	defer cancel()

	s.ID = bson.NilObjectID
	res, err := r.coll.InsertOne(ctx, s)
	if err != nil {
		return models.Student{}, err
	}
	s.ID = res.InsertedID.(bson.ObjectID)
	return s, nil
}

func (r *mongoStudentRepo) GetAll() ([]models.Student, error) {
	ctx, cancel := newCtx()
	defer cancel()

	cur, err := r.coll.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var students []models.Student
	if err := cur.All(ctx, &students); err != nil {
		return nil, err
	}
	if students == nil {
		students = []models.Student{}
	}
	return students, nil
}

func (r *mongoStudentRepo) GetByID(id string) (models.Student, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return models.Student{}, models.ErrInvalidID
	}
	ctx, cancel := newCtx()
	defer cancel()

	var s models.Student
	err = r.coll.FindOne(ctx, bson.M{"_id": oid}).Decode(&s)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.Student{}, models.ErrNotFound
	}
	if err != nil {
		return models.Student{}, err
	}
	return s, nil
}

func (r *mongoStudentRepo) Update(id string, s models.Student) (models.Student, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return models.Student{}, models.ErrInvalidID
	}
	ctx, cancel := newCtx()
	defer cancel()

	update := bson.M{"$set": bson.M{"name": s.Name, "age": s.Age, "course": s.Course}}
	res, err := r.coll.UpdateOne(ctx, bson.M{"_id": oid}, update)
	if err != nil {
		return models.Student{}, err
	}
	if res.MatchedCount == 0 {
		return models.Student{}, models.ErrNotFound
	}
	s.ID = oid
	return s, nil
}

func (r *mongoStudentRepo) Delete(id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return models.ErrInvalidID
	}
	ctx, cancel := newCtx()
	defer cancel()

	res, err := r.coll.DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return models.ErrNotFound
	}
	return nil
}
