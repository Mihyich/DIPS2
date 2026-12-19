package main

import (
	"context"
	"log"
	"time"

	"github.com/dips2/car-rental/internal/app"
	"github.com/dips2/car-rental/internal/cars"
	"github.com/dips2/car-rental/internal/config"
	"github.com/dips2/car-rental/internal/db"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	connection, err := db.Connect(ctx, config.PostgresDSN(config.Database("cars")))
	if err != nil {
		log.Fatalf("cars: connect to database: %v", err)
	}
	defer connection.Close()

	store := cars.NewStore(connection)
	if err := store.Migrate(ctx); err != nil {
		log.Fatalf("cars: migrate database: %v", err)
	}
	if err := store.Seed(ctx); err != nil {
		log.Fatalf("cars: seed database: %v", err)
	}

	app.Run("cars-service", config.Port("8070"), cars.NewHandler(store))
}
