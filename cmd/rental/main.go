package main

import (
	"context"
	"log"
	"time"

	"github.com/dips2/car-rental/internal/app"
	"github.com/dips2/car-rental/internal/config"
	"github.com/dips2/car-rental/internal/db"
	"github.com/dips2/car-rental/internal/rental"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	connection, err := db.Connect(ctx, config.PostgresDSN(config.Database("rentals")))
	if err != nil {
		log.Fatalf("rental: connect to database: %v", err)
	}
	defer connection.Close()

	store := rental.NewStore(connection)
	if err := store.Migrate(ctx); err != nil {
		log.Fatalf("rental: migrate database: %v", err)
	}

	app.Run("rental-service", config.Port("8060"), rental.NewHandler(store))
}
