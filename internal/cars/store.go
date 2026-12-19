// Package cars implements the Cars Service: it owns the "cars" database and
// exposes the car catalogue and the reservation primitives.
package cars

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dips2/car-rental/internal/api"
)

var (
	// ErrNotFound means the car does not exist.
	ErrNotFound = errors.New("car not found")
	// ErrNotAvailable means the car is already reserved.
	ErrNotAvailable = errors.New("car is not available")
)

const selectColumns = `car_uid, brand, model, registration_number, power, type, price, availability`

// Store is the cars database access layer.
type Store struct {
	db *sql.DB
}

// NewStore creates a cars store.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// Migrate creates the schema if it does not exist yet.
func (s *Store) Migrate(ctx context.Context) error {
	const schema = `
CREATE TABLE IF NOT EXISTS cars (
    id                  SERIAL PRIMARY KEY,
    car_uid             uuid UNIQUE NOT NULL,
    brand               VARCHAR(80) NOT NULL,
    model               VARCHAR(80) NOT NULL,
    registration_number VARCHAR(20) NOT NULL,
    power               INT,
    price               INT         NOT NULL,
    type                VARCHAR(20)
        CHECK (type IN ('SEDAN', 'SUV', 'MINIVAN', 'ROADSTER')),
    availability        BOOLEAN     NOT NULL
);`
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		return err
	}
	return nil
}

// Seed inserts the car used by the integration tests. It is idempotent.
func (s *Store) Seed(ctx context.Context) error {
	const seed = `
INSERT INTO cars (car_uid, brand, model, registration_number, power, price, type, availability)
VALUES ('109b42f3-198d-4c89-9276-a7520a7120ab', 'Mercedes Benz', 'GLA 250', 'ЛО777Х799', 249, 3500, 'SEDAN', TRUE)
ON CONFLICT (car_uid) DO NOTHING;`
	_, err := s.db.ExecContext(ctx, seed)
	return err
}

// List returns a page of cars and the total number of matching cars.
func (s *Store) List(ctx context.Context, showAll bool, limit, offset int) ([]api.Car, int, error) {
	where := ""
	if !showAll {
		where = " WHERE availability = TRUE"
	}

	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM cars"+where).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := "SELECT " + selectColumns + " FROM cars" + where + " ORDER BY id LIMIT $1 OFFSET $2"
	rows, err := s.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	cars := make([]api.Car, 0, limit)
	for rows.Next() {
		car, err := scanCar(rows)
		if err != nil {
			return nil, 0, err
		}
		cars = append(cars, car)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return cars, total, nil
}

// Get returns a car by its UID.
func (s *Store) Get(ctx context.Context, uid string) (api.Car, error) {
	car, err := scanCar(s.db.QueryRowContext(ctx,
		"SELECT "+selectColumns+" FROM cars WHERE car_uid = $1", uid))
	if errors.Is(err, sql.ErrNoRows) {
		return api.Car{}, ErrNotFound
	}
	return car, err
}

// Reserve atomically marks a car as unavailable and returns it. The returned
// car contains the price the gateway needs to calculate the rental price.
func (s *Store) Reserve(ctx context.Context, uid string) (api.Car, error) {
	car, err := scanCar(s.db.QueryRowContext(ctx,
		"UPDATE cars SET availability = FALSE WHERE car_uid = $1 AND availability = TRUE RETURNING "+selectColumns,
		uid))
	if errors.Is(err, sql.ErrNoRows) {
		if _, getErr := s.Get(ctx, uid); errors.Is(getErr, ErrNotFound) {
			return api.Car{}, ErrNotFound
		}
		return api.Car{}, ErrNotAvailable
	}
	return car, err
}

// Release removes the reservation from a car.
func (s *Store) Release(ctx context.Context, uid string) error {
	result, err := s.db.ExecContext(ctx, "UPDATE cars SET availability = TRUE WHERE car_uid = $1", uid)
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

func scanCar(row scanner) (api.Car, error) {
	var (
		car    api.Car
		power  sql.NullInt64
		carTyp sql.NullString
	)
	err := row.Scan(
		&car.CarUID,
		&car.Brand,
		&car.Model,
		&car.RegistrationNumber,
		&power,
		&carTyp,
		&car.Price,
		&car.Available,
	)
	if err != nil {
		return api.Car{}, err
	}
	if power.Valid {
		value := int(power.Int64)
		car.Power = &value
	}
	if carTyp.Valid {
		value := carTyp.String
		car.Type = &value
	}
	return car, nil
}
