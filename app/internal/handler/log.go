package handler

import (
	"log/slog"
	"net/http"
	"time"
)

// logRequests registra uma linha por requisição. Usa o padrão da rota, e não a URL:
// quem lesse o id no log poderia revelar o segredo. O corpo nunca é logado.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.InfoContext(r.Context(), "requisição",
			"method", r.Method,
			"route", r.Pattern, // preenchido pelo ServeMux; vazio se nenhuma rota casou
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

// statusRecorder guarda o status, que o http.ResponseWriter não deixa ler.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
