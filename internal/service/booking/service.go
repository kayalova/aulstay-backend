package booking

import (
	"aulstay/internal/domain"
	"aulstay/internal/pagination"
	repo "aulstay/internal/repository"
	"context"
	"errors"
	"fmt"
	"time"
)

type Service struct {
	repository     repository
	homeRepository homeRepository
	pool           repo.Pool
}

type homeRepository interface {
	GetOne(ctx context.Context, id string) (*domain.Home, error)
}

type repository interface {
	LockHome(ctx context.Context, db repo.DB, homeID string) error
	HasOverlapDates(ctx context.Context, tx repo.DB, homeID string, from, to time.Time) (bool, error)
	Create(ctx context.Context, db repo.DB, b domain.Booking) (string, error)
	GetAll(ctx context.Context, page, limit int) ([]domain.BookingSummary, error)
}

func New(
	pool repo.Pool,
	repository repository,
	homeRepo homeRepository,
) *Service {
	return &Service{
		repository:     repository,
		homeRepository: homeRepo,
		pool:           pool,
	}
}

func (s *Service) Create(ctx context.Context, booking domain.Booking) (string, error) {
	home, err := s.homeRepository.GetOne(ctx, booking.HomeID)
	if err != nil {
		return "", fmt.Errorf("database error: %w", err)
	}

	if home == nil {
		return "", domain.ErrHomeNotFound
	}

	nights := int(booking.CheckOut.Sub(booking.CheckIn).Hours() / 24) // todo: обсудить
	booking.TotalPrice = float64(nights) * home.PricePerNight

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		// todo: alert
		return "", err
	}
	defer tx.Rollback(ctx)

	if err := s.repository.LockHome(ctx, tx, booking.HomeID); err != nil {
		// todo: alert
		return "", errors.New("lock home error: " + err.Error())
	}
	hasOverlap, err := s.repository.HasOverlapDates(ctx, tx, home.ID, booking.CheckIn, booking.CheckOut)
	if err != nil {
		// todo // todo: добавить лог и алерт
		return "", err
	}
	if hasOverlap {
		return "", domain.ErrDatesUnavailable
	}
	id, err := s.repository.Create(ctx, tx, booking)
	if err != nil {
		// todo: добавить лог и алерт
		return "", err
	}

	_ = tx.Commit(ctx) // todo
	return id, err
}

func (s *Service) GetAll(ctx context.Context, query pagination.Query) ([]domain.BookingSummary, error) {
	return s.repository.GetAll(ctx, query.Page, query.Limit)
}
