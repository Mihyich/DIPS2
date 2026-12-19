package gateway

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/dips2/car-rental/internal/api"
	"github.com/dips2/car-rental/internal/dates"
	"github.com/dips2/car-rental/internal/httpx"
)

type Handler struct {
	cars     *CarsClient
	payments *PaymentsClient
	rentals  *RentalsClient
}

func NewHandler(cars *CarsClient, payments *PaymentsClient, rentals *RentalsClient) http.Handler {
	h := &Handler{cars: cars, payments: payments, rentals: rentals}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /manage/health", httpx.Health)
	mux.HandleFunc("GET /api/v1/cars", h.listCars)
	mux.HandleFunc("GET /api/v1/rental", h.listRentals)
	mux.HandleFunc("POST /api/v1/rental", h.createRental)
	mux.HandleFunc("GET /api/v1/rental/{rentalUid}", h.getRental)
	mux.HandleFunc("DELETE /api/v1/rental/{rentalUid}", h.cancelRental)
	mux.HandleFunc("POST /api/v1/rental/{rentalUid}/finish", h.finishRental)

	return httpx.Logging(mux)
}

func New(carsURL, paymentsURL, rentalsURL string) http.Handler {
	return NewHandler(NewCarsClient(carsURL), NewPaymentsClient(paymentsURL), NewRentalsClient(rentalsURL))
}

func (h *Handler) listCars(w http.ResponseWriter, r *http.Request) {
	result, err := h.cars.List(r.Context(), r.URL.Query())
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) listRentals(w http.ResponseWriter, r *http.Request) {
	username, ok := requireUsername(w, r)
	if !ok {
		return
	}

	records, err := h.rentals.List(r.Context(), username)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}

	response := make([]api.RentalResponse, 0, len(records))
	for _, record := range records {
		enriched, err := h.enrich(r.Context(), record)
		if err != nil {
			writeUpstreamError(w, err)
			return
		}
		response = append(response, enriched)
	}
	httpx.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) getRental(w http.ResponseWriter, r *http.Request) {
	username, ok := requireUsername(w, r)
	if !ok {
		return
	}

	record, err := h.rentals.Get(r.Context(), r.PathValue("rentalUid"), username)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}

	enriched, err := h.enrich(r.Context(), record)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, enriched)
}

func (h *Handler) createRental(w http.ResponseWriter, r *http.Request) {
	username, ok := requireUsername(w, r)
	if !ok {
		return
	}

	var request api.CreateRentalRequest
	if err := httpx.DecodeJSON(r, &request); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	from, to, validationErrors := validateCreateRental(request)
	if len(validationErrors) > 0 {
		httpx.WriteValidationError(w, http.StatusBadRequest, "validation failed", validationErrors)
		return
	}

	car, err := h.cars.Reserve(r.Context(), strings.TrimSpace(request.CarUID))
	if err != nil {
		writeUpstreamError(w, err)
		return
	}

	price := dates.DaysBetween(from, to) * car.Price
	payment, err := h.payments.Create(r.Context(), price)
	if err != nil {
		_ = h.cars.Release(r.Context(), car.CarUID)
		writeUpstreamError(w, err)
		return
	}

	record, err := h.rentals.Create(r.Context(), api.CreateRentalPayload{
		Username:   username,
		PaymentUID: payment.PaymentUID,
		CarUID:     car.CarUID,
		DateFrom:   dates.Format(from),
		DateTo:     dates.Format(to),
	})
	if err != nil {
		_ = h.payments.Cancel(r.Context(), payment.PaymentUID)
		_ = h.cars.Release(r.Context(), car.CarUID)
		writeUpstreamError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, api.CreateRentalResponse{
		RentalUID: record.RentalUID,
		Status:    record.Status,
		CarUID:    record.CarUID,
		DateFrom:  record.DateFrom,
		DateTo:    record.DateTo,
		Payment: api.PaymentInfo{
			PaymentUID: payment.PaymentUID,
			Status:     payment.Status,
			Price:      payment.Price,
		},
	})
}

func (h *Handler) cancelRental(w http.ResponseWriter, r *http.Request) {
	username, ok := requireUsername(w, r)
	if !ok {
		return
	}

	record, err := h.rentals.Get(r.Context(), r.PathValue("rentalUid"), username)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}

	if record.Status == api.RentalStatusFinished {
		httpx.WriteError(w, http.StatusConflict, "finished rental cannot be canceled")
		return
	}
	if record.Status == api.RentalStatusCanceled {
		httpx.WriteNoContent(w)
		return
	}

	if err := h.payments.Cancel(r.Context(), record.PaymentUID); err != nil {
		writeUpstreamError(w, err)
		return
	}
	if err := h.cars.Release(r.Context(), record.CarUID); err != nil {
		writeUpstreamError(w, err)
		return
	}
	if err := h.rentals.Cancel(r.Context(), record.RentalUID, username); err != nil {
		writeUpstreamError(w, err)
		return
	}
	httpx.WriteNoContent(w)
}

func (h *Handler) finishRental(w http.ResponseWriter, r *http.Request) {
	username, ok := requireUsername(w, r)
	if !ok {
		return
	}

	record, err := h.rentals.Get(r.Context(), r.PathValue("rentalUid"), username)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}

	switch record.Status {
	case api.RentalStatusCanceled:
		httpx.WriteError(w, http.StatusConflict, "canceled rental cannot be finished")
		return
	case api.RentalStatusFinished:
		httpx.WriteNoContent(w)
		return
	}

	if err := h.cars.Release(r.Context(), record.CarUID); err != nil {
		writeUpstreamError(w, err)
		return
	}
	if err := h.rentals.Finish(r.Context(), record.RentalUID, username); err != nil {
		writeUpstreamError(w, err)
		return
	}
	httpx.WriteNoContent(w)
}

func (h *Handler) enrich(ctx context.Context, record api.RentalRecord) (api.RentalResponse, error) {
	car, err := h.cars.Get(ctx, record.CarUID)
	if err != nil {
		return api.RentalResponse{}, err
	}
	payment, err := h.payments.Get(ctx, record.PaymentUID)
	if err != nil {
		return api.RentalResponse{}, err
	}

	return api.RentalResponse{
		RentalUID: record.RentalUID,
		Status:    record.Status,
		DateFrom:  record.DateFrom,
		DateTo:    record.DateTo,
		Car: api.CarInfo{
			CarUID:             car.CarUID,
			Brand:              car.Brand,
			Model:              car.Model,
			RegistrationNumber: car.RegistrationNumber,
		},
		Payment: api.PaymentInfo{
			PaymentUID: payment.PaymentUID,
			Status:     payment.Status,
			Price:      payment.Price,
		},
	}, nil
}

func requireUsername(w http.ResponseWriter, r *http.Request) (string, bool) {
	username := strings.TrimSpace(r.Header.Get("X-User-Name"))
	if username == "" {
		httpx.WriteValidationError(w, http.StatusBadRequest, "validation failed", []httpx.FieldError{
			{Field: "X-User-Name", Error: "header is required"},
		})
		return "", false
	}
	return username, true
}

func writeUpstreamError(w http.ResponseWriter, err error) {
	var statusErr *httpx.StatusError
	if errors.As(err, &statusErr) {
		switch statusErr.StatusCode {
		case http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity:
			httpx.WriteError(w, statusErr.StatusCode, statusErr.Message)
			return
		}
	}
	httpx.WriteError(w, http.StatusBadGateway, "service is unavailable")
}
