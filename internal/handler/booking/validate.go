package booking

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// todo: на будущее собрать все ошибки сразу
func validateCreate(req CreateBookingRequest) error {
	if req.HomeID == "" {
		return errors.New("Укажите id домика")
	}

	if _, err := uuid.Parse(req.HomeID); err != nil {
		return errors.New("Неверный формат id домика")
	}

	if req.GuestName == "" {
		return errors.New("Укажите ваше имя")
	}
	if req.GuestPhone == "" {
		return errors.New("Укажите ваш номер телефона")
	}

	if req.GuestEmail == "" {
		return errors.New("Укажите ваш email")
	}

	if req.GuestCount == 0 {
		return errors.New("Укажите количество гостей")
	}

	if req.CheckIn == "" {
		return errors.New("Укажите дату заезда")
	}

	if req.CheckOut == "" {
		return errors.New("Укажите дату выезда")
	}

	checkIn, err := time.Parse("2006-01-02", req.CheckIn)
	if err != nil {
		return errors.New("Неверный формат даты заезда, используйте ГГГГ-ММ-ДД")
	}

	checkOut, err := time.Parse("2006-01-02", req.CheckOut)
	if err != nil {
		return errors.New("Неверный формат даты выезда, используйте ГГГГ-ММ-ДД")
	}

	if !checkOut.After(checkIn) {
		return errors.New("Дата выезда должна быть позже даты заезда")
	}

	today := time.Now().Truncate(24 * time.Hour)
	if checkIn.Before(today) {
		return errors.New("Дата заезда не может быть в прошлом")
	}

	maxCheckOut := checkIn.AddDate(0, 2, 0)
	if checkOut.After(maxCheckOut) {
		return errors.New("Максимальный срок бронирования — 2 месяца")
	}

	return nil
}
