package handlers

import (
    "net/http"
    "strconv"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/pranjalg1331/event-management/models"
    redisclient "github.com/pranjalg1331/event-management/services/redis"
    "github.com/pranjalg1331/event-management/utils"
)

type AnalyticsResponse struct {
    TotalBookings       int64                   `json:"total_bookings"`
    MostPopularEvents   []utils.PopularEventResponse  `json:"most_popular_events"`
    CapacityUtilization []utils.UtilizationResponse   `json:"capacity_utilization"`
    CancellationRates   utils.CancellationRateResponse `json:"cancellation_rates"`
}


func GetAnalytics(c *gin.Context) {
    totalBookings, err := utils.GetTotalBookings(db)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch total bookings"})
        return
    }

    popular, err := utils.GetMostPopularEvents(db)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch popular events"})
        return
    }

    utilization, err := utils.GetCapacityUtilization(db)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch utilization"})
        return
    }

    cancellationRates, err := utils.GetCancellationRates(db)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch cancellation rates"})
        return
    }

    c.JSON(http.StatusOK, AnalyticsResponse{
        TotalBookings:       totalBookings,
        MostPopularEvents:   popular,
        CapacityUtilization: utilization,
        CancellationRates:   cancellationRates,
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
