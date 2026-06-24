package home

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

func (r *repository) GetAll(ctx context.Context, page int, limit int) ([]domain.Home, error) {
	offset := (page - 1) * limit

	rows, err := r.db.Query(ctx, `
		SELECT id, host_name, host_phone, title, description, district, village,
		       price_per_night, max_guests, amenities, photos, is_active, created_at, updated_at
		FROM homes
		WHERE is_active = true
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset) // todo order by
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var homes []domain.Home
	for rows.Next() {
		var h domain.Home
		err := rows.Scan(
			&h.ID, &h.HostName, &h.HostPhone, &h.Title, &h.Description,
			&h.District, &h.Village, &h.PricePerNight, &h.MaxGuests,
			&h.Amenities, &h.Photos, &h.IsActive, &h.CreatedAt, &h.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		homes = append(homes, h)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return homes, nil
}

func (r *repository) GetOne(ctx context.Context, id string) (*domain.Home, error) {
	var h domain.Home
	err := r.db.QueryRow(ctx, `
		SELECT id, host_name, host_phone, title, description, district, village,
		       price_per_night, max_guests, amenities, photos, is_active, created_at, updated_at
		FROM homes
		WHERE id = $1
	`, id).Scan(
		&h.ID, &h.HostName, &h.HostPhone, &h.Title, &h.Description,
		&h.District, &h.Village, &h.PricePerNight, &h.MaxGuests,
		&h.Amenities, &h.Photos, &h.IsActive, &h.CreatedAt, &h.UpdatedAt,
	)

	// домик не найден — не ошибка
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &h, nil
}

func (r *repository) Create(ctx context.Context, h domain.Home) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `
		INSERT INTO homes (host_name, host_phone, title, description, district,
		                   village, price_per_night, max_guests, amenities, photos)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`, h.HostName, h.HostPhone, h.Title, h.Description, h.District,
		h.Village, h.PricePerNight, h.MaxGuests, h.Amenities, h.Photos,
	).Scan(&id)

	return id, err
}
