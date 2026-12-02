package booking

import (
	"errors"
	"time"
)

var (
	ErrSeatAlreadyBooked = errors.New("seat is already taken")
)

// Booking represents a confirmed seat reservation.
type Booking struct {
	ID        string
	MovieID   string
	SeatID    string
	UserID    string
	Status    string
	ExpiresAt time.Time
}

// the interface we'll use dependency injection for. Will create multiple implementations of the same store
type BookingStore interface {
	Book(b Booking) (Booking, error)
	ListBookings(movieID string) []Booking
}

type HoldRequest struct {
	UserID string `json:"user_id"`
}

type HoldResponse struct {
	SessionID string `json:"session_id"`
	MovieID   string `json:"movieID"`
	SeatID    string `json:"seat_id"`
	ExpiresAt string `json:"expires_at"`
}
