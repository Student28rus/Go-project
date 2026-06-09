package services

import (
	"errors"
	"movie-search-app/backend/internal/models"
	"movie-search-app/backend/internal/repositories"
	"net/mail"
	"regexp"
	"time"

	"github.com/google/uuid"
)

type OrderService struct {
	repo *repositories.OrderRepository
}

func NewOrderService(repo *repositories.OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) Create(request models.OrderRequest) (models.Order, error) {
	if err := validateOrderRequest(request); err != nil {
		return models.Order{}, err
	}
	item := models.Order{
		ID:        generateID(),
		Name:      request.Name,
		Phone:     request.Phone,
		Email:     request.Email,
		Service:   request.Service,
		CreatedAt: time.Now(),
	}
	return s.repo.Create(item), nil
}

func validateOrderRequest(request models.OrderRequest) error {
	if request.Name == "" {
		return errors.New("name is required")
	}
	if request.Phone == "" {
		return errors.New("phone is required")
	}
	if !isValidPhone(request.Phone) {
		return errors.New("phone format is invalid")
	}
	if request.Email == "" {
		return errors.New("email is required")
	}
	if _, err := mail.ParseAddress(request.Email); err != nil {
		return errors.New("email format is invalid")
	}
	if request.Service == "" {
		return errors.New("service is required")
	}
	return nil
}

func isValidPhone(phone string) bool {
	pattern := `^[0-9+\-()\s]{6,25}$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(phone)
}

func generateID() string {
	return uuid.New().String()
}
