package handlers

import (
	"movie-search-app/backend/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ServiceHandler struct {
	service *services.ServiceService
}

func NewServiceHandler(service *services.ServiceService) *ServiceHandler {
	return &ServiceHandler{service: service}
}

// @Summary Get all services
// @Description Return available services
// @Tags services
// @Produce json
// @Success 200 {array} models.Service
// @Router /api/services [get]
func (h *ServiceHandler) GetAll(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.GetAll())
}
