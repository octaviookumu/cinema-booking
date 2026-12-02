package booking

import (
	"context"
	"errors"
	"time"
)

var (
	ErrSeatAlreadyBooked = errors.New("seat is already taken")
	ErrSessionNotFound   = errors.New("session not found or expired")
	ErrNotSessionOwner   = errors.New("session belongs to another user")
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
	ConfirmSession(ctx context.Context, sessionID string, userID string) (Booking, error)
	ReleaseSession(ctx context.Context, sessionID string, userID string) error
}

type HoldRequest struct {
	UserID string `json:"user_id"`
}

type HoldResponse struct {
	SessionID string `json:"session_id"`
	MovieID   string `json:"movie_id"`
	SeatID    string `json:"seat_id"`
	ExpiresAt string `json:"expires_at"`
}

type HoldSeatRequest struct {
	UserID string `json:"user_id"`
}

type SessionResponse struct {
	SessionID string `json:"session_id"`
	MovieID   string `json:"movie_id"`
	SeatID    string `json:"seat_id"`
	UserID    string `json:"user_id"`
	Status    string `json:"status"`
	ExpiresAt string `json:"expires_at,omitempty"`
}
