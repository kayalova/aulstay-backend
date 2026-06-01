package booking

import (
	"aulstay/internal/domain"
	"aulstay/internal/logger"
	"aulstay/internal/pagination"
	repo "aulstay/internal/repository"
	"context"
	"fmt"
	"log/slog"
	"time"
)

type Service struct {
	repository     repository
	homeRepository homeRepository
	notifier       notifier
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

type notifier interface {
	NewBooking(context.Context, domain.Booking, domain.Home) error
}

func New(
	pool repo.Pool,
	repository repository,
	homeRepo homeRepository,
	notifier notifier,
) *Service {
	return &Service{
		repository:     repository,
		homeRepository: homeRepo,
		notifier:       notifier,
		pool:           pool,
	}
}

func (s *Service) Create(ctx context.Context, booking domain.Booking) (string, error) {
	home, err := s.homeRepository.GetOne(ctx, booking.HomeID)
	if err != nil {
		return "", fmt.Errorf("failed to get home: %w", err)
	}

	if home == nil {
		return "", domain.ErrHomeNotFound
	}

	nights := int(booking.CheckOut.Sub(booking.CheckIn).Hours() / 24) // todo: обсудить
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
	go func() { // когда появится нагрузка реализуем transactional outbox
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
