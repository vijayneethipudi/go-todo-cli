package cmd

import (
	"log/slog"

	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Use:   "go-weather",
	Short: "A Simple CLI to fetch weather data",
	Long:  "go-weather is a small cli tool written in Go that fetches current weather data from public API's",
	Run: func(cmd *cobra.Command, args []string) {
		// Default function if no sub commands are provided
		// fmt.Println("Welcome to go-weather cli, use --help for available commands")
		slog.Info("Welcome to go-weather cli, use --help for available commands")
	},
}

// Execute runs the root command
func Execute() error {
	return RootCmd.Execute()
}
