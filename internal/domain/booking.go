package domain

import "time"

type BookedPeriod struct {
	CheckIn  time.Time
	CheckOut time.Time
}
