package domain

import "time"

type Partner struct {
	ID        string
	Name      string
	Phone     string
	Email     *string
	Status    string
	CreatedAt time.Time
	UpdatedAt *time.Time
}
