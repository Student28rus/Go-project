package repositories

import (
	"movie-search-app/backend/internal/models"
	"sync"
)

type OrderRepository struct {
	mutex sync.RWMutex
	items map[string]models.Order
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{items: make(map[string]models.Order)}
}

func (r *OrderRepository) Create(order models.Order) models.Order {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.items[order.ID] = order
	return order
}

func (r *OrderRepository) FindAll() []models.Order {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	orders := make([]models.Order, 0, len(r.items))
	for _, item := range r.items {
		orders = append(orders, item)
	}
	return orders
}
