package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"ovk-test/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GuestRepository struct {
	pool *pgxpool.Pool
}

func NewGuestRepository(pool *pgxpool.Pool) *GuestRepository {
	return &GuestRepository{pool: pool}
}

func (r *GuestRepository) List(ctx context.Context, userID int64, q string) ([]model.Guest, error) {
	q = strings.TrimSpace(q)
	const base = `
SELECT id, full_name, phone, room_number,
       check_in::text, check_out::text, note, created_at, updated_at
FROM guests
WHERE user_id = $1`

	var (
		rows pgx.Rows
		err  error
	)
	if q == "" {
		rows, err = r.pool.Query(ctx, base+` ORDER BY created_at DESC`, userID)
	} else {
		pattern := "%" + q + "%"
		rows, err = r.pool.Query(ctx, base+`
  AND (full_name ILIKE $2 OR phone ILIKE $2 OR room_number ILIKE $2)
ORDER BY created_at DESC`, userID, pattern)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.Guest, 0)
	for rows.Next() {
		g, scanErr := scanGuest(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *GuestRepository) ByID(ctx context.Context, userID, id int64) (model.Guest, error) {
	row := r.pool.QueryRow(ctx, `
SELECT id, full_name, phone, room_number,
       check_in::text, check_out::text, note, created_at, updated_at
FROM guests
WHERE id = $1 AND user_id = $2`, id, userID)
	g, err := scanGuest(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Guest{}, model.ErrGuestNotFound
	}
	return g, err
}

func (r *GuestRepository) Create(ctx context.Context, userID int64, in model.GuestInput) (model.Guest, error) {
	row := r.pool.QueryRow(ctx, `
INSERT INTO guests (user_id, full_name, phone, room_number, check_in, check_out, note)
VALUES ($1, $2, $3, $4, $5::date, $6::date, $7)
RETURNING id, full_name, phone, room_number,
          check_in::text, check_out::text, note, created_at, updated_at`,
		userID, in.FullName, in.Phone, in.RoomNumber, in.CheckIn, in.CheckOut, in.Note,
	)
	return scanGuest(row)
}

func (r *GuestRepository) Update(ctx context.Context, userID, id int64, in model.GuestInput) (model.Guest, error) {
	row := r.pool.QueryRow(ctx, `
UPDATE guests
SET full_name = $3,
    phone = $4,
    room_number = $5,
    check_in = $6::date,
    check_out = $7::date,
    note = $8,
    updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, full_name, phone, room_number,
          check_in::text, check_out::text, note, created_at, updated_at`,
		id, userID, in.FullName, in.Phone, in.RoomNumber, in.CheckIn, in.CheckOut, in.Note,
	)
	g, err := scanGuest(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Guest{}, model.ErrGuestNotFound
	}
	return g, err
}

func (r *GuestRepository) Delete(ctx context.Context, userID, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM guests WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrGuestNotFound
	}
	return nil
}

type scannable interface {
	Scan(dest ...any) error
}

func scanGuest(row scannable) (model.Guest, error) {
	var g model.Guest
	var created, updated time.Time
	err := row.Scan(
		&g.ID, &g.FullName, &g.Phone, &g.RoomNumber,
		&g.CheckIn, &g.CheckOut, &g.Note, &created, &updated,
	)
	if err != nil {
		return model.Guest{}, err
	}
	g.CreatedAt = created
	g.UpdatedAt = updated
	return g, nil
}
