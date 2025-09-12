package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	redisclient "github.com/pranjalg1331/event-management/services/redis"
	"github.com/pranjalg1331/event-management/utils"
)

type AnalyticsResponse struct {
	TotalBookings       int64                           `json:"total_bookings"`
	MostPopularEvents   []utils.PopularEventResponse    `json:"most_popular_events"`
	CapacityUtilization []utils.UtilizationResponse     `json:"capacity_utilization"`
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


// handlers/analytics.go
func GetPopularEvents(c *gin.Context) {
    cacheKey := "analytics:popular_events"

    cached, err := redisclient.RDB().Get(redisclient.Ctx(), cacheKey).Result()
    if err == nil && cached != "" {
        var result []utils.PopularEventResponse
        if err := json.Unmarshal([]byte(cached), &result); err == nil {
            c.JSON(http.StatusOK, result)
            return
        }
    }

    result, err := utils.GetMostPopularEvents(db)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
        return
    }

    data, _ := json.Marshal(result)
    redisclient.RDB().Set(redisclient.Ctx(), cacheKey, data, 5*time.Minute)

    c.JSON(http.StatusOK, result)
}

func GetCapacityUtilization(c *gin.Context) {
    cacheKey := "analytics:capacity_utilization"

    cached, err := redisclient.RDB().Get(redisclient.Ctx(), cacheKey).Result()
    if err == nil && cached != "" {
        var result []utils.UtilizationResponse
        if err := json.Unmarshal([]byte(cached), &result); err == nil {
            c.JSON(http.StatusOK, result)
            return
        }
    }

    result, err := utils.GetCapacityUtilization(db)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
        return
    }

    data, _ := json.Marshal(result)
    redisclient.RDB().Set(redisclient.Ctx(), cacheKey, data, 5*time.Minute)

    c.JSON(http.StatusOK, result)
}
