package main

import (
	"log/slog"

	"github.com/vijayneethipudi/todo-cli/cmd"
	"github.com/vijayneethipudi/todo-cli/pkg/logger"
)

func main() {
	logger.Init() // sets slog.SetDefault(...)
	if err := cmd.Execute(); err != nil {
		slog.Error(err.Error())
	}
}
