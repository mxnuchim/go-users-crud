package services

import (
	"errors"

	"github.com/mxnuchim/go-crud/models"
	"github.com/mxnuchim/go-crud/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserService struct {
	repo *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUsers() ([]models.User, error) {
	return s.repo.FindAll()
}

func (s *UserService) GetUser(id string) (*models.User, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	return s.repo.FindByID(objID)
}

func (s *UserService) CreateUser(user *models.User) error {
	if user.Email == "" {
		return errors.New("email is required")
	}

	return s.repo.Create(user)
}

func (s *UserService) UpdateUser(id string, user *models.User) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid user id")
	}

	return s.repo.Update(objID, user)
}

func (s *UserService) DeleteUser(id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid user id")
	}

	return s.repo.Delete(objID)
}

