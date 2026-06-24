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

type BookingSummaryResponse struct {
	ID         string  `json:"id"`
	HomeTitle  string  `json:"home_title"`
	GuestName  string  `json:"guest_name"`
	GuestPhone string  `json:"guest_phone"`
	GuestCount int     `json:"guest_count"`
	CheckIn    string  `json:"check_in"`
	CheckOut   string  `json:"check_out"`
	TotalPrice float64 `json:"total_price"`
	Status     string  `json:"status"`
	Comment    *string `json:"comment"`
	CreatedAt  string  `json:"created_at"`
}
