package utils

import (
	"github.com/pranjalg1331/event-management/models"
	"gorm.io/gorm"
)

type PopularEventResponse struct {
    EventID  uint   `json:"event_id"`
    Name     string `json:"name"`
    Bookings int64  `json:"bookings"`
}

type UtilizationResponse struct {
    EventID     uint    `json:"event_id"`
    Name        string  `json:"name"`
    Capacity    uint    `json:"capacity"`
    Booked      int64   `json:"booked"`
    Utilization float64 `json:"utilization"`
}

type CancellationRateResponse struct {
    TotalConfirmed int64   `json:"total_confirmed"`
    TotalCanceled  int64   `json:"total_canceled"`
    Rate           float64 `json:"rate"` // percentage
}

// Total confirmed bookings
func GetTotalBookings(db *gorm.DB) (int64, error) {
    var total int64
    err := db.Model(&models.Booking{}).
        Where("status = ?", models.BookingConfirmed).
        Count(&total).Error
    return total, err
}

// Top 5 most popular events
func GetMostPopularEvents(db *gorm.DB) ([]PopularEventResponse, error) {
    var popular []PopularEventResponse
    err := db.Table("bookings").
        Select("events.id as event_id, events.name as name, COUNT(bookings.id) as bookings").
        Joins("JOIN events ON bookings.event_id = events.id").
        Where("bookings.status = ?", models.BookingConfirmed).
        Group("events.id, events.name").
        Order("bookings DESC").
        Limit(5).
        Scan(&popular).Error
    return popular, err
}

// Capacity utilization per event
func GetCapacityUtilization(db *gorm.DB) ([]UtilizationResponse, error) {
    var events []models.Event
    if err := db.Find(&events).Error; err != nil {
        return nil, err
    }

    utilization := make([]UtilizationResponse, 0, len(events))
    for _, e := range events {
        var booked int64
        if err := db.Model(&models.Booking{}).
            Where("event_id = ? AND status = ?", e.ID, models.BookingConfirmed).
            Count(&booked).Error; err != nil {
            return nil, err
        }

        percent := 0.0
        if e.Capacity > 0 {
            percent = (float64(booked) / float64(e.Capacity)) * 100
        }

        utilization = append(utilization, UtilizationResponse{
            EventID:     e.ID,
            Name:        e.Name,
            Capacity:    e.Capacity,
            Booked:      booked,
            Utilization: percent,
        })
    }

    return utilization, nil
}

// Cancellation rates
func GetCancellationRates(db *gorm.DB) (CancellationRateResponse, error) {
    var confirmed, canceled int64

    if err := db.Model(&models.Booking{}).
        Where("status = ?", models.BookingConfirmed).
        Count(&confirmed).Error; err != nil {
        return CancellationRateResponse{}, err
    }

    if err := db.Model(&models.Booking{}).
        Where("status = ?", models.BookingCanceled).
        Count(&canceled).Error; err != nil {
        return CancellationRateResponse{}, err
    }

    rate := 0.0
    if confirmed+canceled > 0 {
        rate = (float64(canceled) / float64(confirmed+canceled)) * 100
    }

    return CancellationRateResponse{
        TotalConfirmed: confirmed,
        TotalCanceled:  canceled,
        Rate:           rate,
    }, nil
}
