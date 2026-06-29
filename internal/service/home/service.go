package home

import (
	"aulstay/internal/domain"
	"aulstay/internal/pagination"
	"context"
	"fmt"
	"time"
)

type repository interface {
	GetAll(ctx context.Context, page int, limit int) ([]domain.Home, error)
	GetOne(ctx context.Context, id string) (*domain.Home, error)
	Create(ctx context.Context, h domain.Home) (string, error)
}
type bookingRepository interface {
	GetBookedDates(ctx context.Context, homeID string, from, to time.Time) ([]domain.BookedPeriod, error)
}

type Service struct {
	repository        repository
	bookingRepository bookingRepository
}

func New(repository repository, bookingRepo bookingRepository) *Service {
	return &Service{
		repository:        repository,
		bookingRepository: bookingRepo,
	}
}

func (s *Service) GetAll(ctx context.Context, query pagination.Query) ([]domain.Home, error) {
	return s.repository.GetAll(ctx, query.Page, query.Limit)
}

func (s *Service) GetByID(ctx context.Context, id string, withCalendar bool) (domain.Home, []domain.BookedPeriod, error) {
	home, err := s.repository.GetOne(ctx, id)
	if err != nil {
		return domain.Home{}, nil, fmt.Errorf("failed to get home: %w", err)
	}

	if home == nil {
		return domain.Home{}, nil, domain.ErrHomeNotFound
	}

	if !withCalendar {
		return *home, nil, nil
	}

	// по дефолту ищем брони для текущего месяца
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0) // первый день следующего месяца

	periods, err := s.bookingRepository.GetBookedDates(ctx, id, from, to)
	if err != nil {
		return domain.Home{}, nil, fmt.Errorf("failed to get booked dates for home: %w", err)
	}

	return *home, periods, nil
}

func (s *Service) Calendar(ctx context.Context, id string, from, to time.Time) ([]domain.BookedPeriod, error) {
	home, err := s.repository.GetOne(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get calendar for home: %w", err)
	}
	if home == nil {
		return nil, domain.ErrHomeNotFound
	}

	return s.bookingRepository.GetBookedDates(ctx, id, from, to)
}

func (s *Service) Create(ctx context.Context, home domain.Home) (string, error) {
	id, err := s.repository.Create(ctx, home)
	if err != nil {
		return "", fmt.Errorf("failed to create home: %w", err)
	}
	return id, nil
}
