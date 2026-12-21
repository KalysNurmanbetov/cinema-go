package httpapi

import (
	"cinema/internal/logger"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

type satusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *satusRecorder) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func RequestMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		requestId := generateRequestID()
		reqLogger := slog.With(
			"request_id", requestId,
			"path", r.URL.Path,
		)
		ctx := logger.WithLogger(r.Context(), reqLogger)
		w.Header().Set("X-Request-ID", requestId)

		rec := &satusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r.WithContext(ctx))

		reqLogger.Info("request completed",
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)

	})
}

func generateRequestID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
