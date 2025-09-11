package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pranjalg1331/event-management/models"
	redisclient "github.com/pranjalg1331/event-management/services/redis"
	"github.com/pranjalg1331/event-management/utils"
	"gorm.io/gorm"
)

type BookingRequest struct {
	UserID  uint
	EventID uint
}

// BookTicket reserves a seat using Redis Upstash
func BookTicket(c *gin.Context) {
	userID := c.GetUint("userID") // from JWT middleware
	eventIDParam := c.Param("id")
	eventIDUint, err := strconv.ParseUint(eventIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
		return
	}
	eventID := uint(eventIDUint)

	var req struct {
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.IdempotencyKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "idempotency_key required"})
		return
	}

	reservationID, expiresAt, err := redisclient.ReserveSeat(eventID, userID, 5*time.Minute, req.IdempotencyKey)
	if err != nil {
		if err.Error() == "sold_out" {
			c.JSON(http.StatusConflict, gin.H{"error": "sold out"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reservation_id": reservationID,
		"expires_at":     expiresAt,
		"message":        "seat reserved, confirm within 5 minutes",
	})
}

// ConfirmReservation finalizes booking in DB
func ConfirmReservation(c *gin.Context) {
	userID := c.GetUint("userID")
	reservationID := c.Param("id")

	resUserID, eventID, err := redisclient.ConfirmReservation(reservationID, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reservation expired or not found"})
		return
	}

	if resUserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized"})
		return
	}

	for retries := 0; retries < 3; retries++ {
		var event models.Event
		if err := db.First(&event, eventID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
			return
		}

		if event.BookedCount >= event.Capacity {
			redisclient.CancelReservation(reservationID, userID)
			c.JSON(http.StatusConflict, gin.H{"error": "event full"})
			return
		}

		tx := db.Model(&models.Event{}).
			Where("id = ? AND version = ?", event.ID, event.Version).
			Updates(map[string]interface{}{
				"booked_count": gorm.Expr("booked_count + ?", 1),
				"version":      event.Version + 1,
			})

		if tx.RowsAffected == 0 {
			continue
		}

		booking := models.Booking{
			UserID:  userID,
			EventID: event.ID,
			Status:  models.BookingConfirmed,
		}
		if err := db.Create(&booking).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
			return
		}

		go func(b models.Booking, e models.Event) {
			var user models.User
			if err := db.First(&user, userID).Error; err != nil {
				fmt.Println("User not found, cannot send email:", err)
				return
			}
			if err := utils.SendBookingConfirmationEmail(user.Email, user.Name, b.ID, e.Name); err != nil {
				fmt.Println("Failed to send booking email:", err)
			}
		}(booking, event)

		c.JSON(http.StatusOK, booking)
		return
	}

	c.JSON(http.StatusConflict, gin.H{"error": "could not confirm due to high concurrency, try again"})
}

// CancelBooking cancels a booking
func CancelBooking(c *gin.Context) {
	userID := c.GetUint("userID")
	bookingID := c.Param("id")

	var booking models.Booking
	if err := db.First(&booking, "id = ? AND user_id = ?", bookingID, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "booking not found"})
		return
	}

	if booking.Status == models.BookingCanceled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "already canceled"})
		return
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		booking.Status = models.BookingCanceled
		if err := tx.Save(&booking).Error; err != nil {
			return err
		}

		return tx.Model(&models.Event{}).
			Where("id = ?", booking.EventID).
			UpdateColumn("booked_count", gorm.Expr("booked_count - ?", 1)).Error
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to cancel booking"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "booking canceled successfully"})
}

// GetBookingHistory fetches all bookings for the user
func GetBookingHistory(c *gin.Context) {
	userID := c.GetUint("userID")

	var bookings []models.Booking
	if err := db.Preload("Event").Where("user_id = ?", userID).Find(&bookings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch booking history"})
		return
	}

	c.JSON(http.StatusOK, bookings)
}
