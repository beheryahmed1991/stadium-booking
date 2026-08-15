package booking

// Booking represents a confirmed seat reservation.
type Booking struct {
	ID      string
	MathcID string
	SeatID  string
	UserID  string
	Status  string
}

type BookingStore interface {
	Book(b Booking) (Booking, error)
	ListBookings(MatchID string) []Booking
}
