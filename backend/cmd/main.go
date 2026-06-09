// @title Interior Design Studio Backend API
// @version 1.0
// @description Backend for the interior design studio frontend
// @host localhost:8080
// @BasePath /
// @schemes http
package main

import (
	"log"
	"movie-search-app/backend/docs"
	"movie-search-app/backend/internal/handlers"
	"movie-search-app/backend/internal/repositories"
	"movie-search-app/backend/internal/routes"
	"movie-search-app/backend/internal/services"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	docs.SwaggerInfo.Title = "Interior Design Studio Backend API"
	docs.SwaggerInfo.Description = "Backend API for the interior design studio frontend"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:" + port
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Schemes = []string{"http"}

	projectRepo := repositories.NewProjectRepository()
	serviceRepo := repositories.NewServiceRepository()
	reviewRepo := repositories.NewReviewRepository()
	galleryRepo := repositories.NewGalleryRepository()
	orderRepo := repositories.NewOrderRepository()

	projectService := services.NewProjectService(projectRepo)
	serviceService := services.NewServiceService(serviceRepo)
	reviewService := services.NewReviewService(reviewRepo)
	galleryService := services.NewGalleryService(galleryRepo)
	orderService := services.NewOrderService(orderRepo)
	movieService := services.NewMovieService()

	container := &handlers.Container{
		Project: handlers.NewProjectHandler(projectService),
		Service: handlers.NewServiceHandler(serviceService),
		Review:  handlers.NewReviewHandler(reviewService),
		Gallery: handlers.NewGalleryHandler(galleryService),
		Order:   handlers.NewOrderHandler(orderService),
		Movie:   handlers.NewMovieHandler(movieService),
	}

	r := routes.SetupRouter(container)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
