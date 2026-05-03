package domain

import "time"

// todo check
type Home struct {
	ID            string     `json:"id"`
	HostName      string     `json:"host_name"`
	HostPhone     string     `json:"host_phone"`
	Title         string     `json:"title"`
	Description   *string    `json:"description"`
	District      string     `json:"district"`
	Village       string     `json:"village"`
	PricePerNight float64    `json:"price_per_night"`
	MaxGuests     int        `json:"max_guests"`
	Amenities     []string   `json:"amenities"`
	Photos        []string   `json:"photos"`
	IsActive      bool       `json:"is_active"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     *time.Time `json:"updated_at"`
}
