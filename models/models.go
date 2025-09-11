package models

import (
	"time"

	"gorm.io/gorm"
)

// Role constants
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// Booking status constants
const (
	BookingActive    = "active"
	BookingCanceled  = "canceled"
	BookingConfirmed = "confirmed"
)

// User model
type User struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"size:100;not null"`
	Email     string `gorm:"uniqueIndex;not null"` // keep unique index for auth
	Password  string `gorm:"not null" json:"-"`
	Role      string `gorm:"type:varchar(20);not null;default:'user'"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Bookings  []Booking
}

// Event model
type Event struct {
	ID          uint      `gorm:"primaryKey"`
	Name        string    `gorm:"size:200;not null"`
	Venue       string    `gorm:"size:200;not null"`
	StartTime   time.Time `gorm:"not null;index"` // index for upcoming/browse
	EndTime     time.Time `gorm:"not null"`
	Capacity    uint      `gorm:"not null"`
	BookedCount uint      `gorm:"default:0"` // do NOT index (write-hot)
	Version     int       `gorm:"default:1"`
	Price       float64   `gorm:"not null;default:100"`
    BasePrice float64 `gorm:"not null;default:100"`
	CreatedAt   time.Time
	UpdatedAt   time.Time

	Bookings []Booking
}

func (e *Event) BeforeCreate(tx *gorm.DB) (err error) {
	if e.BasePrice == 0 {
		e.BasePrice = e.Price
	}
	return
}

// Booking model
type Booking struct {
	ID        uint   `gorm:"primaryKey"`
	UserID    uint   `gorm:"not null;index;uniqueIndex:idx_user_event"` // indexed & part of composite unique
	EventID   uint   `gorm:"not null;index;uniqueIndex:idx_user_event"` // indexed & part of composite unique
	Status    string `gorm:"type:varchar(20);not null;default:'active'"`
	CreatedAt time.Time
	UpdatedAt time.Time
	User      User  `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE"`
	Event     Event `gorm:"foreignKey:EventID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE"`
}
