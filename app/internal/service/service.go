package service

import (
	"context"
	"crypto/rand"
	"time"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func New(repo Repository) *Service {
	return NewWithClock(repo, time.Now)
}

// NewWithClock deixa os testes controlarem o relógio.
func NewWithClock(repo Repository, now func() time.Time) *Service {
	return &Service{repo: repo, now: now}
}

// Create valida o texto, gera um id aleatório e salva o segredo.
func (s *Service) Create(ctx context.Context, text string) (Secret, error) {
	if err := ValidateText(text); err != nil {
		return Secret{}, err
	}
	secret := Secret{
		Id:        rand.Text(),
		Text:      text,
		ExpiresAt: s.now().Add(DefaultTTL).UTC(),
	}
	if err := s.repo.Save(ctx, secret); err != nil {
		return Secret{}, err
	}
	return secret, nil
}

// Reveal devolve o texto e apaga o segredo. Vencido conta como não encontrado,
// porque o TTL do DynamoDB pode demorar para apagar.
func (s *Service) Reveal(ctx context.Context, id string) (string, error) {
	secret, err := s.repo.Take(ctx, id)
	if err != nil {
		return "", err
	}
	if secret.IsExpired(s.now()) {
		return "", ErrNotFound
	}
	return secret.Text, nil
}
