//go:build integration

package repository_test

import (
	"context"
	"crypto/rand"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/marcelopinotti/secret-password-lambda/app/internal/repository"
	"github.com/marcelopinotti/secret-password-lambda/app/internal/service"
)

// Endpoint e tabela fixos do LocalStack (localstack/init.sh): estes testes
// nunca devem alcançar a AWS de verdade.
const (
	endpoint  = "http://localhost:4566"
	tableName = "vanish-secrets-local"
)

func newRepo(t *testing.T) (context.Context, *repository.Dynamo) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	client := dynamodb.New(dynamodb.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
	})
	return ctx, repository.NewDynamo(client, tableName)
}

func newSecret() service.Secret {
	return service.Secret{
		Id:   rand.Text(),
		Text: "olá, segredo",
		// o DynamoDB guarda só segundos
		ExpiresAt: time.Now().Add(time.Hour).Truncate(time.Second),
	}
}

func save(t *testing.T, ctx context.Context, repo *repository.Dynamo, s service.Secret) {
	t.Helper()
	if err := repo.Save(ctx, s); err != nil {
		t.Fatalf("Save (o LocalStack está no ar? make up): %v", err)
	}
}

func assertSecret(t *testing.T, got, want service.Secret) {
	t.Helper()
	if got.Id != want.Id || got.Text != want.Text || !got.ExpiresAt.Equal(want.ExpiresAt) {
		t.Fatalf("esperava %+v, veio %+v", want, got)
	}
}

func TestDynamoTakeDevolveUmaVezSo(t *testing.T) {
	ctx, repo := newRepo(t)
	want := newSecret()
	save(t, ctx, repo, want)

	got, err := repo.Take(ctx, want.Id)
	if err != nil {
		t.Fatalf("1º Take: %v", err)
	}
	assertSecret(t, got, want)

	if _, err := repo.Take(ctx, want.Id); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("2º Take: esperava ErrNotFound, veio %v", err)
	}
}

func TestDynamoTakeIdInexistente(t *testing.T) {
	ctx, repo := newRepo(t)
	if _, err := repo.Take(ctx, rand.Text()); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("esperava ErrNotFound, veio %v", err)
	}
}

func TestDynamoSaveIdRepetidoNaoSobrescreve(t *testing.T) {
	ctx, repo := newRepo(t)
	original := newSecret()
	save(t, ctx, repo, original)

	repeated := original
	repeated.Text = "outro texto"
	if err := repo.Save(ctx, repeated); err == nil {
		t.Fatal("esperava erro ao salvar id repetido")
	}

	got, err := repo.Take(ctx, original.Id)
	if err != nil {
		t.Fatal(err)
	}
	assertSecret(t, got, original)
}

func TestDynamoTakeConcorrenteSoUmVence(t *testing.T) {
	const readers = 50
	ctx, repo := newRepo(t)
	want := newSecret()
	save(t, ctx, repo, want)

	secrets := make([]service.Secret, readers)
	errs := make([]error, readers)
	start := make(chan struct{}) // solta todas as goroutines juntas
	var wg sync.WaitGroup
	for i := range readers {
		wg.Go(func() {
			<-start
			secrets[i], errs[i] = repo.Take(ctx, want.Id)
		})
	}
	close(start)
	wg.Wait()

	wins, notFound := 0, 0
	for i, err := range errs {
		switch {
		case err == nil:
			wins++
			assertSecret(t, secrets[i], want)
		case errors.Is(err, service.ErrNotFound):
			notFound++
		default:
			t.Errorf("erro inesperado: %v", err)
		}
	}
	if wins != 1 || notFound != readers-1 {
		t.Fatalf("esperava 1 leitura e %d ErrNotFound, veio %d e %d", readers-1, wins, notFound)
	}
}
