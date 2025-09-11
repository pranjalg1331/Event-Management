// services/pricing.go
package services

import (
	"fmt"
	"log"
	"time"

	"github.com/pranjalg1331/event-management/models"
	"github.com/pranjalg1331/event-management/utils"
	"gorm.io/gorm"
)

func AdjustEventPrices(db *gorm.DB) error {
	// --- Fetch analytics ---
	utilizationData, err := utils.GetCapacityUtilization(db)
	if err != nil {
		return err
	}

	popularEvents, err := utils.GetMostPopularEvents(db)
	if err != nil {
		return err
	}

	// --- Build lookup maps for O(1) access ---
	utilMap := make(map[uint]float64)
	for _, u := range utilizationData {
		utilMap[u.EventID] = u.Utilization
	}
	popularMap := make(map[uint]bool)
	for _, p := range popularEvents {
		popularMap[p.EventID] = true
	}

	// --- Fetch all events ---
	var events []models.Event
	if err := db.Find(&events).Error; err != nil {
		return err
	}

	// --- Adjust pricing per event ---
	for _, e := range events {
		util := utilMap[e.ID] // 0 if not found
		newPrice := applyPricingRules(e, util, popularMap[e.ID])
		if newPrice < e.BasePrice {
			newPrice = e.BasePrice // never go below base price
		}
		// Update only if price changed
		if fmt.Sprintf("%.2f", newPrice) != fmt.Sprintf("%.2f", e.Price) {
			if err := db.Model(&models.Event{}).
				Where("id = ?", e.ID).
				Update("price", newPrice).Error; err != nil {
				return err
			}
			fmt.Printf("Updated event %s (ID %d): Old Price=%.2f New Price=%.2f\n",
				e.Name, e.ID, e.Price, newPrice)
		}
	}

	return nil
}

// applyPricingRules encapsulates all the business logic
func applyPricingRules(e models.Event, utilization float64,isPopular bool) float64 {
	newPrice := e.Price

	// Rule 1: Utilization demand-based
	switch {
	case utilization > 80:
		newPrice *= 1.25
	case utilization > 60:
		newPrice *= 1.10
	case utilization < 30:
		newPrice *= 0.85
	}

	// Rule 2: Popular event premium
	if isPopular {
		newPrice *= 1.10
	}

	// Rule 3: Last-minute surge
	hoursLeft := time.Until(e.StartTime).Hours()
	if hoursLeft < 24 && utilization > 70 {
		newPrice *= 1.20
	}

	return newPrice
}


// services/pricing.go
func StartPriceScheduler(db *gorm.DB) {
    ticker := time.NewTicker(10 * time.Minute)
    go func() {
        for {
            <-ticker.C
            log.Println("Running dynamic pricing update...")
            if err := AdjustEventPrices(db); err != nil {
                log.Printf("Dynamic pricing failed: %v", err)
            }
        }
    }()
}
