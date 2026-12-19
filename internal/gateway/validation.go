package gateway

import (
	"strings"
	"time"

	"github.com/dips2/car-rental/internal/api"
	"github.com/dips2/car-rental/internal/dates"
	"github.com/dips2/car-rental/internal/httpx"
	"github.com/dips2/car-rental/internal/uuid"
)

func validateCreateRental(request api.CreateRentalRequest) (from, to time.Time, errs []httpx.FieldError) {
	carUID := strings.TrimSpace(request.CarUID)
	switch {
	case carUID == "":
		errs = append(errs, httpx.FieldError{Field: "carUid", Error: "must not be empty"})
	case !uuid.Valid(carUID):
		errs = append(errs, httpx.FieldError{Field: "carUid", Error: "must be a valid UUID"})
	}

	var fromErr error
	from, fromErr = dates.Parse(strings.TrimSpace(request.DateFrom))
	if fromErr != nil {
		errs = append(errs, httpx.FieldError{Field: "dateFrom", Error: "must be a valid date (YYYY-MM-DD)"})
	}

	var toErr error
	to, toErr = dates.Parse(strings.TrimSpace(request.DateTo))
	if toErr != nil {
		errs = append(errs, httpx.FieldError{Field: "dateTo", Error: "must be a valid date (YYYY-MM-DD)"})
	}

	if fromErr == nil && toErr == nil && !to.After(from) {
		errs = append(errs, httpx.FieldError{Field: "dateTo", Error: "must be after dateFrom"})
	}
	return from, to, errs
}
