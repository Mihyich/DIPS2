// Package rental implements the Rental Service: it owns the "rentals" database
// and stores car rental records. It does not talk to other services; the
// gateway is responsible for orchestration.
package rental

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/dips2/car-rental/internal/api"
	"github.com/dips2/car-rental/internal/dates"
)

// ErrNotFound means the rental does not exist or belongs to another user.
var ErrNotFound = errors.New("rental not found")

const selectColumns = `rental_uid, username, payment_uid, car_uid, date_from, date_to, status`

// Rental is the internal representation of a rental record.
type Rental struct {
	RentalUID  string
	Username   string
	PaymentUID string
	CarUID     string
	DateFrom   time.Time
	DateTo     time.Time
	Status     string
}

// ToRecord converts the rental into its wire representation.
func (r Rental) ToRecord() api.RentalRecord {
	return api.RentalRecord{
		RentalUID:  r.RentalUID,
		Username:   r.Username,
		PaymentUID: r.PaymentUID,
		CarUID:     r.CarUID,
		DateFrom:   dates.Format(r.DateFrom),
		DateTo:     dates.Format(r.DateTo),
		Status:     r.Status,
	}
}

// Store is the rentals database access layer.
type Store struct {
	db *sql.DB
}

// NewStore creates a rentals store.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// Migrate creates the schema if it does not exist yet.
func (s *Store) Migrate(ctx context.Context) error {
	const schema = `
CREATE TABLE IF NOT EXISTS rental (
    id          SERIAL PRIMARY KEY,
    rental_uid  uuid UNIQUE              NOT NULL,
    username    VARCHAR(80)              NOT NULL,
    payment_uid uuid                     NOT NULL,
    car_uid     uuid                     NOT NULL,
    date_from   TIMESTAMP WITH TIME ZONE NOT NULL,
    date_to     TIMESTAMP WITH TIME ZONE NOT NULL,
    status      VARCHAR(20)              NOT NULL
        CHECK (status IN ('IN_PROGRESS', 'FINISHED', 'CANCELED'))
);`
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx,
		"CREATE INDEX IF NOT EXISTS rental_username_idx ON rental (username)")
	return err
}

// Create stores a new rental.
func (s *Store) Create(ctx context.Context, rental Rental) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO rental (rental_uid, username, payment_uid, car_uid, date_from, date_to, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		rental.RentalUID,
		rental.Username,
		rental.PaymentUID,
		rental.CarUID,
		rental.DateFrom,
		rental.DateTo,
		rental.Status,
	)
	return err
}

// ListByUsername returns all rentals of a user.
func (s *Store) ListByUsername(ctx context.Context, username string) ([]Rental, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT "+selectColumns+" FROM rental WHERE username = $1 ORDER BY id", username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rentals := make([]Rental, 0)
	for rows.Next() {
		rental, err := scanRental(rows)
		if err != nil {
			return nil, err
		}
		rentals = append(rentals, rental)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return rentals, nil
}

// Get returns a rental that belongs to the given user.
func (s *Store) Get(ctx context.Context, uid, username string) (Rental, error) {
	rental, err := scanRental(s.db.QueryRowContext(ctx,
		"SELECT "+selectColumns+" FROM rental WHERE rental_uid = $1 AND username = $2",
		uid, username))
	if errors.Is(err, sql.ErrNoRows) {
		return Rental{}, ErrNotFound
	}
	return rental, err
}

// UpdateStatus changes the status of a rental that belongs to the given user.
func (s *Store) UpdateStatus(ctx context.Context, uid, username, status string) error {
	result, err := s.db.ExecContext(ctx,
		"UPDATE rental SET status = $1 WHERE rental_uid = $2 AND username = $3",
		status, uid, username)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanRental(row scanner) (Rental, error) {
	var rental Rental
	err := row.Scan(
		&rental.RentalUID,
		&rental.Username,
		&rental.PaymentUID,
		&rental.CarUID,
		&rental.DateFrom,
		&rental.DateTo,
		&rental.Status,
	)
	if err != nil {
		return Rental{}, err
	}
	return rental, nil
}
