package booking

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/octaviookumu/cinema-seat-booking/internal/adapters/redis"

	"github.com/google/uuid"
)

func TestConcurrentBooking_ExactlyOneWins(t *testing.T) {
	store := NewRedisStore(redis.NewClient("localhost:6379"))
	svc := NewService(store)

	const numGoroutines = 100_000 // 100k users trying to book a seat at the same time

	var (
		successes atomic.Int64
		failures  atomic.Int64
		wg        sync.WaitGroup // lets the test wait until all the goroutines have finished.
	)

	wg.Add(numGoroutines) // tell the wait group how many goroutines to expect

	// start one goroutine per attempt. A goroutine is a lightweight task that Go can run concurrently with other tasks.
	for i := range numGoroutines {

		// Each goroutine tries to book the same seat, A1, for a unique user ID
		go func(userNum int) {
			defer wg.Done() // ensures that attempt is marked finished when the function returns

			_, err := svc.Book(Booking{
				MovieID: "screen-1",
				SeatID:  "A1",
				UserID:  uuid.New().String(),
			})

			// A successful booking increments successes; any error increments failures
			if err == nil {
				successes.Add(1)
			} else {
				failures.Add(1)
			}
		}(i) // passes the current loop number into the parameter userNum
	}
	wg.Wait() // The test pauses here until every goroutine has called Done()

	// there should be one success
	if got := successes.Load(); got != 1 {
		t.Errorf("expected exactly 1 success, got %d", got)
	}

	// there should be 99999 (numGoroutines - 1) failures
	if got := failures.Load(); got != int64(numGoroutines-1) {
		t.Errorf("expected %d failures, got %d", numGoroutines-1, got)
	}
}
