package services

import (
	"movie-search-app/backend/internal/models"
	"movie-search-app/backend/internal/repositories"
)

type ReviewService struct {
	repo *repositories.ReviewRepository
}

func NewReviewService(repo *repositories.ReviewRepository) *ReviewService {
	return &ReviewService{repo: repo}
}

func (s *ReviewService) GetAll() []models.Review {
	return s.repo.FindAll()
}
