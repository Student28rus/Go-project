package handlers

import (
	"movie-search-app/backend/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ReviewHandler struct {
	service *services.ReviewService
}

func NewReviewHandler(service *services.ReviewService) *ReviewHandler {
	return &ReviewHandler{service: service}
}

// @Summary Get all reviews
// @Description Return customer reviews
// @Tags reviews
// @Produce json
// @Success 200 {array} models.Review
// @Router /api/reviews [get]
func (h *ReviewHandler) GetAll(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.GetAll())
}
