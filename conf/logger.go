package conf

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

type LoggerConfig struct {
	Name     string
	Mode     string
	LogLevel string
	LogDir   string
}

type loggerKey struct{}

func SetupLogger(cfg LoggerConfig) {
	var level slog.Level
	_ = level.UnmarshalText([]byte(cfg.LogLevel))

	opts := &slog.HandlerOptions{Level: level}

	w := buildWriter(cfg.LogDir)

	var handler slog.Handler
	if cfg.Mode == "development" {
		handler = slog.NewTextHandler(w, opts)
	} else {
		handler = slog.NewJSONHandler(w, opts)
	}

	slog.SetDefault(slog.New(handler).With("service", cfg.Name))
}

func buildWriter(logDir string) io.Writer {
	if logDir == "" {
		return os.Stdout
	}
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return os.Stdout
	}
	logFile := filepath.Join(logDir, "app.log")
	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return os.Stdout
	}
	return io.MultiWriter(os.Stdout, f)
}

func Logger(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(loggerKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}

func WithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, logger)
}
