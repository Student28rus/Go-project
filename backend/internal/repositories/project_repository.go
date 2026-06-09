package repositories

import "movie-search-app/backend/internal/models"

type ProjectRepository struct {
	items []models.Project
}

func NewProjectRepository() *ProjectRepository {
	return &ProjectRepository{
		items: []models.Project{
			{ID: "1", Title: "Loft в центре", Description: "Современный интерьер с натуральными материалами и светлой палитрой.", Image: "https://picsum.photos/seed/project1/600/400", Year: 2023, Area: "120 м²"},
			{ID: "2", Title: "Семейный дом", Description: "Тёплый дизайн с акцентами на комфорт и функциональность.", Image: "https://picsum.photos/seed/project2/600/400", Year: 2024, Area: "180 м²"},
			{ID: "3", Title: "Квартира-студия", Description: "Минималистичный стиль с эффективным использованием пространства.", Image: "https://picsum.photos/seed/project3/600/400", Year: 2022, Area: "65 м²"},
		},
	}
}

func (r *ProjectRepository) FindAll() []models.Project {
	return r.items
}

func (r *ProjectRepository) FindByID(id string) (models.Project, bool) {
	for _, item := range r.items {
		if item.ID == id {
			return item, true
		}
	}
	return models.Project{}, false
}
