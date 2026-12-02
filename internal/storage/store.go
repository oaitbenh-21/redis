package storage

import (
	"strconv"
	"sync"
	"time"
)

type Store struct {
	mu   sync.RWMutex
	data map[string]TTLValue
}

type TTLValue struct {
	Value  string
	TTL    time.Time
	HasTTL bool
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]TTLValue),
	}
}

func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = TTLValue{
		Value: value,
	}
}

func (s *Store) SetWithTTL(key, value string, duration time.Duration) {
	ExpirationTime := time.Now().Add(duration)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = TTLValue{
		Value:  value,
		TTL:    ExpirationTime,
		HasTTL: true,
	}
}

func (s *Store) Get(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	item, ok := s.data[key]
	if !ok {
		return "", false
	}

	if item.HasTTL && time.Now().After(item.TTL) {
		delete(s.data, key)
		return "", false
	}

	return item.Value, true
}

func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.data[key]
	if ok {
		delete(s.data, key)
	}

	return ok
}

func (s *Store) Rename(key string, newKey string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	value, ok := s.data[key]
	s.data[newKey] = value
	if ok {
		delete(s.data, key)
	}
	return ok
}

func (s *Store) Exists(key string) bool {
	_, ok := s.Get(key)
	return ok
}

func (s *Store) Persist(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	item, ok := s.data[key]
	if !ok {
		return false
	}

	if !item.HasTTL {
		return false
	}

	if !time.Now().Before(item.TTL) {
		delete(s.data, key)
		return false
	}

	item.HasTTL = false
	item.TTL = time.Time{}

	s.data[key] = item

	return true
}

func (s *Store) Expire(key string, Expiration int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	item, ok := s.data[key]
	if !ok {
		return false
	}

	item.HasTTL = true
	item.TTL = time.Now().Add(time.Duration(Expiration) * time.Second)

	s.data[key] = item

	return true
}

func (s *Store) Increment(key string, number int) int {
	value, ok := s.Get(key)
	IntValue, err := strconv.Atoi(value)
	if err != nil || !ok {
		return 0
	}
	IntValue += number
	s.Set(key, strconv.Itoa(IntValue))
	return 1
}

func (s *Store) Decrement(key string, number int) int {
	value, ok := s.Get(key)
	IntValue, err := strconv.Atoi(value)
	if err != nil || !ok {
		return 0
	}
	IntValue -= number
	s.Set(key, strconv.Itoa(IntValue))
	return 1
}

func (s *Store) Append(key string, value string) int {
	OldValue, _ := s.Get(key)
	s.Set(key, OldValue+value)
	return len(OldValue + value)
}

func (s *Store) Strlen(key string) int {
	value, _ := s.Get(key)
	return len(value)
}
