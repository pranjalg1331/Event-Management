package handlers


import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/pranjalg1331/event-management/models"
)


// GET /events
func GetEvents(c *gin.Context) {
    var events []models.Event
    if err := db.Find(&events).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch events"})
        return
    }
    c.JSON(http.StatusOK, events)
}
