package repository

import (
	"context"
	"fmt"
	"sync"

	"github.com/marcelopinotti/secret-password-lambda/app/internal/service"
)

type Memory struct {
	mu    sync.Mutex
	items map[string]service.Secret
}

func NewMemory() *Memory {
	return &Memory{items: map[string]service.Secret{}}
}

func (m *Memory) Save(_ context.Context, s service.Secret) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.items[s.Id]; exists {
		return fmt.Errorf("id %q já existe", s.Id)
	}
	m.items[s.Id] = s
	return nil
}

func (m *Memory) Take(_ context.Context, id string) (service.Secret, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.items[id]
	if !ok {
		return service.Secret{}, service.ErrNotFound
	}
	delete(m.items, id)
	return s, nil
}
