package handlers

import (
	"movie-search-app/backend/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MovieHandler struct {
	service *services.MovieService
}

func NewMovieHandler(service *services.MovieService) *MovieHandler {
	return &MovieHandler{service: service}
}

// @Summary Search movies
// @Description Search movies by query
// @Tags movies
// @Produce json
// @Param query query string true "Search query"
// @Success 200 {array} models.Movie
// @Failure 400 {object} map[string]string
// @Router /api/movies [get]
func (h *MovieHandler) Search(c *gin.Context) {
	query := c.Query("query")
	movies, err := h.service.Search(query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, movies)
}

// @Summary Get movie details
// @Description Get movie details by id
// @Tags movies
// @Produce json
// @Param id path string true "Movie ID"
// @Success 200 {object} models.MovieDetails
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/movies/{id} [get]
func (h *MovieHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	details, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, details)
}
