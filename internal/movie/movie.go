package movie

import (
	"net/http"

	"github.com/octaviookumu/cinema-seat-booking/internal/utils"
)

// what the frontend is expecting
type movieResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Rows        int    `json:"rows"`
	SeatsPerRow int    `json:"seats_per_row"`
}

var movies = []movieResponse{
	{ID: "odyssey", Title: "Odyssey", Rows: 5, SeatsPerRow: 8},
	{ID: "dune", Title: "Dune: Part Three", Rows: 4, SeatsPerRow: 6},
}

// handler for listing movies
func ListMovies(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, movies)
}
