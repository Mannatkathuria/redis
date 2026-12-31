package core

import "container/list"

// Approximate accounting: key/value bytes plus fixed entry overhead.
func estimateSize(key, value string) int64 { return int64(len(key) + len(value) + 64) }
func (s *Store) touchLRULocked(key string) {
	if e, ok := s.lruIndex[key]; ok {
		s.lru.MoveToFront(e)
	}
}
func (s *Store) addLRULocked(key string) { s.lruIndex[key] = s.lru.PushFront(key) }
func (s *Store) removeLRULocked(key string) {
	if e, ok := s.lruIndex[key]; ok {
		s.lru.Remove(e)
		delete(s.lruIndex, key)
	}
}
func (s *Store) removeKeyLocked(key string) bool {
	it, ok := s.data[key]
	if !ok {
		return false
	}
	delete(s.data, key)
	s.usedMemory -= it.Size
	s.removeLRULocked(key)
	return true
}

// Caller holds the store lock. protectedKey is not evicted during replacement.
func (s *Store) evictLocked(required int64, protectedKey string) error {
	if required > s.maxMemory {
		return ErrOutOfMemory
	}
	for s.usedMemory+required > s.maxMemory {
		var victim *list.Element
		for e := s.lru.Back(); e != nil; e = e.Prev() {
			if e.Value.(string) != protectedKey {
				victim = e
				break
			}
		}
		if victim == nil {
			return ErrOutOfMemory
		}
		s.removeKeyLocked(victim.Value.(string))
	}
	return nil
}
