package home

import (
	"aulstay/internal/domain"
	handler "aulstay/internal/handler/home"
	"context"
)

type repository interface {
	GetAll(ctx context.Context, page int, limit int) ([]domain.Home, error)
	GetOne(ctx context.Context, id string) (domain.Home, error)
}

type Service struct {
	repository repository
}

func New(repository repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) GetAll(ctx context.Context, query handler.HomeQuery) ([]domain.Home, error) {
	return s.repository.GetAll(ctx, query.Page, query.Limit)
}

// add calendar
func (s *Service) GetById(ctx context.Context, id string) (domain.Home, error) {
	return s.repository.GetOne(ctx, id)
}
