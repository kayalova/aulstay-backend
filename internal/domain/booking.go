package domain

import "time"

type BookedPeriod struct {
	CheckIn  time.Time
	CheckOut time.Time
}

type Booking struct {
	ID         string
	HomeID     string
	GuestName  string
	GuestPhone string
	GuestEmail string
	GuestCount int
	CheckIn    time.Time
	CheckOut   time.Time
	Comment    *string
	TotalPrice float64
	Status     string
	AdminNotes *string
	CreatedAt  time.Time
	UpdatedAt  *time.Time
}

type BookingSummary struct {
	ID         string
	HomeTitle  string
	GuestName  string
	GuestPhone string
	GuestCount int
	CheckIn    time.Time
	CheckOut   time.Time
	TotalPrice float64
	Status     string
	Comment    *string
	CreatedAt  time.Time
}

const StatusConfirmed = "confirmed"
const StatusCompleted = "completed"
const StatusCancelled = "cancelled"
const StatusPending = "pending"
