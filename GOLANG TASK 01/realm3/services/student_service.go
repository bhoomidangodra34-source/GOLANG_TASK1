package services

import (
	"strings"

	"layered-api/models"
	"layered-api/repositories"
)

type StudentService interface {
	Create(s models.Student) (models.Student, error)
	GetAll() ([]models.Student, error)
	GetByID(id string) (models.Student, error)
	Update(id string, s models.Student) (models.Student, error)
	Delete(id string) error
}

type studentService struct {
	repo repositories.StudentRepository
}

func NewStudentService(repo repositories.StudentRepository) StudentService {
	return &studentService{repo: repo}
}

func validate(s models.Student) error {
	if strings.TrimSpace(s.Name) == "" || s.Age <= 0 {
		return models.ErrInvalidInput
	}
	return nil
}

func (sv *studentService) Create(s models.Student) (models.Student, error) {
	if err := validate(s); err != nil {
		return models.Student{}, err
	}
	return sv.repo.Create(s)
}

func (sv *studentService) GetAll() ([]models.Student, error) {
	return sv.repo.GetAll()
}

func (sv *studentService) GetByID(id string) (models.Student, error) {
	return sv.repo.GetByID(id)
}

func (sv *studentService) Update(id string, s models.Student) (models.Student, error) {
	if err := validate(s); err != nil {
		return models.Student{}, err
	}
	return sv.repo.Update(id, s)
}

func (sv *studentService) Delete(id string) error {
	return sv.repo.Delete(id)
}
