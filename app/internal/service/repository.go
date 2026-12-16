package service

import "context"

// Repository guarda os segredos. Take lê e apaga numa operação só (leitura única).
type Repository interface {
	Save(ctx context.Context, secret Secret) error
	Take(ctx context.Context, id string) (Secret, error)
}
