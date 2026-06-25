package booking

import (
	"aulstay/internal/domain"
	"aulstay/internal/logger"
	"aulstay/internal/pagination"
	repo "aulstay/internal/repository"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

type Service struct {
	repository     repository
	homeRepository homeRepository
	notifier       notifier
	email          emailClient
	pool           repo.Pool
	wg             *sync.WaitGroup
}

type homeRepository interface {
	GetOne(ctx context.Context, id string) (*domain.Home, error)
}

type repository interface {
	LockHome(ctx context.Context, db repo.DB, homeID string) error
	HasOverlapDates(ctx context.Context, tx repo.DB, homeID string, from, to time.Time) (bool, error)
	Create(ctx context.Context, db repo.DB, b domain.Booking) (string, error)
	GetAll(ctx context.Context, page, limit int) ([]domain.BookingSummary, error)
	UpdateStatus(ctx context.Context, id, currentStatus, newStatus string) error
	GetStatus(ctx context.Context, id string) (string, error)
	GetByID(ctx context.Context, id string) (*domain.Booking, *domain.Home, error)
}

type notifier interface {
	NewBooking(context.Context, domain.Booking, domain.Home) error
}

type emailClient interface {
	BookingConfirmed(ctx context.Context, booking domain.Booking, home domain.Home) error
}

func New(
	pool repo.Pool,
	repository repository,
	homeRepo homeRepository,
	notifier notifier,
	email emailClient,
) *Service {
	return &Service{
		repository:     repository,
		homeRepository: homeRepo,
		notifier:       notifier,
		email:          email,
		pool:           pool,
		wg:             &sync.WaitGroup{},
	}
}

func (s *Service) Wait() {
	s.wg.Wait()
}

func (s *Service) Create(ctx context.Context, booking domain.Booking) (string, error) {
	home, err := s.homeRepository.GetOne(ctx, booking.HomeID)
	if err != nil {
		return "", fmt.Errorf("failed to get home: %w", err)
	}

	if home == nil {
		return "", domain.ErrHomeNotFound
	}

	const day = 24 * time.Hour
	nights := int(booking.CheckOut.Sub(booking.CheckIn) / day)
	if nights <= 0 {
		return "", domain.ErrInvalidDates
	}
	booking.TotalPrice = float64(nights) * home.PricePerNight

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := s.repository.LockHome(ctx, tx, booking.HomeID); err != nil {
		return "", fmt.Errorf("failed to lock home: %w", err)
	}
	hasOverlap, err := s.repository.HasOverlapDates(ctx, tx, home.ID, booking.CheckIn, booking.CheckOut)
	if err != nil {
		return "", fmt.Errorf("failed to check overlap dates: %w", err)
	}
	if hasOverlap {
		return "", domain.ErrDatesUnavailable
	}
	id, err := s.repository.Create(ctx, tx, booking)
	if err != nil {
		return "", fmt.Errorf("failed to insert booking: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to commit booking: %w", err)
	}

	reqID := ctx.Value(logger.RequestIDKey)

	s.wg.Add(1)
	go func() { // когда появится нагрузка реализуем transactional outbox
		defer s.wg.Done()

		ctx, cancel := context.WithTimeout(context.Background(), time.Second*15)
		defer cancel()
		ctx = context.WithValue(ctx, logger.RequestIDKey, reqID)

		// Telegram разрешает ботам ~20 сообщений в минуту в один чат, в будущем будем решать очередью отправки/outbox.
		err := s.notifier.NewBooking(ctx, booking, *home)
		if err != nil {
			slog.ErrorContext(ctx, "telegram notification failed", "error", err)
		}
	}()

	slog.InfoContext(ctx, "booking created", "bookingID", id)
	return id, nil
}

func (s *Service) GetAll(ctx context.Context, query pagination.Query) ([]domain.BookingSummary, error) {
	return s.repository.GetAll(ctx, query.Page, query.Limit)
}

func (s *Service) Complete(ctx context.Context, id string) error {
	err := s.repository.UpdateStatus(ctx, id, domain.StatusConfirmed, domain.StatusCompleted)
	if err == nil {
		return nil
	}

	// ошибка бд
	if !errors.Is(err, domain.ErrNoRowsUpdated) {
		return fmt.Errorf("failed to complete booking: %w", err)
	}

	status, err := s.repository.GetStatus(ctx, id)

	// бронирование не найдено
	if errors.Is(err, domain.ErrBookingNotFound) {
		return domain.ErrBookingNotFound
	}

	// ошибка бд
	if err != nil {
		return fmt.Errorf("failed to get booking status: %w", err)
	}

	slog.WarnContext(ctx, "invalid status transition",
		"booking_id", id,
		"current_status", status,
		"target_status", domain.StatusCompleted,
	)

	return domain.ErrInvalidBookingStatusTransition
}

func (s *Service) Cancel(ctx context.Context, id string) error {
	err := s.repository.UpdateStatus(ctx, id, domain.StatusPending, domain.StatusCancelled)
	if err == nil {
		return nil
	}

	// ошибка бд
	if !errors.Is(err, domain.ErrNoRowsUpdated) {
		return fmt.Errorf("failed to cancel booking: %w", err)
	}

	status, err := s.repository.GetStatus(ctx, id)

	// бронирование не найдено
	if errors.Is(err, domain.ErrBookingNotFound) {
		return domain.ErrBookingNotFound
	}

	// ошибка бд
	if err != nil {
		return fmt.Errorf("failed to get booking status: %w", err)
	}

	slog.WarnContext(ctx, "invalid status transition",
		"booking_id", id,
		"current_status", status,
		"target_status", domain.StatusCancelled,
	)

	return domain.ErrInvalidBookingStatusTransition
}

func (s *Service) Confirm(ctx context.Context, id string) error {
	err := s.repository.UpdateStatus(ctx, id, domain.StatusPending, domain.StatusConfirmed)

	if err == nil {
		s.sendConfirmationEmail(ctx, id)
		return nil
	}

	// ошибка бд
	if !errors.Is(err, domain.ErrNoRowsUpdated) {
		return fmt.Errorf("failed to confirm booking: %w", err)
	}

	status, err := s.repository.GetStatus(ctx, id)

	// бронирование не найдено
	if errors.Is(err, domain.ErrBookingNotFound) {
		return domain.ErrBookingNotFound
	}

	// ошибка бд
	if err != nil {
		return fmt.Errorf("failed to get booking status: %w", err)
	}

	slog.WarnContext(ctx, "invalid status transition",
		"booking_id", id,
		"current_status", status,
		"target_status", domain.StatusConfirmed,
	)

	return domain.ErrInvalidBookingStatusTransition
}

func (s *Service) sendConfirmationEmail(ctx context.Context, id string) {
	booking, home, err := s.repository.GetByID(ctx, id)
	if err != nil {
		slog.ErrorContext(ctx, "failed to load booking for email", "error", err, "booking_id", id)
		return
	}

	reqID := ctx.Value(logger.RequestIDKey)

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()

		ctx, cancel := context.WithTimeout(context.Background(), time.Second*15)
		defer cancel()
		ctx = context.WithValue(ctx, logger.RequestIDKey, reqID)

		if err := s.email.BookingConfirmed(ctx, *booking, *home); err != nil {
			slog.ErrorContext(ctx, "confirmation email failed", "error", err, "booking_id", id)
		}
	}()
}
