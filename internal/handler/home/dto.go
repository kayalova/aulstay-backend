package home

type BookedPeriod struct {
	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`
}

type GetOneResponse struct {
	ID            string         `json:"id"`
	Title         string         `json:"title"`
	Description   *string        `json:"description"`
	District      string         `json:"district"`
	Village       string         `json:"village"`
	PricePerNight float64        `json:"price_per_night"`
	MaxGuests     int            `json:"max_guests"`
	Amenities     []string       `json:"amenities"`
	Photos        []string       `json:"photos"`
	BookedPeriods []BookedPeriod `json:"booked_periods"`
}

type GetAllResponseItem struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Description   *string  `json:"description"`
	District      string   `json:"district"`
	Village       string   `json:"village"`
	PricePerNight float64  `json:"price_per_night"`
	MaxGuests     int      `json:"max_guests"`
	Amenities     []string `json:"amenities"`
	Photos        []string `json:"photos"`
}

type CalendarResponse struct {
	ID            string         `json:"id"`
	BookedPeriods []BookedPeriod `json:"booked_periods"`
}

type CreateHomeRequest struct {
	HostName      string   `json:"host_name"`
	HostPhone     string   `json:"host_phone"`
	Title         string   `json:"title"`
	Description   *string  `json:"description"`
	District      string   `json:"district"`
	Village       string   `json:"village"`
	PricePerNight float64  `json:"price_per_night"`
	MaxGuests     int      `json:"max_guests"`
	Amenities     []string `json:"amenities"`
	Photos        []string `json:"photos"`
}
