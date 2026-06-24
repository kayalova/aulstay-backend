package home

import (
	"errors"
	"net/url"
	"time"
)

var (
	ErrPastDate   = errors.New("Дата начала не может быть в прошлом")
	ErrWrongDates = errors.New("Дата окончания должна быть позже даты начала")
	ErrDateRange  = errors.New("Диапазон дат не может превышать 3 месяца")
)

func validateCalendarQuery(query url.Values) (time.Time, time.Time, error) {
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0) // первый день следующего месяца

	if fromStr := query.Get("from"); fromStr != "" {
		t, err := time.Parse("2006-01-02", fromStr)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		from = t
	}

	if toStr := query.Get("to"); toStr != "" {
		t, err := time.Parse("2006-01-02", toStr)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		to = t
	}

	currentMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	if from.Before(currentMonth) {
		return time.Time{}, time.Time{}, ErrPastDate
	}

	if !to.After(from) {
		return time.Time{}, time.Time{}, ErrWrongDates
	}

	maxTo := from.AddDate(0, 3, 0)
	if to.After(maxTo) {
		return time.Time{}, time.Time{}, ErrDateRange
	}

	return from, to, nil
}

func validateCreateHome(req CreateHomeRequest) error {
	if req.HostName == "" {
		return errors.New("Укажите имя хозяина")
	}
	if req.HostPhone == "" {
		return errors.New("Укажите телефон хозяина")
	}
	if req.Title == "" {
		return errors.New("Укажите название домика")
	}
	if req.District == "" {
		return errors.New("Укажите район")
	}
	if req.Village == "" {
		return errors.New("Укажите село")
	}
	if req.PricePerNight <= 0 {
		return errors.New("Цена за ночь должна быть больше 0")
	}
	if req.MaxGuests <= 0 {
		return errors.New("Количество гостей должно быть больше 0")
	}

	if len(req.Photos) == 0 {
		return errors.New("Добавьте хотя бы одно фото")
	}
	return nil
}
