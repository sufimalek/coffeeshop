package server

import (
	"sync"

	"github.com/google/uuid"
)

type Order struct {
	ID         string
	CoffeeType string
	Quantity   int32
	Status     string
}

type OrderStore struct {
	mu     sync.RWMutex
	orders map[string]*Order
}

func NewOrderStore() *OrderStore {
	return &OrderStore{
		orders: make(map[string]*Order),
	}
}

func (s *OrderStore) Create(coffee string, qty int32) *Order {
	s.mu.Lock()
	defer s.mu.Unlock()

	order := &Order{
		ID:         uuid.New().String(),
		CoffeeType: coffee,
		Quantity:   qty,
		Status:     "CREATED",
	}

	s.orders[order.ID] = order
	return order
}

func (s *OrderStore) Get(id string) (*Order, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	order, ok := s.orders[id]
	return order, ok
}

func (s *OrderStore) List() []*Order {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Order, 0)
	for _, o := range s.orders {
		result = append(result, o)
	}
	return result
}
