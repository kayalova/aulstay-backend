package middleware

import (
	"aulstay/internal/logger"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

func RequestLogger(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contextValue := context.WithValue(r.Context(), logger.RequestIDKey, generateHash())

		handlePath := fmt.Sprintf("%s %s", r.Method, r.URL.Path)
		start := time.Now()

		wrapped := &statusWriter{ResponseWriter: w, status: 200}
		h.ServeHTTP(wrapped, r.WithContext(contextValue))

		slog.InfoContext(contextValue, "request",
			"path", handlePath,
			"status", wrapped.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func generateHash() string {
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (sw *statusWriter) WriteHeader(code int) {
	sw.status = code
	sw.ResponseWriter.WriteHeader(code)
}
