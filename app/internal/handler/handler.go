package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/marcelopinotti/secret-password-lambda/app/internal/service"
)

// maxBody limita o corpo da requisição: 10.000 caracteres de até 4 bytes cabem com folga.
const maxBody = 64 << 10

// New devolve o http.Handler com todas as rotas. O mesmo handler roda local e na Lambda.
func New(svc *service.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /secrets", create(svc))
	mux.HandleFunc("POST /secrets/{id}/reveal", reveal(svc))
	return logRequests(mux)
}

func create(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
			return
		}

		secret, err := svc.Create(r.Context(), body.Text)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{
			"id":        secret.Id,
			"expiresAt": secret.ExpiresAt.Format(time.RFC3339),
		})
	}
}

func reveal(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		text, err := svc.Reveal(r.Context(), r.PathValue("id"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"text": text})
	}
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalid):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "text vazio ou maior que 10.000 caracteres"})
	case errors.Is(err, service.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": service.ErrNotFound.Error()})
	default:
		slog.Error("erro interno", "err", err) // nunca loga o texto do segredo
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("escrever resposta", "err", err)
	}
}
