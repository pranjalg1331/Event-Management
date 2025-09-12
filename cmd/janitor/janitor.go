// cmd/janitor/janitor.go
package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	redisclient "github.com/pranjalg1331/event-management/services/redis"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	redisURL := os.Getenv("UPSTASH_REDIS_URL")
	redisPassword := os.Getenv("UPSTASH_REDIS_PASSWORD")
	if redisURL == "" || redisPassword == "" {
		log.Fatal("Please set UPSTASH_REDIS_URL and UPSTASH_REDIS_PASSWORD environment variables")
	}

	redisclient.InitRedis(redisURL, redisPassword)
	log.Println("Redis connected! Running janitor...")

	// Run the janitor once and exit (cron will rerun it on schedule)
	redisclient.CleanupExpiredReservations()
}
