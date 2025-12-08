package subscription

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, s *Subscription) error {
	query := `
        INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
        VALUES ($1, $2, $3, $4, $5, $6)
    `
	_, err := r.db.Exec(ctx, query,
		s.ID, s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate,
	)

	return err
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) (*Subscription, error) {
	query := `
        SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
        FROM subscriptions
        WHERE id = $1
    `
	row := r.db.QueryRow(ctx, query, id)

	var s Subscription
	err := row.Scan(
		&s.ID,
		&s.ServiceName,
		&s.Price,
		&s.UserID,
		&s.StartDate,
		&s.EndDate,
		&s.CreatedAt,
		&s.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &s, nil
}

func (r *Repository) Update(ctx context.Context, s *Subscription) error {
	query := `
        UPDATE subscriptions
        SET service_name = $1,
            price = $2,
            user_id = $3,
            start_date = $4,
            end_date = $5,
            updated_at = now()
        WHERE id = $6
    `
	_, err := r.db.Exec(ctx, query,
		s.ServiceName,
		s.Price,
		s.UserID,
		s.StartDate,
		s.EndDate,
		s.ID,
	)

	return err
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *Repository) List(ctx context.Context, userID, serviceName string) ([]Subscription, error) {
	query := `
        SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
        FROM subscriptions
        WHERE ($1 = '' OR user_id::text = $1)
        AND ($2 = '' OR service_name = $2)
    `

	rows, err := r.db.Query(ctx, query, userID, serviceName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Subscription

	for rows.Next() {
		var s Subscription
		err := rows.Scan(
			&s.ID,
			&s.ServiceName,
			&s.Price,
			&s.UserID,
			&s.StartDate,
			&s.EndDate,
			&s.CreatedAt,
			&s.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, s)
	}

	return items, nil
}

func (r *Repository) Total(
	ctx context.Context,
	userID, serviceName string,
	from, to time.Time,
) (int, error) {

	query := `
        SELECT price, start_date, end_date
        FROM subscriptions
        WHERE ($1 = '' OR user_id = $1::uuid)
        AND ($2 = '' OR service_name = $2)
    `

	rows, err := r.db.Query(ctx, query, userID, serviceName)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	total := 0

	for rows.Next() {
		var price int
		var startDate time.Time
		var endDate *time.Time

		err := rows.Scan(&price, &startDate, &endDate)
		if err != nil {
			return 0, err
		}

		subStart := startDate
		subEnd := endDate

		if subEnd == nil {
			t := to
			subEnd = &t
		}

		start := maxTime(subStart, from)
		end := minTime(*subEnd, to)

		if end.Before(start) {
			continue
		}

		months := CountMonths(start, end)
		total += months * price
	}

	return total, nil
}
