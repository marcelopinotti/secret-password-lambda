package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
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

// captureLog troca o logger padrão por um JSON em memória durante o teste.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &buf
}

type logLine struct {
	Level, Method, Route, Err string
	Status                    int
	DurationMs                *float64 `json:"duration_ms"`
}

func parseLog(t *testing.T, log string) []logLine {
	t.Helper()
	var lines []logLine
	for raw := range strings.Lines(log) {
		var l logLine
		if err := json.Unmarshal([]byte(raw), &l); err != nil {
			t.Fatalf("log não é JSON: %q: %v", raw, err)
		}
		lines = append(lines, l)
	}
	return lines
}

func TestLogRegistraRequisicaoSemSegredoNemId(t *testing.T) {
	const text = "abc-segredo" // o id só tem maiúsculas e números, então não colide
	log := captureLog(t)
	h := handler.New(service.New(repository.NewMemory()))

	var created struct{ ID string }
	if err := json.NewDecoder(do(h, "POST", "/secrets", `{"text":"`+text+`"}`).Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	do(h, "POST", "/secrets/"+created.ID+"/reveal", "")
	do(h, "POST", "/secrets/"+created.ID+"/reveal", "")
	do(h, "POST", "/secrets", `{"text":"`+text) // JSON quebrado

	if strings.Contains(log.String(), text) {
		t.Errorf("o segredo vazou no log: %s", log)
	}
	if strings.Contains(log.String(), created.ID) {
		t.Errorf("o id vazou no log: %s", log)
	}

	want := []struct {
		route  string
		status int
	}{
		{"POST /secrets", http.StatusCreated},
		{"POST /secrets/{id}/reveal", http.StatusOK},
		{"POST /secrets/{id}/reveal", http.StatusNotFound},
		{"POST /secrets", http.StatusBadRequest},
	}
	lines := parseLog(t, log.String())
	if len(lines) != len(want) {
		t.Fatalf("esperava %d linhas, veio %d: %s", len(want), len(lines), log)
	}
	for i, w := range want {
		l := lines[i]
		if l.Method != "POST" || l.Route != w.route || l.Status != w.status || l.DurationMs == nil {
			t.Errorf("linha %d: esperava %+v com method e duration_ms, veio %+v", i, w, l)
		}
	}
}

type brokenRepo struct{ *repository.Memory }

func (brokenRepo) Take(context.Context, string) (service.Secret, error) {
	return service.Secret{}, errors.New("banco fora do ar")
}

func TestLogErro500TemACausa(t *testing.T) {
	log := captureLog(t)
	res := do(handler.New(service.New(brokenRepo{})), "POST", "/secrets/x/reveal", "")

	if res.Code != http.StatusInternalServerError || strings.Contains(res.Body.String(), "banco") {
		t.Fatalf("esperava 500 sem a causa na resposta, veio %d %s", res.Code, res.Body)
	}
	lines := parseLog(t, log.String())
	if len(lines) != 2 || lines[0].Level != "ERROR" || lines[0].Err != "banco fora do ar" || lines[1].Status != 500 {
		t.Fatalf("esperava o erro com a causa e a requisição com 500, veio %s", log)
	}
}
