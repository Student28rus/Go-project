package repositories

import "movie-search-app/backend/internal/models"

type ReviewRepository struct {
	items []models.Review
}

func NewReviewRepository() *ReviewRepository {
	return &ReviewRepository{
		items: []models.Review{
			{ID: "1", Author: "Марина", Text: "Потрясающий результат. Команда учла все пожелания."},
			{ID: "2", Author: "Александр", Text: "Работа на высшем уровне, реализация прошла строго по срокам."},
			{ID: "3", Author: "Ольга", Text: "Дизайн получился светлым и уютным. Всем рекомендую."},
		},
	}
}

func (r *ReviewRepository) FindAll() []models.Review {
	return r.items
}
