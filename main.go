package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sysnote8main/aziapi"
	"github.com/sysnote8main/influxazi/internal/config"
	"github.com/sysnote8main/influxazi/internal/influx"
)

func main() {
	config := config.LoadConfig("config.toml")
	influxConfig := config.Influx

	client := influx.NewClient(influxConfig)
	defer client.Close()

	aziClient := aziapi.NewAziApiClient(config.Token)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	fmt.Println("Start sending metrics... (Press Ctrl+C to stop)")

	breakableLoop(sigChan, config.Duration, func() {
		res, err := aziClient.GetCounts()
		if err != nil {
			slog.Warn("Failed to get counts from azisaba api", slog.Any("error", err))
			return
		}
		client.WriteTotal(res.TotalPlayers)
		for name, game := range res.Games {
			client.WriteGame(name, game)
		}
	})

	fmt.Println("See you!")
}

func breakableLoop(stopSignal chan os.Signal, tickDuration time.Duration, onTick func()) {
	ticker := time.NewTicker(tickDuration)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			onTick()
		case <-stopSignal:
			return
		}
	}
}
