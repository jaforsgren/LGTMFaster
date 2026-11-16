package auth

import (
	"context"
	"sync"
)

// memoryStore is an in-memory CredentialStore.
type memoryStore struct {
	mu   sync.Mutex
	data map[string][]byte
}

func newMemoryStore() *memoryStore {
	return &memoryStore{data: map[string][]byte{}}
}

func (s *memoryStore) Load(key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.data[key]
	if !ok {
		return nil, ErrCredentialsNotFound
	}
	return append([]byte(nil), data...), nil
}

func (s *memoryStore) Save(key string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = append([]byte(nil), data...)
	return nil
}

func (s *memoryStore) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
	return nil
}

// fixedKey is a KeyProvider with a constant key.
type fixedKey []byte

func (k fixedKey) Key() ([]byte, error) {
	return k, nil
}

// sequenceSource hands out its tokens in order, repeating the last one.
type sequenceSource struct {
	mu     sync.Mutex
	tokens []Token
	err    error
	calls  int
}

func (s *sequenceSource) Token(context.Context) (Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.err != nil {
		return Token{}, s.err
	}
	index := min(s.calls-1, len(s.tokens)-1)
	return s.tokens[index], nil
}
