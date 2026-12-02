package booking

type Service struct {
	store BookingStore // dependency injection of the store
}

func NewService(store BookingStore) *Service {
	return &Service{store}
}

func (s *Service) Book(b Booking) (Booking, error) { // a Sessions == Booking
	return s.store.Book(b)
}

func (s *Service) ListBookings(movieId string) []Booking {
	return s.store.ListBookings(movieId)
}
