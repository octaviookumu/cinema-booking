package booking

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// Redis is single-threaded, so two simultaneous requests are serialised. One caller wins. No races

const defaultHoldTTL = 2 * time.Minute

// RedisStore implements session-based seat booking backed by Redis.
//
// Key design:
//
//	seat:{movieID}:{seatID}   → session JSON (TTL = held, no TTL = confirmed)
//	session:{sessionID}       → seat key     (reverse lookup)
type RedisStore struct {
	rdb *redis.Client
}

func NewRedisStore(rdb *redis.Client) *RedisStore {
	return &RedisStore{rdb: rdb}
}

// sessionKey builds the reverse-lookup key for a session.
// will use this to fetch the session on redis
func SessionKey(id string) string {
	return fmt.Sprintf("session:%s", id)
}

func (s *RedisStore) Book(b Booking) error {
	session, err := s.hold(b)
	if err != nil {
		return err
	}

	log.Printf("Session booked %v", session)

	return nil
}

// bulk of redis implementation
func (s *RedisStore) hold(b Booking) (Booking, error) {
	id := uuid.New().String()
	now := time.Now()
	ctx := context.Background()
	key := fmt.Sprintf("seat:%s:%s", b.MovieID, b.SeatID)

	b.ID = id
	val, _ := json.Marshal(b)

	// hold (acquire seat) code. later read by ListBookings()
	// key - seat:{movieID}:{seatID}, val - session JSON
	// stores the booking’s JSON (val) under the seat key,
	// such as: seat:screen-1:A1 → {"ID":"...","MovieID":"screen-1","SeatID":"A1",...}
	// prevents two users from holding the same seat at once
	res := s.rdb.SetArgs(ctx, key, val, redis.SetArgs{
		Mode: "NX", // set if not exists
		TTL:  defaultHoldTTL,
	})

	ok := res.Val() == "OK"
	if !ok {
		return Booking{}, ErrSeatAlreadyBooked
	}

	// create an entry for a session
	// stores the seat key as the value under a session key, such as
	// session:booking-123 → seat:screen-1:A1
	s.rdb.Set(ctx, SessionKey(id), key, defaultHoldTTL)

	return Booking{
		ID:        id,
		MovieID:   b.MovieID,
		SeatID:    b.SeatID,
		UserID:    b.UserID,
		Status:    "held",
		ExpiresAt: now.Add(defaultHoldTTL),
	}, nil
}

// e.g bookings := store.ListBookings("screen-1")
func (s *RedisStore) ListBookings(movieId string) []Booking {
	pattern := fmt.Sprintf("seat:%s:*", movieId) // pattern to match all seats for the given movie (seat:screen-1:*)
	var sessions []Booking

	ctx := context.Background()

	// scan for keys matching the pattern and fetch their values
	// Scan returns results in batches, the iterator lets the code process them one at a time.
	// For movie screen-1, it looks for keys like seat:screen-1:A1
	iter := s.rdb.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {

		// iter.Val() is the current key. Get retrieves the value stored at that key.
		// In hold, that value was created by json.Marshal(b), so it should be JSON representing a booking
		val, err := s.rdb.Get(ctx, iter.Val()).Result()
		if err != nil {
			continue
		}

		session, err := parseSession(val)
		if err != nil {
			continue
		}

		sessions = append(sessions, session) // append the session to the result list
	}

	return sessions
}

// converts a Redis value from JSON text back into a Go Booking
func parseSession(val string) (Booking, error) {
	var data Booking
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return Booking{}, err
	}
	return Booking{
		ID:      data.ID,
		MovieID: data.MovieID,
		SeatID:  data.SeatID,
		UserID:  data.UserID,
		Status:  data.Status,
	}, nil
}
