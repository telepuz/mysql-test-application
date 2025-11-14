package logger

import (
	"log/slog"
	"os"
)

func ConfigureSlog() error {
	level := slog.LevelInfo
	opts := &slog.HandlerOptions{
		Level: level,
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, opts))
	slog.SetDefault(logger)
	return nil
}
