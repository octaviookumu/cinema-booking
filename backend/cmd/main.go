package main

import (
	"log"
	"net/http"

	"github.com/octaviookumu/cinema-seat-booking/internal/booking"
	"github.com/octaviookumu/cinema-seat-booking/internal/movie"

	"github.com/octaviookumu/cinema-seat-booking/internal/adapters/redis"
)

func main() {
	mux := http.NewServeMux()

	bookingStore := booking.NewRedisStore(redis.NewClient("localhost:6379"))
	bookingService := booking.NewService(bookingStore)
	bookingHandler := booking.NewHandler(bookingService)

	mux.HandleFunc("GET /movies", movie.ListMovies)
	// mux.Handle("GET /", http.FileServer(http.Dir("static")))
	mux.HandleFunc("GET /movies/{movieID}/seats", bookingHandler.ListSeats)
	mux.HandleFunc("POST /movies/{movieID}/seats/{seatID}/hold", bookingHandler.HoldSeat)
	mux.HandleFunc("PUT /sessions/{sessionID}/confirm", bookingHandler.ConfirmSession)
	mux.HandleFunc("DELETE /sessions/{sessionID}", bookingHandler.ReleaseSession)

	mux.Handle("GET /", http.FileServer(http.Dir("frontend/dist/frontend/browser")))

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
