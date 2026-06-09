package routes

import (
	"movie-search-app/backend/internal/handlers"
	"movie-search-app/backend/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(container *handlers.Container) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORSMiddleware())
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	api := r.Group("/api")
	api.GET("/projects", container.Project.GetAll)
	api.GET("/projects/:id", container.Project.GetByID)
	api.GET("/services", container.Service.GetAll)
	api.GET("/reviews", container.Review.GetAll)
	api.GET("/gallery", container.Gallery.GetAll)
	api.POST("/order", container.Order.Create)
	api.GET("/movies", container.Movie.Search)
	api.GET("/movies/:id", container.Movie.GetByID)
	return r
}
