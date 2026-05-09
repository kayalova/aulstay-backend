package booking

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// todo: на будущее собрать все ошибки сразу
func validateCreate(req CreateBookingRequest) error {
	if req.HomeID == "" {
		return errors.New("home_id is required")
	}

	if _, err := uuid.Parse(req.HomeID); err != nil {
		return errors.New("home_id is invalid")
	}

	if req.GuestName == "" {
		return errors.New("guest_name is required")
	}
	if req.GuestPhone == "" {
		return errors.New("guest_phone is required")
	}

	if req.GuestEmail == "" {
		return errors.New("guest_email is required")
	}

	if req.GuestCount == 0 {
		return errors.New("guest_count must be greater than 0")
	}

	if req.CheckIn == "" {
		return errors.New("check_in is required")
	}

	if req.CheckOut == "" {
		return errors.New("check_out is required")
	}

	checkIn, err := time.Parse("2006-01-02", req.CheckIn)
	if err != nil {
		return errors.New("check_in must be in format YYYY-MM-DD")
	}

	checkOut, err := time.Parse("2006-01-02", req.CheckOut)
	if err != nil {
		return errors.New("check_out must be in format YYYY-MM-DD")
	}

	if !checkOut.After(checkIn) {
		return errors.New("check_out must be after check_in")
	}

	return nil
}
