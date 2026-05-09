package booking

type CreateBookingRequest struct {
	HomeID     string  `json:"home_id"`
	CheckIn    string  `json:"check_in"`
	CheckOut   string  `json:"check_out"`
	GuestName  string  `json:"guest_name"`
	GuestPhone string  `json:"guest_phone"`
	GuestEmail string  `json:"guest_email"`
	GuestCount int     `json:"guest_count"`
	Comment    *string `json:"comment"`
}
