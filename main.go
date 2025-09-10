package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/pranjalg1331/event-management/handlers"
	"github.com/pranjalg1331/event-management/middleware"
	"github.com/pranjalg1331/event-management/models"
	redisclient "github.com/pranjalg1331/event-management/redis"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// ------------------------
	// 1️⃣ Connect to PostgreSQL
	// ------------------------
	dsn := ""
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	// Auto migrate schema
	if err := db.AutoMigrate(&models.User{}, &models.Event{}, &models.Booking{}); err != nil {
		log.Fatal("failed to migrate database:", err)
	}

	// Initialize handlers with DB reference
	handlers.Init(db)

	// ------------------------
	// 2️⃣ Initialize Upstash Redis
	// ------------------------
	redisURL := os.Getenv("UPSTASH_REDIS_URL")
	redisPassword := os.Getenv("UPSTASH_REDIS_PASSWORD")
	
	// Fallback to hardcoded values (not recommended for production)

	
	if redisURL == "" || redisPassword == "" {
		log.Fatal("Please set UPSTASH_REDIS_URL and UPSTASH_REDIS_PASSWORD environment variables")
	}
	
	redisclient.InitRedis(redisURL, redisPassword)
	log.Println("Redis connected!")

	// run periodic check for expired reservations
	go redisclient.RunJanitor()

	// ------------------------
	// 3️⃣ Setup Gin routes
	// ------------------------
	r := gin.Default()

	// Public auth routes
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	// Protected routes
	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())

	{
		auth.GET("/events", handlers.GetEvents)
		auth.POST("/events/:id/book", handlers.BookTicket)
		auth.POST("/bookings/:id/cancel", handlers.CancelBooking)
		auth.GET("/bookings", handlers.GetBookingHistory)
		auth.POST("/reservations/:id/confirm", handlers.ConfirmReservation)
		admin := r.Group("/admin")
		admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware()) // JWT + role check
		{
			admin.POST("/events", handlers.CreateEvent)
			admin.PUT("/events/:id", handlers.UpdateEvent)
			admin.GET("/analytics", handlers.GetAnalytics)
		}
	}

	


	log.Println("Database and Redis connected! Starting server...")

	// ------------------------
	// 4️⃣ Run server
	// ------------------------
	if err := r.Run(); err != nil {
		log.Fatal("Failed to run server:", err)
	}
}