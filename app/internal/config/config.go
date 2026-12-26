package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	TableName string
	Port      string
}

func Load() (Config, error) {
	tableName := strings.TrimSpace(os.Getenv("TABLE_NAME"))
	if tableName == "" {
		return Config{}, errors.New("TABLE_NAME não definida")
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	return Config{
		TableName: tableName,
		Port:      port,
	}, nil
}
