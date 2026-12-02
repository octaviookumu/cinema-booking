package booking

import "context"

type Service struct {
	store BookingStore // dependency injection of the store
}

func NewService(store BookingStore) *Service {
	return &Service{store}
}

func (s *Service) Book(b Booking) (Booking, error) { // a Sessions == Booking
	return s.store.Book(b)
}

func (s *Service) ListBookings(movieID string) []Booking {
	return s.store.ListBookings(movieID)
}

func (s *Service) ConfirmSession(ctx context.Context, sessionID string, userID string) (Booking, error) {
	return s.store.ConfirmSession(ctx, sessionID, userID)
}

func (s *Service) ReleaseSession(ctx context.Context, sessionID string, userID string) error {
	return s.store.ReleaseSession(ctx, sessionID, userID)
}
