package core

import (
	"sync"
	"time"
)

type Item struct {
	Value     string
	ExpiresAt time.Time
}

type Store struct {
	mu   sync.RWMutex
	data map[string]Item
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]Item),
	}
}

var DB = NewStore()

func (s *Store) Set(key, value string, expiry time.Duration) {

	s.mu.Lock()
	defer s.mu.Unlock()

	item := Item{
		Value: value,
	}

	if expiry > 0 {
		item.ExpiresAt = time.Now().Add(expiry)
	}

	s.data[key] = item
}

func (s *Store) Get(key string) (string, bool) {

	s.mu.RLock()

	item, exists := s.data[key]

	if !exists {
		s.mu.RUnlock()
		return "", false
	}

	expired := !item.ExpiresAt.IsZero() &&
		!time.Now().Before(item.ExpiresAt)

	if !expired {
		s.mu.RUnlock()
		return item.Value, true
	}

	s.mu.RUnlock()

	// Remove expired key.
	s.mu.Lock()
	defer s.mu.Unlock()

	// Recheck because another operation might have updated it.
	item, exists = s.data[key]

	if exists &&
		!item.ExpiresAt.IsZero() &&
		!time.Now().Before(item.ExpiresAt) {
		delete(s.data, key)
	}

	if !exists || (!item.ExpiresAt.IsZero() &&
		!time.Now().Before(item.ExpiresAt)) {
		return "", false
	}

	return item.Value, true
}

func (s *Store) Del(keys ...string) int {

	s.mu.Lock()
	defer s.mu.Unlock()

	deleted := 0
	now := time.Now()

	for _, key := range keys {

		item, exists := s.data[key]
		if !exists {
			continue
		}

		if !item.ExpiresAt.IsZero() &&
			!now.Before(item.ExpiresAt) {
			delete(s.data, key)
			continue
		}

		delete(s.data, key)
		deleted++
	}

	return deleted
}

func (s *Store) TTL(key string) int64 {

	s.mu.RLock()

	item, exists := s.data[key]

	if !exists {
		s.mu.RUnlock()
		return -2
	}

	if item.ExpiresAt.IsZero() {
		s.mu.RUnlock()
		return -1
	}

	remaining := time.Until(item.ExpiresAt)

	if remaining <= 0 {
		s.mu.RUnlock()

		s.mu.Lock()
		item, exists = s.data[key]

		if exists &&
			!item.ExpiresAt.IsZero() &&
			!time.Now().Before(item.ExpiresAt) {
			delete(s.data, key)
		}

		s.mu.Unlock()

		return -2
	}

	s.mu.RUnlock()

	return int64(remaining / time.Second)
}

// Remove all expired keys.
func (s *Store) Cleanup() int {

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	removed := 0

	for key, item := range s.data {

		if !item.ExpiresAt.IsZero() &&
			!now.Before(item.ExpiresAt) {

			delete(s.data, key)
			removed++
		}
	}

	return removed
}
