package models

import (
    "time"
)

// --- Role constants for safety in code ---
const (
    RoleUser  = "user"
    RoleAdmin = "admin"
)

// --- Booking status constants ---
const (
    BookingActive   = "active"
    BookingCanceled = "canceled"
    BookingConfirmed = "confirmed"
)

// User represents a platform user (attendee/admin)
type User struct {
    ID        uint      `gorm:"primaryKey"`
    Name      string    `gorm:"size:100;not null"`
    Email     string    `gorm:"uniqueIndex;not null"`
    Password  string    `gorm:"not null"`
    Role      string    `gorm:"type:varchar(20);not null;default:'user'"` // 'user' or 'admin'
    CreatedAt time.Time
    UpdatedAt time.Time
    Bookings []Booking
}

// Event represents an event
type Event struct {
    ID          uint      `gorm:"primaryKey"`
    Name        string    `gorm:"size:200;not null"`
    Venue       string    `gorm:"size:200;not null"`
    StartTime   time.Time `gorm:"not null"`
    EndTime     time.Time `gorm:"not null"`
    Capacity    uint      `gorm:"not null"`
    BookedCount uint      `gorm:"default:0"` // track booked seats
    Version     int       `gorm:"default:1"`

    CreatedAt time.Time
    UpdatedAt time.Time

    Bookings []Booking


}

// Booking represents a user's ticket booking for an event
type Booking struct {
    ID        uint      `gorm:"primaryKey"`
    UserID    uint      `gorm:"not null;index"`
    EventID   uint      `gorm:"not null;index"`
    Status    string    `gorm:"type:varchar(20);not null;default:'active'"` // 'active' or 'canceled'
    CreatedAt time.Time
    UpdatedAt time.Time

    User  User  `gorm:"foreignKey:UserID"`
    Event Event `gorm:"foreignKey:EventID"`
}
