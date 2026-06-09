package repositories

import "movie-search-app/backend/internal/models"

type GalleryRepository struct {
	items []models.GalleryItem
}

func NewGalleryRepository() *GalleryRepository {
	return &GalleryRepository{
		items: []models.GalleryItem{
			{ID: "1", Image: "https://picsum.photos/seed/gallery1/600/400", Title: "Гостевая зона"},
			{ID: "2", Image: "https://picsum.photos/seed/gallery2/600/400", Title: "Кухня-студия"},
			{ID: "3", Image: "https://picsum.photos/seed/gallery3/600/400", Title: "Спальня с акцентом"},
		},
	}
}

func (r *GalleryRepository) FindAll() []models.GalleryItem {
	return r.items
}
