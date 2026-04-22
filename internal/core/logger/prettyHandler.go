package logger

import (
    "context"
    "fmt"
    "io"
    "log/slog"
)

type PrettyHandler struct {
    w io.Writer
}

func NewPrettyHandler(w io.Writer) *PrettyHandler {
    return &PrettyHandler{w: w}
}

func (h *PrettyHandler) Enabled(_ context.Context, level slog.Level) bool {
    return true
}

func (h *PrettyHandler) Handle(_ context.Context, r slog.Record) error {
    msg := fmt.Sprintf("[%s] %s\n", r.Level, r.Message)
    _, err := h.w.Write([]byte(msg))
    return err
}

func (h *PrettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler { return h }
func (h *PrettyHandler) WithGroup(name string) slog.Handler       { return h }
