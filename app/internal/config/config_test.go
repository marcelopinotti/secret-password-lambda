package config_test

import (
	"strings"
	"testing"

	"github.com/marcelopinotti/secret-password-lambda/app/internal/config"
)

func TestLoadSemTableNameDizOQueFalta(t *testing.T) {
	t.Setenv("TABLE_NAME", "")
	if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "TABLE_NAME") {
		t.Fatalf("esperava erro citando TABLE_NAME, veio %v", err)
	}
}

func TestLoadPorta(t *testing.T) {
	t.Setenv("TABLE_NAME", "tabela")
	for env, want := range map[string]string{"": "8080", "9090": "9090"} {
		t.Setenv("PORT", env)
		got, err := config.Load()
		if err != nil {
			t.Fatal(err)
		}
		if got.TableName != "tabela" || got.Port != want {
			t.Errorf("PORT=%q: esperava tabela e porta %s, veio %+v", env, want, got)
		}
	}
}
