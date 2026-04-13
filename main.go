package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
)

type Bill struct {
	Type   string  `json:"type" binding:"required"`
	Amount float64 `json:"amount" binding:"required"`
	Date   string  `json:"date" binding:"required"`
}

func mustLookupEnv(key string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		log.Fatalf("Environment variable %s is required", key)
	}
	return value
}

var (
	influxDBUrl    = mustLookupEnv("INFLUX_URL")
	influxDBToken  = mustLookupEnv("INFLUX_TOKEN")
	influxDBOrg    = mustLookupEnv("INFLUX_ORG")
	influxDBBucket = mustLookupEnv("INFLUX_BUCKET")
)

func main() {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.POST("/bills", func(c *gin.Context) {
		var bills []Bill
		if err := c.ShouldBindJSON(&bills); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		client := influxdb2.NewClient(influxDBUrl, influxDBToken)
		defer client.Close()

		writeAPI := client.WriteAPIBlocking(influxDBOrg, influxDBBucket)

		for _, bill := range bills {
			t, err := time.Parse("2006-01-02", bill.Date)
			if err != nil {
				log.Printf("Error parsing date for %s: %v", bill.Type, err)
				continue
			}

			p := influxdb2.NewPoint(bill.Type,
				map[string]string{"unit": "dollar"},
				map[string]interface{}{"amount": bill.Amount},
				t,
			)

			if err := writeAPI.WritePoint(context.Background(), p); err != nil {
				log.Printf("Error writing point to InfluxDB: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to write data to InfluxDB"})
				return
			}
		}

		c.JSON(http.StatusCreated, gin.H{
			"status":  "success",
			"message": fmt.Sprintf("Successfully processed %d bills", len(bills)),
		})
	})

	log.Println("Server starting on :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
