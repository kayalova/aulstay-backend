package domain

import "errors"

var ErrHomeNotFound = errors.New("home not found")
var ErrDatesUnavailable = errors.New("dates are not available")
