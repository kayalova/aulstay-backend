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
