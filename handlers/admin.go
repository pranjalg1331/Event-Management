package handlers

import (
    "net/http"
    "strconv"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/pranjalg1331/event-management/models"
    redisclient "github.com/pranjalg1331/event-management/redis"
)

// AnalyticsResponse defines the response structure for admin analytics
type AnalyticsResponse struct {
    TotalBookings      int64                   `json:"total_bookings"`
    MostPopularEvents  []PopularEventResponse  `json:"most_popular_events"`
    CapacityUtilization []UtilizationResponse  `json:"capacity_utilization"`
}

// PopularEventResponse holds event popularity stats
type PopularEventResponse struct {
    EventID   uint   `json:"event_id"`
    Name      string `json:"name"`
    Bookings  int64  `json:"bookings"`
}

// UtilizationResponse holds capacity utilization per event
type UtilizationResponse struct {
    EventID    uint    `json:"event_id"`
    Name       string  `json:"name"`
    Capacity   uint    `json:"capacity"`
    Booked     int64   `json:"booked"`
    Utilization float64 `json:"utilization_percent"`
}

// GetAnalytics returns overall booking analytics (admin only)
func GetAnalytics(c *gin.Context) {
    // --- 1. Total active bookings ---
    var totalBookings int64
    if err := db.Model(&models.Booking{}).
        Where("status = ?", models.BookingConfirmed).
        Count(&totalBookings).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch total bookings"})
        return
    }

    // --- 2. Most popular events ---
    var popular []PopularEventResponse
    if err := db.Table("bookings").
        Select("events.id as event_id, events.name as name, COUNT(bookings.id) as bookings").
        Joins("JOIN events ON bookings.event_id = events.id").
        Where("bookings.status = ?", models.BookingConfirmed).
        Group("events.id, events.name").
        Order("bookings DESC").
        Limit(5).
        Scan(&popular).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch popular events"})
        return
    }

    // --- 3. Capacity utilization ---
    var events []models.Event
    if err := db.Find(&events).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch events"})
        return
    }

    utilization := make([]UtilizationResponse, 0, len(events))
    for _, e := range events {
        var booked int64
        if err := db.Model(&models.Booking{}).
            Where("event_id = ? AND status = ?", e.ID, models.BookingConfirmed).
            Count(&booked).Error; err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to count bookings"})
            return
        }

        percent := 0.0
        if e.Capacity > 0 {
            percent = (float64(booked) / float64(e.Capacity)) * 100
        }

        utilization = append(utilization, UtilizationResponse{
            EventID:    e.ID,
            Name:       e.Name,
            Capacity:   e.Capacity,
            Booked:     booked,
            Utilization: percent,
        })
    }

    // --- Final response ---
    c.JSON(http.StatusOK, AnalyticsResponse{
        TotalBookings:      totalBookings,
        MostPopularEvents:  popular,
        CapacityUtilization: utilization,
    })
}



// CreateEvent creates a new event and syncs Redis available seats
func CreateEvent(c *gin.Context) {
    var req struct {
        Name      string    `json:"name" binding:"required"`
        Venue     string    `json:"venue" binding:"required"`
        StartTime time.Time `json:"start_time" binding:"required"`
        EndTime   time.Time `json:"end_time" binding:"required"`
        Capacity  uint      `json:"capacity" binding:"required"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    event := models.Event{
        Name:      req.Name,
        Venue:     req.Venue,
        StartTime: req.StartTime,
        EndTime:   req.EndTime,
        Capacity:  req.Capacity,
    }

    if err := db.Create(&event).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create event"})
        return
    }

    // Sync available seats in Redis
    if err := redisclient.SyncEventCapacity(event.ID, event.Capacity, event.BookedCount); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to sync Redis"})
        return
    }

    c.JSON(http.StatusCreated, event)
}

// UpdateEvent updates an existing event (admin only)
func UpdateEvent(c *gin.Context) {
    eventIDParam := c.Param("id")
    eventIDUint, err := strconv.ParseUint(eventIDParam, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event id"})
        return
    }
    eventID := uint(eventIDUint)

    var req struct {
        Name      string    `json:"name"`
        Venue     string    `json:"venue"`
        StartTime time.Time `json:"start_time"`
        EndTime   time.Time `json:"end_time"`
        Capacity  uint      `json:"capacity"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    var event models.Event
    if err := db.First(&event, eventID).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
        return
    }

    // Update fields if provided
    if req.Name != "" {
        event.Name = req.Name
    }
    if req.Venue != "" {
        event.Venue = req.Venue
    }
    if !req.StartTime.IsZero() {
        event.StartTime = req.StartTime
    }
    if !req.EndTime.IsZero() {
        event.EndTime = req.EndTime
    }

    // Handle capacity update
    if req.Capacity > 0 {
        event.Capacity = req.Capacity
        // Sync Redis with new available seats
        if err := redisclient.SyncEventCapacity(event.ID, event.Capacity, event.BookedCount); err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to sync Redis"})
            return
        }
    }

    if err := db.Save(&event).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update event"})
        return
    }

    c.JSON(http.StatusOK, event)
}
