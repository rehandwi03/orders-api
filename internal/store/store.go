package store

import (
	"strconv"
	"sync"
	"time"
)

type Order struct {
	ID        string    `json:"id"`
	Item      string    `json:"item"`
	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"createdAt"`
}

type Store struct {
	mu     sync.RWMutex
	orders []Order
	nextID int
}

func New() *Store {
	now := time.Now().UTC()
	return &Store{
		orders: []Order{
			{ID: "ord-1", Item: "keyboard", Quantity: 1, CreatedAt: now},
			{ID: "ord-2", Item: "mouse", Quantity: 2, CreatedAt: now},
		},
		nextID: 3,
	}
}

func (s *Store) List() []Order {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orders := make([]Order, len(s.orders))
	copy(orders, s.orders)
	return orders
}

func (s *Store) Create(item string, quantity int) Order {
	s.mu.Lock()
	defer s.mu.Unlock()

	order := Order{
		ID:        "ord-" + strconv.Itoa(s.nextID),
		Item:      item,
		Quantity:  quantity,
		CreatedAt: time.Now().UTC(),
	}
	s.nextID++
	s.orders = append(s.orders, order)
	return order
}
