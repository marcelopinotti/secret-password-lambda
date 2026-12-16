package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/marcelopinotti/secret-password-lambda/app/internal/handler"
	"github.com/marcelopinotti/secret-password-lambda/app/internal/repository"
	"github.com/marcelopinotti/secret-password-lambda/app/internal/service"
)

func main() {
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           handler.New(service.New(repository.NewMemory())),
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("servidor rodando", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("servidor parou", "err", err)
		os.Exit(1)
	}
}
