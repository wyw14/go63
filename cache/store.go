package cache

import (
	"sync"
	"example.com/go63/record"
)

type Store struct {
	mu sync.RWMutex
	items map[string]record.DNSRecord
}

func New() *Store { return &Store{items: make(map[string]record.DNSRecord)} }

func (s *Store) Save(e record.DNSRecord) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (record.DNSRecord, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
