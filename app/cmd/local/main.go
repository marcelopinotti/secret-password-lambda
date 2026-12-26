package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/marcelopinotti/secret-password-lambda/app/internal/config"
	"github.com/marcelopinotti/secret-password-lambda/app/internal/handler"
	"github.com/marcelopinotti/secret-password-lambda/app/internal/repository"
	"github.com/marcelopinotti/secret-password-lambda/app/internal/service"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuração inválida", "err", err)
		os.Exit(1)
	}

	// lê AWS_ENDPOINT_URL, AWS_REGION e as credenciais do ambiente
	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background())
	if err != nil {
		slog.Error("configuração da AWS inválida", "err", err)
		os.Exit(1)
	}

	repo := repository.NewDynamo(dynamodb.NewFromConfig(awsCfg), cfg.TableName)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.New(service.New(repo)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("servidor rodando", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("servidor parou", "err", err)
		os.Exit(1)
	}
}
