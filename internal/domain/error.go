package domain

import "errors"

var ErrHomeNotFound = errors.New("home not found")
var ErrDatesUnavailable = errors.New("dates are not available")

var ErrBookingNotFound = errors.New("booking not found")

var ErrNoRowsUpdated = errors.New("no rows updated")

var ErrInvalidBookingStatusTransition = errors.New("invalid booking status transition")

var ErrInvalidDates = errors.New("invalid booking dates")

var ErrPartnerNotFound = errors.New("partner not found")
