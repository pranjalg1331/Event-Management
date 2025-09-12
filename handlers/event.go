package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pranjalg1331/event-management/models"
	redisclient "github.com/pranjalg1331/event-management/services/redis"
	"github.com/pranjalg1331/event-management/utils"
)

// GET /events
func GetEvents(c *gin.Context) {
    cacheKey := "events:upcoming"

    // 1️⃣ Try Redis cache
    cached, err := redisclient.RDB().Get(redisclient.Ctx(), cacheKey).Result()
    if err == nil && cached != "" {
        var events []models.Event
        if err := json.Unmarshal([]byte(cached), &events); err == nil {
            c.JSON(http.StatusOK, events)
            return
        }
    }

    // 2️⃣ Fallback → DB
    var events []models.Event
    if err := db.Find(&events).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch events"})
        return
    }

    // 3️⃣ Cache result
    data, _ := json.Marshal(events)
    redisclient.RDB().Set(redisclient.Ctx(), cacheKey, data, 1*time.Minute)

    c.JSON(http.StatusOK, events)
}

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