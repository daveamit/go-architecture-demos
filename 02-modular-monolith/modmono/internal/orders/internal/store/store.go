package store

import "sync"

type Order struct {
	ID    string
	Total int
}

type Store struct {
	mu     sync.Mutex
	orders map[string]Order
}

func New() *Store { return &Store{orders: map[string]Order{}} }

func (s *Store) Put(o Order) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orders[o.ID] = o
}

func (s *Store) Get(id string) (Order, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.orders[id]
	return o, ok
}
