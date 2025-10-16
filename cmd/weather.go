package cmd

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/spf13/cobra"
	"github.com/vijayneethipudi/todo-cli/internal/weather"
)

var (
	lat    float64
	lon    float64
	pretty bool
)

var weatherCmd = &cobra.Command{
	Use:   "weather", // command name
	Short: "Fetch weather data for a given location",
	Long: `Fetches weather information for the specified latitude and longitude 
	
	Example:
		go-weather weather --lat=28.6139 --lon=77.2090	
	`,
	Run: func(cmd *cobra.Command, args []string) {
		if lat == 0 && lon == 0 {
			log.Fatal("please provide --lat and --lon")
		}
		fmt.Printf("Fetching weather for coordinates: (%.4f, %.4f)\n", lat, lon)
		if pretty {
			fmt.Println("Pretty output enabled.")
		}
		client := weather.NewClient()
		// create context
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		data, err := client.GetCurrentWeather(ctx, lat, lon)
		if err != nil {
			log.Fatalf("failed to fetch weather: %v", err)
		}

		if pretty {
			fmt.Printf("Time: %s\nTemperature: %.1f `C\nWind: %.1f m/s @ %.0f`\n",
				data.Time, data.Temperature, data.Windspeed, data.Winddir)
		} else {
			fmt.Printf("%+v\n", data)
		}
	},
}

func init() {
	// Register Flags

	weatherCmd.Flags().Float64Var(&lat, "lat", 0.0, "Latitude (e.g., 28.6139)")
	weatherCmd.Flags().Float64Var(&lon, "lon", 0.0, "Longitude (e.g., 77.2090)")
	weatherCmd.Flags().BoolVar(&pretty, "pretty", true, "Pretty print the output")

	// Attach the weather command to the Root command
	RootCmd.AddCommand(weatherCmd)
}
