package domain

import "time"

// todo check
type Home struct {
	ID            string
	HostName      string
	HostPhone     string
	Title         string
	Description   *string
	District      string
	Village       string
	PricePerNight float64
	MaxGuests     int
	Amenities     []string
	Photos        []string
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     *time.Time
}
