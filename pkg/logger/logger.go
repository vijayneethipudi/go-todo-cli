// custom logger package

package logger

import (
	"log/slog"
	"os"
	"sync"
)

var (
	once     sync.Once
	instance *slog.Logger
)

// Init is safe to call from multiple packages.
// It only runs the initialization logic once.
func Init() {
	once.Do(initLogger)
}

// Get returns the global slog.Logger instance.
// Auto-initializes if not already set.
func Get() *slog.Logger {
	if instance == nil {
		Init()
	}
	return instance
}

// ----- private initLogger helper ---------
func initLogger() {
	appEnv := os.Getenv("APP_ENV")

	var handler slog.Handler
	var level slog.Level
	addSource := true

	switch appEnv {
	case "prd", "prod", "production":
		level = slog.LevelInfo
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level:     level,
			AddSource: addSource,
		})
	default:
		level = slog.LevelDebug
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level:     level,
			AddSource: addSource,
		})
	}

	instance = slog.New(handler)
	slog.SetDefault(instance) // optional: make it global
	slog.Info("logger initialized", "env", appEnv, "level", level)
	slog.Debug("logger intialized using slog.Debug", "env", appEnv, "level", level)
}
