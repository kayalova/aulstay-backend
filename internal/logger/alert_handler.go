package logger

import (
	"context"
	"log/slog"
)

type AlertHandler struct {
	inner slog.Handler
	alert func(ctx context.Context, msg string)
}

func NewAlertHandler(inner slog.Handler, alert func(ctx context.Context, msg string)) *AlertHandler {
	return &AlertHandler{inner: inner, alert: alert}
}

func (h *AlertHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level >= slog.LevelError {
		go h.alert(context.Background(), r.Message)
	}

	return h.inner.Handle(ctx, r)
}

func (h *AlertHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}
func (h *AlertHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &AlertHandler{inner: h.inner.WithAttrs(attrs), alert: h.alert}
}
func (h *AlertHandler) WithGroup(name string) slog.Handler {
	return &AlertHandler{inner: h.inner.WithGroup(name), alert: h.alert}
}
