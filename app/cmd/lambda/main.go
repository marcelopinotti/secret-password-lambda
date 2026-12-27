package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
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

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background())
	if err != nil {
		slog.Error("configuração da AWS inválida", "err", err)
		os.Exit(1)
	}

	repo := repository.NewDynamo(dynamodb.NewFromConfig(awsCfg), cfg.TableName)
	h := handler.New(service.New(repo))

	lambda.Start(httpadapter.NewV2(h).ProxyWithContext)
}
