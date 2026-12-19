package main

import (
	"github.com/dips2/car-rental/internal/app"
	"github.com/dips2/car-rental/internal/config"
	"github.com/dips2/car-rental/internal/gateway"
)

func main() {
	handler := gateway.New(
		config.Get("CARS_SERVICE_URL", "http://localhost:8070"),
		config.Get("PAYMENT_SERVICE_URL", "http://localhost:8050"),
		config.Get("RENTAL_SERVICE_URL", "http://localhost:8060"),
	)

	app.Run("gateway", config.Port("8080"), handler)
}
