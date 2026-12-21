package logger

import (
	"cinema/internal/config"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/lmittmann/tint"
)

type prodLogHandler struct {
	slog.Handler
}

func (h *prodLogHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level < slog.LevelError {
		r.PC = 0 //do not track the program counter for the line where the logger was called
	}
	return h.Handler.Handle(ctx, r)
}

func (h *prodLogHandler) WithAttrs(a []slog.Attr) slog.Handler {
	return &prodLogHandler{h.Handler.WithAttrs(a)}
}

func (h *prodLogHandler) WithGroup(name string) slog.Handler {
	return &prodLogHandler{h.Handler.WithGroup(name)}
}

func Init(env config.Env) {
	var handler slog.Handler

	switch env {
	case config.Dev:
		handler = tint.NewTextHandler(os.Stdout, &tint.Options{
			Level:      slog.LevelDebug,
			TimeFormat: time.TimeOnly,
			AddSource:  true,
			ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
				if attr.Key == slog.SourceKey {
					if src, ok := attr.Value.Any().(*slog.Source); ok {
						return slog.Any(slog.SourceKey, &slog.Source{
							Function: src.Function,
							File:     filepath.Base(src.File),
							Line:     src.Line,
						})
					}
				}
				return attr
			},
		})
	case config.Prod:
		fallthrough
	default:
		jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level:     slog.LevelInfo,
			AddSource: true,
		})
		handler = &prodLogHandler{Handler: jsonHandler}
	}

	slog.SetDefault(slog.New(handler))
}

// empty struct use no bytes in memory
// to find logger in context
type ctxLoggerKey struct{}

func WithLogger(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxLoggerKey{}, l)
}

func FromContext(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxLoggerKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}
