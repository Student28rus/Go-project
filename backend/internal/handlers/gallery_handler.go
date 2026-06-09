package handlers

import (
	"movie-search-app/backend/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type GalleryHandler struct {
	service *services.GalleryService
}

func NewGalleryHandler(service *services.GalleryService) *GalleryHandler {
	return &GalleryHandler{service: service}
}

// @Summary Get gallery items
// @Description Return gallery items
// @Tags gallery
// @Produce json
// @Success 200 {array} models.GalleryItem
// @Router /api/gallery [get]
func (h *GalleryHandler) GetAll(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.GetAll())
}
