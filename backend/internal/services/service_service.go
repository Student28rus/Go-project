package services

import (
	"movie-search-app/backend/internal/models"
	"movie-search-app/backend/internal/repositories"
)

type ServiceService struct {
	repo *repositories.ServiceRepository
}

func NewServiceService(repo *repositories.ServiceRepository) *ServiceService {
	return &ServiceService{repo: repo}
}

func (s *ServiceService) GetAll() []models.Service {
	return s.repo.FindAll()
}
