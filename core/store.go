package core

import (
	"container/list"
	"strconv"
	"sync"
	"time"
)

type Item struct {
	Value     string
	ExpiresAt time.Time
	Size      int64
}
type Store struct {
	mu                    sync.Mutex
	data                  map[string]Item
	maxMemory, usedMemory int64
	lru                   *list.List
	lruIndex              map[string]*list.Element
}

func NewStore(limits ...int64) *Store {
	limit := int64(64 << 20)
	if len(limits) > 0 && limits[0] > 0 {
		limit = limits[0]
	}
	return &Store{data: make(map[string]Item), maxMemory: limit, lru: list.New(), lruIndex: make(map[string]*list.Element)}
}

var DB = NewStore(64 << 20)

func isExpired(it Item, now time.Time) bool {
	return !it.ExpiresAt.IsZero() && !now.Before(it.ExpiresAt)
}
func (s *Store) Set(key, value string, expiry time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupExpiredLocked(time.Now())
	size := estimateSize(key, value)
	old, exists := s.data[key]
	delta := size
	if exists {
		delta -= old.Size
	}
	if delta > 0 {
		if err := s.evictLocked(delta, key); err != nil {
			return err
		}
	}
	it := Item{Value: value, Size: size}
	if expiry > 0 {
		it.ExpiresAt = time.Now().Add(expiry)
	}
	s.data[key] = it
	s.usedMemory += delta
	if exists {
		s.touchLRULocked(key)
	} else {
		s.addLRULocked(key)
	}
	return nil
}
func (s *Store) Get(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.data[key]
	if !ok {
		return "", false
	}
	if isExpired(it, time.Now()) {
		s.removeKeyLocked(key)
		return "", false
	}
	s.touchLRULocked(key)
	return it.Value, true
}
func (s *Store) Del(keys ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	now := time.Now()
	for _, k := range keys {
		it, ok := s.data[k]
		if !ok {
			continue
		}
		live := !isExpired(it, now)
		s.removeKeyLocked(k)
		if live {
			n++
		}
	}
	return n
}
func (s *Store) TTL(key string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.data[key]
	if !ok {
		return -2
	}
	if isExpired(it, time.Now()) {
		s.removeKeyLocked(key)
		return -2
	}
	if it.ExpiresAt.IsZero() {
		return -1
	}
	return int64(time.Until(it.ExpiresAt) / time.Second)
}
func (s *Store) PTTL(key string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.data[key]
	if !ok {
		return -2
	}
	if isExpired(it, time.Now()) {
		s.removeKeyLocked(key)
		return -2
	}
	if it.ExpiresAt.IsZero() {
		return -1
	}
	return time.Until(it.ExpiresAt).Milliseconds()
}
func (s *Store) Expire(key string, d time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.data[key]
	if !ok {
		return false
	}
	if isExpired(it, time.Now()) {
		s.removeKeyLocked(key)
		return false
	}
	if d <= 0 {
		s.removeKeyLocked(key)
		return true
	}
	it.ExpiresAt = time.Now().Add(d)
	s.data[key] = it
	return true
}
func (s *Store) Persist(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.data[key]
	if !ok {
		return false
	}
	if isExpired(it, time.Now()) {
		s.removeKeyLocked(key)
		return false
	}
	if it.ExpiresAt.IsZero() {
		return false
	}
	it.ExpiresAt = time.Time{}
	s.data[key] = it
	return true
}
func (s *Store) Exists(key string) bool { _, ok := s.Get(key); return ok }
func (s *Store) IncrBy(key string, delta int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.data[key]
	var cur int64
	if ok && !isExpired(it, time.Now()) {
		v, e := strconv.ParseInt(it.Value, 10, 64)
		if e != nil {
			return 0, e
		}
		cur = v
	} else if ok {
		s.removeKeyLocked(key)
		ok = false
	}
	next := cur + delta
	val := strconv.FormatInt(next, 10)
	size := estimateSize(key, val)
	oldSize := int64(0)
	expiry := time.Time{}
	if ok {
		oldSize = it.Size
		expiry = it.ExpiresAt
	}
	need := size - oldSize
	if need > 0 {
		if e := s.evictLocked(need, key); e != nil {
			return 0, e
		}
	}
	s.data[key] = Item{Value: val, ExpiresAt: expiry, Size: size}
	s.usedMemory += need
	if _, found := s.lruIndex[key]; found {
		s.touchLRULocked(key)
	} else {
		s.addLRULocked(key)
	}
	return next, nil
}
func (s *Store) Cleanup() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cleanupExpiredLocked(time.Now())
}
func (s *Store) cleanupExpiredLocked(now time.Time) int {
	n := 0
	for k, it := range s.data {
		if isExpired(it, now) {
			s.removeKeyLocked(k)
			n++
		}
	}
	return n
}
func (s *Store) SetMaxMemory(n int64) error {
	if n <= 0 {
		return ErrOutOfMemory
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupExpiredLocked(time.Now())
	s.maxMemory = n
	return s.evictLocked(0, "")
}
func (s *Store) MaxMemory() int64   { s.mu.Lock(); defer s.mu.Unlock(); return s.maxMemory }
func (s *Store) MemoryUsage() int64 { s.mu.Lock(); defer s.mu.Unlock(); return s.usedMemory }
func (s *Store) Size() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupExpiredLocked(time.Now())
	return len(s.data)
}
func (s *Store) Flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = make(map[string]Item)
	s.usedMemory = 0
	s.lru.Init()
	s.lruIndex = make(map[string]*list.Element)
}
