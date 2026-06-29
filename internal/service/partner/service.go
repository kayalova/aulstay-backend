package partner

import (
	"aulstay/internal/domain"
	"aulstay/internal/logger"
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

type repository interface {
	Create(ctx context.Context, p domain.Partner) (string, error)
	GetByID(ctx context.Context, id string) (*domain.Partner, error)
}

type Service struct {
	repository repository
	notifier   notifier
	wg         *sync.WaitGroup
}

type notifier interface {
	NewPartnerRequest(context.Context, domain.Partner) error
}

func New(repository repository, notifier notifier) *Service {
	return &Service{
		repository: repository,
		notifier:   notifier,
		wg:         &sync.WaitGroup{},
	}
}

func (s *Service) Wait() {
	s.wg.Wait()
}

func (s *Service) Create(ctx context.Context, partner domain.Partner) (string, error) {
	id, err := s.repository.Create(ctx, partner)
	if err != nil {
		return "", fmt.Errorf("failed to create partner request: %w", err)
	}

	partner.ID = id

	reqID := ctx.Value(logger.RequestIDKey)

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()

		ctx, cancel := context.WithTimeout(context.Background(), time.Second*15)
		defer cancel()
		ctx = context.WithValue(ctx, logger.RequestIDKey, reqID)

		err := s.notifier.NewPartnerRequest(ctx, partner)
		if err != nil {
			slog.ErrorContext(ctx, "telegram notification failed", "error", err)
		}
	}()

	slog.InfoContext(ctx, "partner requet created", "partnerID", id)
	return id, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (domain.Partner, error) {
	partner, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return domain.Partner{}, fmt.Errorf("failed to get partner: %w", err)
	}

	if partner == nil {
		return domain.Partner{}, domain.ErrPartnerNotFound
	}

	return *partner, err

}
