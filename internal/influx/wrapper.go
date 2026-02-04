package influx

import (
	"log/slog"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/sysnote8main/aziapi"
	"github.com/sysnote8main/influxazi/internal/config"
)

func NewClient(config config.InfluxConfig) *Client {
	// Create a client and async write api
	influxClient := influxdb2.NewClient(config.Url, config.Token)
	writeApi := influxClient.WriteAPI(config.Org, config.Bucket)

	// Error handling
	go func() {
		for err := range writeApi.Errors() {
			slog.Error("Failed to write", slog.Any("error", err))
		}
	}()

	// Create wrapped client
	client := Client{
		InfluxClient: influxClient,
		WriteApi:     writeApi,
	}

	// return pointer of client
	return &client
}

type Client struct {
	InfluxClient influxdb2.Client
	WriteApi     api.WriteAPI
}

func (c *Client) Close() {
	c.WriteApi.Flush()
	c.InfluxClient.Close()
}

func (c *Client) WriteTotal(players int) {
	totalPoint := influxdb2.NewPointWithMeasurement("aziapi").
		AddTag("name", "total").
		AddField("players", players).
		SetTime(time.Now())
	c.WriteApi.WritePoint(totalPoint)
}

func (c *Client) WriteGame(name string, res aziapi.CountsResponseGame) {
	serverPoint := influxdb2.NewPointWithMeasurement("aziapi").
		AddTag("name", name).
		AddField("players", res.Players).
		SetTime(time.Now())
	c.WriteApi.WritePoint(serverPoint)

	// Write each mode player counts
	for mode, modePlayers := range res.Modes {
		modePoint := influxdb2.NewPointWithMeasurement("aziapi").
			AddTag("name", name).
			AddTag("mode", mode).
			AddField("players", modePlayers).
			SetTime(time.Now())
		c.WriteApi.WritePoint(modePoint)
	}
}
