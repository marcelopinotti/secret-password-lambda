package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/marcelopinotti/secret-password-lambda/app/internal/handler"
	"github.com/marcelopinotti/secret-password-lambda/app/internal/repository"
	"github.com/marcelopinotti/secret-password-lambda/app/internal/service"
)

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(method, path, strings.NewReader(body)))
	return res
}

func TestCriarERevelarUmaVezSo(t *testing.T) {
	h := handler.New(service.New(repository.NewMemory()))

	res := do(h, "POST", "/secrets", `{"text":"abc"}`)
	if res.Code != http.StatusCreated {
		t.Fatalf("POST: esperava 201, veio %d %s", res.Code, res.Body)
	}
	var criado struct{ ID, ExpiresAt string }
	if err := json.NewDecoder(res.Body).Decode(&criado); err != nil {
		t.Fatal(err)
	}
	if criado.ID == "" || criado.ExpiresAt == "" {
		t.Fatalf("resposta incompleta: %+v", criado)
	}

	res = do(h, "POST", "/secrets/"+criado.ID+"/reveal", "")
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"abc"`) {
		t.Fatalf("1º reveal: esperava 200 com abc, veio %d %s", res.Code, res.Body)
	}

	res = do(h, "POST", "/secrets/"+criado.ID+"/reveal", "")
	if res.Code != http.StatusNotFound {
		t.Fatalf("2º reveal: esperava 404, veio %d", res.Code)
	}
}

func TestErros(t *testing.T) {
	h := handler.New(service.New(repository.NewMemory()))
	casos := []struct {
		nome, method, path, body string
		status                   int
	}{
		{"texto vazio", "POST", "/secrets", `{"text":""}`, http.StatusBadRequest},
		{"JSON quebrado", "POST", "/secrets", `{"text":`, http.StatusBadRequest},
		{"corpo grande demais", "POST", "/secrets", `{"text":"` + strings.Repeat("a", 70_000) + `"}`, http.StatusBadRequest},
		{"id inexistente", "POST", "/secrets/nao-existe/reveal", "", http.StatusNotFound},
		{"GET não revela", "GET", "/secrets/qualquer/reveal", "", http.StatusMethodNotAllowed},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			res := do(h, c.method, c.path, c.body)
			if res.Code != c.status {
				t.Fatalf("esperava %d, veio %d %s", c.status, res.Code, res.Body)
			}
		})
	}
}
