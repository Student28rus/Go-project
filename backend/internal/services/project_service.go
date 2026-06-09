package services

import (
	"errors"
	"movie-search-app/backend/internal/models"
	"movie-search-app/backend/internal/repositories"
)

type ProjectService struct {
	repo *repositories.ProjectRepository
}

func NewProjectService(repo *repositories.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) GetAll() []models.Project {
	return s.repo.FindAll()
}

func (s *ProjectService) GetByID(id string) (models.Project, error) {
	project, ok := s.repo.FindByID(id)
	if !ok {
		return models.Project{}, errors.New("project not found")
	}
	return project, nil
}
