// Package payment implements the Payment Service: it owns the "payments"
// database and stores payment records.
package payment

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dips2/car-rental/internal/api"
)

// ErrNotFound means the payment does not exist.
var ErrNotFound = errors.New("payment not found")

const selectColumns = `payment_uid, status, price`

// Store is the payments database access layer.
type Store struct {
	db *sql.DB
}

// NewStore creates a payments store.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// Migrate creates the schema if it does not exist yet.
func (s *Store) Migrate(ctx context.Context) error {
	const schema = `
CREATE TABLE IF NOT EXISTS payment (
    id          SERIAL PRIMARY KEY,
    payment_uid uuid        NOT NULL,
    status      VARCHAR(20) NOT NULL
        CHECK (status IN ('PAID', 'CANCELED')),
    price       INT         NOT NULL
);`
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx,
		"CREATE UNIQUE INDEX IF NOT EXISTS payment_uid_idx ON payment (payment_uid)")
	return err
}

// Create stores a new payment.
func (s *Store) Create(ctx context.Context, p api.Payment) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO payment (payment_uid, status, price) VALUES ($1, $2, $3)",
		p.PaymentUID, p.Status, p.Price)
	return err
}

// Get returns a payment by its UID.
func (s *Store) Get(ctx context.Context, uid string) (api.Payment, error) {
	var p api.Payment
	err := s.db.QueryRowContext(ctx,
		"SELECT "+selectColumns+" FROM payment WHERE payment_uid = $1", uid).
		Scan(&p.PaymentUID, &p.Status, &p.Price)
	if errors.Is(err, sql.ErrNoRows) {
		return api.Payment{}, ErrNotFound
	}
	return p, err
}

// Cancel marks a payment as canceled.
func (s *Store) Cancel(ctx context.Context, uid string) error {
	result, err := s.db.ExecContext(ctx,
		"UPDATE payment SET status = $1 WHERE payment_uid = $2",
		api.PaymentStatusCanceled, uid)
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
