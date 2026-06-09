package services

import (
	"movie-search-app/backend/internal/models"
	"movie-search-app/backend/internal/repositories"
)

type GalleryService struct {
	repo *repositories.GalleryRepository
}

func NewGalleryService(repo *repositories.GalleryRepository) *GalleryService {
	return &GalleryService{repo: repo}
}

func (s *GalleryService) GetAll() []models.GalleryItem {
	return s.repo.FindAll()
}
