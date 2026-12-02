package booking

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/octaviookumu/cinema-seat-booking/internal/utils"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc}
}

type seatInfo struct {
	SeatID    string `json:"seat_id"`
	UserID    string `json:"user_id"`
	Booked    bool   `json:"booked"`
	Confirmed bool   `json:"confirmed"`
}

func (h *Handler) ListSeats(w http.ResponseWriter, r *http.Request) {
	movieID := r.PathValue("movieID") // gets id from path variable
	bookings := h.svc.ListBookings(movieID)

	seats := make([]seatInfo, 0, len(bookings))
	for _, b := range bookings {
		seats = append(seats, seatInfo{
			SeatID:    b.SeatID,
			UserID:    b.UserID,
			Booked:    true,
			Confirmed: b.Status == "confirmed",
		})
	}
	utils.WriteJSON(w, http.StatusOK, seats)
}

func (h *Handler) HoldSeat(w http.ResponseWriter, r *http.Request) {
	movieID := r.PathValue("movieID")
	seatID := r.PathValue("seatID")

	var req HoldRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	data := Booking{
		MovieID: movieID,
		SeatID:  seatID,
		UserID:  req.UserID,
	}

	session, err := h.svc.Book(data)
	if err != nil {
		writeBookingError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusCreated, HoldResponse{
		SeatID:    seatID,
		MovieID:   session.MovieID,
		SessionID: session.ID,
		ExpiresAt: session.ExpiresAt.Format(time.RFC3339),
	})
}

func (h *Handler) ConfirmSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionID")

	var req HoldSeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		return
	}

	if req.UserID == "" {
		utils.Error(w, "user id is required", http.StatusBadRequest)
		return
	}

	session, err := h.svc.ConfirmSession(r.Context(), sessionID, req.UserID)
	if err != nil {
		log.Println(err)
		return
	}

	utils.WriteJSON(w, http.StatusOK, SessionResponse{
		SessionID: session.ID,
		MovieID:   session.MovieID,
		SeatID:    session.SeatID,
		UserID:    req.UserID,
		Status:    session.Status,
	})
}

func (h *Handler) ReleaseSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionID")

	var req HoldSeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		return
	}

	if req.UserID == "" {
		utils.Error(w, "user id is required", http.StatusBadRequest)
		return
	}

	err := h.svc.ReleaseSession(r.Context(), sessionID, req.UserID)
	if err != nil {
		log.Println(err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeBookingError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrSeatAlreadyBooked):
		utils.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, ErrSessionNotFound):
		utils.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrNotSessionOwner):
		utils.Error(w, err.Error(), http.StatusForbidden)
	default:
		log.Println(err) // keep internals out of the response
		utils.Error(w, "internal error", http.StatusInternalServerError)
	}
}
