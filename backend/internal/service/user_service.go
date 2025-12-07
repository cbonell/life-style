package service

import (
	"fmt"

	"lifestyle-app/internal/models"
	"lifestyle-app/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetByID(id string) (*models.User, error) {
	return s.repo.GetByID(id)
}

func (s *UserService) Update(id string, req *models.UpdateUserRequest) (*models.User, error) {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	return s.repo.Update(id, req)
}
