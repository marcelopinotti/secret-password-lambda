package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/marcelopinotti/secret-password-lambda/app/internal/repository"
	"github.com/marcelopinotti/secret-password-lambda/app/internal/service"
)

func TestCreateERevealUmaVezSo(t *testing.T) {
	ctx := context.Background()
	svc := service.New(repository.NewMemory())

	secret, err := svc.Create(ctx, "abc")
	if err != nil {
		t.Fatal(err)
	}
	if secret.Id == "" {
		t.Fatal("id vazio")
	}

	text, err := svc.Reveal(ctx, secret.Id)
	if err != nil || text != "abc" {
		t.Fatalf("1ª leitura: esperava abc, veio %q, %v", text, err)
	}

	if _, err := svc.Reveal(ctx, secret.Id); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("2ª leitura: esperava ErrNotFound, veio %v", err)
	}
}

func TestCreateTextoInvalido(t *testing.T) {
	svc := service.New(repository.NewMemory())
	for name, text := range map[string]string{
		"vazio":       "",
		"muito longo": strings.Repeat("a", service.MaxTextLength+1),
	} {
		if _, err := svc.Create(context.Background(), text); !errors.Is(err, service.ErrInvalid) {
			t.Errorf("%s: esperava ErrInvalid, veio %v", name, err)
		}
	}
}

func TestCreateContaCaracteresNaoBytes(t *testing.T) {
	svc := service.New(repository.NewMemory())
	// "ç" ocupa 2 bytes: 10.000 caracteres = 20.000 bytes, e mesmo assim é válido
	if _, err := svc.Create(context.Background(), strings.Repeat("ç", service.MaxTextLength)); err != nil {
		t.Fatalf("esperava aceitar, veio %v", err)
	}
}

func TestRevealIdInexistente(t *testing.T) {
	svc := service.New(repository.NewMemory())
	if _, err := svc.Reveal(context.Background(), "nao-existe"); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("esperava ErrNotFound, veio %v", err)
	}
}

func TestRevealVencido(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	svc := service.NewWithClock(repository.NewMemory(), func() time.Time { return now })

	secret, err := svc.Create(ctx, "abc")
	if err != nil {
		t.Fatal(err)
	}

	now = now.Add(service.DefaultTTL)
	if _, err := svc.Reveal(ctx, secret.Id); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("esperava ErrNotFound, veio %v", err)
	}
}
