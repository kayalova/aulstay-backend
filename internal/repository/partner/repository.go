package partner

import (
	"aulstay/internal/domain"
	repo "aulstay/internal/repository"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type repository struct {
	db repo.DB
}

func New(pool repo.DB) *repository {
	return &repository{db: pool}
}

func (r *repository) Create(ctx context.Context, p domain.Partner) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `
		INSERT INTO partners (name, phone, email)
		VALUES ($1, $2, $3)
		RETURNING id
	`, p.Name, p.Phone, p.Email).Scan(&id)

	return id, err
}

func (r *repository) GetByID(ctx context.Context, id string) (*domain.Partner, error) {
	var p domain.Partner
	err := r.db.QueryRow(ctx, `
		SELECT id, name, phone, email, status, created_at
		FROM partners
		WHERE id = $1
	`, id).Scan(&p.ID, &p.Name, &p.Phone, &p.Email, &p.Status, &p.CreatedAt)

	// партнер не найден — не ошибка
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &p, nil
}
