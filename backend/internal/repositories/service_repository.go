package repositories

import "movie-search-app/backend/internal/models"

type ServiceRepository struct {
	items []models.Service
}

func NewServiceRepository() *ServiceRepository {
	return &ServiceRepository{
		items: []models.Service{
			{ID: "1", Title: "Дизайн-проект", Price: "120000", Description: "Комплексное решение с визуализацией и рабочей документацией."},
			{ID: "2", Title: "Авторский надзор", Price: "45000", Description: "Контроль реализации проекта на всех этапах ремонта."},
			{ID: "3", Title: "Подбор материалов", Price: "22000", Description: "Выбор качественных материалов с учётом бюджета и стиля."},
		},
	}
}

func (r *ServiceRepository) FindAll() []models.Service {
	return r.items
}
