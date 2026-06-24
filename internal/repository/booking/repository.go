package booking

import (
	"aulstay/internal/domain"
	repo "aulstay/internal/repository"
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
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
		return nil, err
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
			b.comment,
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
			&b.Comment,
			&b.HomeTitle,
		)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

func (r *repository) UpdateStatus(ctx context.Context, id, currentStatus, newStatus string) error {
	result, err := r.db.Exec(ctx,
		`UPDATE bookings SET status = $1, updated_at = now() WHERE id = $2 AND status = $3`,
		newStatus, id, currentStatus)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return domain.ErrNoRowsUpdated
	}

	return nil
}

func (r *repository) GetStatus(ctx context.Context, id string) (string, error) {
	var status string
	err := r.db.QueryRow(ctx, `select status from bookings where id=$1`, id).Scan(&status)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrBookingNotFound
	}

	return status, err
}

func (r *repository) GetByID(ctx context.Context, id string) (*domain.Booking, *domain.Home, error) {
	var b domain.Booking
	var h domain.Home

	err := r.db.QueryRow(ctx, `
		SELECT b.id, b.home_id, b.guest_name, b.guest_phone, b.guest_email,
		       b.guest_count, b.check_in, b.check_out, b.total_price, b.status,
		       h.title, h.district, h.village
		FROM bookings b
		JOIN homes h ON h.id = b.home_id
		WHERE b.id = $1
	`, id).Scan(
		&b.ID, &b.HomeID, &b.GuestName, &b.GuestPhone, &b.GuestEmail,
		&b.GuestCount, &b.CheckIn, &b.CheckOut, &b.TotalPrice, &b.Status,
		&h.Title, &h.District, &h.Village,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, domain.ErrBookingNotFound
	}
	if err != nil {
		return nil, nil, err
	}

	return &b, &h, nil
}
