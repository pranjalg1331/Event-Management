package main

import (
	"log"
	"os"

	"github.com/pranjalg1331/event-management/services"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// ------------------------
	// 1️⃣ Load DB connection
	// ------------------------
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Database connected! Running pricing adjustment...")

	// ------------------------
	// 2️⃣ Run pricing logic
	// ------------------------
	if err := services.AdjustEventPrices(db); err != nil {
		log.Fatalf("Pricing adjustment failed: %v", err)
	}

	log.Println("✅ Pricing adjustment completed successfully")
}
