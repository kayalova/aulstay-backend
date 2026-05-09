package booking

import (
	"aulstay/internal/domain"
	repo "aulstay/internal/repository"
	"context"
	"time"
)

type repository struct {
	db repo.DB
}

func New(pool repo.DB) *repository {
	return &repository{db: pool}
}

func (r *repository) GetBookedDates(ctx context.Context, homeID string, from, to time.Time) ([]domain.BookedPeriod, error) {
	rows, err := r.db.Query(ctx, `
        SELECT check_in, check_out
        FROM bookings
        WHERE home_id = $1
          AND status IN ('pending', 'confirmed')
          AND check_in < $3
          AND check_out > $2
    `, homeID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var periods []domain.BookedPeriod
	for rows.Next() {
		var p domain.BookedPeriod
		if err := rows.Scan(&p.CheckIn, &p.CheckOut); err != nil {
			return nil, err
		}
		periods = append(periods, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err // todo: везде добавить алерты и логи
	}

	return periods, nil
}

func (r *repository) LockHome(ctx context.Context, db repo.DB, homeID string) error {
	_, err := db.Exec(ctx, `select pg_advisory_xact_lock(hashtext($1))`, homeID)
	return err
}

func (r *repository) Create(ctx context.Context, db repo.DB, b domain.Booking) (string, error) {
	var id string
	err := db.QueryRow(ctx, `
        INSERT INTO bookings (home_id, guest_name, guest_phone, guest_email,
                              guest_count, check_in, check_out, total_price, comment)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING id
    `, b.HomeID, b.GuestName, b.GuestPhone, b.GuestEmail,
		b.GuestCount, b.CheckIn, b.CheckOut, b.TotalPrice, b.Comment,
	).Scan(&id)

	return id, err
}

func (r *repository) HasOverlapDates(ctx context.Context, db repo.DB, homeID string, from, to time.Time) (bool, error) {
	var exists bool

	err := db.QueryRow(ctx, `
		select exists(
			select 1 from bookings
			where home_id=$1
				and status in ('pending', 'confirmed')
				and check_in < $3
				and check_out > $2
		)
		`,
		homeID, from, to).Scan(&exists) // todo: вопрос с граничными датами открытый

	if err != nil {
		return true, err // fail-safe при ошибке выбираем безопасный вариант
	}

	return exists, nil
}

func (r *repository) GetAll(ctx context.Context, page int, limit int) ([]domain.BookingSummary, error) {
	offset := (page - 1) * limit

	rows, err := r.db.Query(ctx, `
		SELECT b.id, b.guest_name, b.guest_phone, b.guest_count,
			b.check_in, b.check_out, b.total_price, b.status, b.created_at,
			h.title as home_title
		FROM bookings b
		join homes h on h.id = b.home_id
		ORDER BY b.created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []domain.BookingSummary
	for rows.Next() {
		var b domain.BookingSummary
		err := rows.Scan(
			&b.ID, &b.GuestName, &b.GuestPhone, &b.GuestCount,
			&b.CheckIn, &b.CheckOut, &b.TotalPrice, &b.Status, &b.CreatedAt,
			&b.HomeTitle,
		)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}

	if err := rows.Err(); err != nil {
		return nil, err // todo: везде добавить алерты и логи
	}

	return bookings, nil
}
