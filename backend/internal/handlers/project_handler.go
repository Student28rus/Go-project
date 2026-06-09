package handlers

import (
	"movie-search-app/backend/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProjectHandler struct {
	service *services.ProjectService
}

func NewProjectHandler(service *services.ProjectService) *ProjectHandler {
	return &ProjectHandler{service: service}
}

// @Summary Get all projects
// @Description Return all projects
// @Tags projects
// @Produce json
// @Success 200 {array} models.Project
// @Router /api/projects [get]
func (h *ProjectHandler) GetAll(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.GetAll())
}

// @Summary Get project by id
// @Description Return project by id
// @Tags projects
// @Produce json
// @Param id path string true "Project ID"
// @Success 200 {object} models.Project
// @Failure 404 {object} map[string]string
// @Router /api/projects/{id} [get]
func (h *ProjectHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	project, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	c.JSON(http.StatusOK, project)
}
