package main

import (
	"context"
	"log"
	"time"

	"github.com/dips2/car-rental/internal/app"
	"github.com/dips2/car-rental/internal/config"
	"github.com/dips2/car-rental/internal/db"
	"github.com/dips2/car-rental/internal/payment"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	connection, err := db.Connect(ctx, config.PostgresDSN(config.Database("payments")))
	if err != nil {
		log.Fatalf("payment: connect to database: %v", err)
	}
	defer connection.Close()

	store := payment.NewStore(connection)
	if err := store.Migrate(ctx); err != nil {
		log.Fatalf("payment: migrate database: %v", err)
	}

	app.Run("payment-service", config.Port("8050"), payment.NewHandler(store))
}
