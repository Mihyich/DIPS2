package rental

import (
	"errors"
	"net/http"
	"strings"

	"github.com/dips2/car-rental/internal/api"
	"github.com/dips2/car-rental/internal/dates"
	"github.com/dips2/car-rental/internal/httpx"
	"github.com/dips2/car-rental/internal/uuid"
)

// Handler serves the HTTP API of the rental service.
type Handler struct {
	store *Store
}

// NewHandler builds the rental service router.
func NewHandler(store *Store) http.Handler {
	h := &Handler{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /manage/health", httpx.Health)
	mux.HandleFunc("GET /api/v1/rental", h.list)
	mux.HandleFunc("POST /api/v1/rental", h.create)
	mux.HandleFunc("GET /api/v1/rental/{rentalUid}", h.get)
	mux.HandleFunc("POST /api/v1/rental/{rentalUid}/finish", h.finish)
	mux.HandleFunc("DELETE /api/v1/rental/{rentalUid}", h.cancel)

	return httpx.Logging(mux)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.URL.Query().Get("username"))
	if username == "" {
		httpx.WriteError(w, http.StatusBadRequest, "username is required")
		return
	}

	rentals, err := h.store.ListByUsername(r.Context(), username)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load rentals")
		return
	}

	records := make([]api.RentalRecord, 0, len(rentals))
	for _, rental := range rentals {
		records = append(records, rental.ToRecord())
	}
	httpx.WriteJSON(w, http.StatusOK, records)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.URL.Query().Get("username"))
	if username == "" {
		httpx.WriteError(w, http.StatusBadRequest, "username is required")
		return
	}

	rental, err := h.store.Get(r.Context(), r.PathValue("rentalUid"), username)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "rental not found")
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load rental")
	default:
		httpx.WriteJSON(w, http.StatusOK, rental.ToRecord())
	}
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var request api.CreateRentalPayload
	if err := httpx.DecodeJSON(r, &request); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	validationErrors := make([]httpx.FieldError, 0)
	request.Username = strings.TrimSpace(request.Username)
	if request.Username == "" {
		validationErrors = append(validationErrors, httpx.FieldError{Field: "username", Error: "must not be empty"})
	}
	if !uuid.Valid(request.PaymentUID) {
		validationErrors = append(validationErrors, httpx.FieldError{Field: "paymentUid", Error: "must be a valid UUID"})
	}
	if !uuid.Valid(request.CarUID) {
		validationErrors = append(validationErrors, httpx.FieldError{Field: "carUid", Error: "must be a valid UUID"})
	}

	dateFrom, fromErr := dates.Parse(request.DateFrom)
	if fromErr != nil {
		validationErrors = append(validationErrors, httpx.FieldError{Field: "dateFrom", Error: "must be a valid date (YYYY-MM-DD)"})
	}
	dateTo, toErr := dates.Parse(request.DateTo)
	if toErr != nil {
		validationErrors = append(validationErrors, httpx.FieldError{Field: "dateTo", Error: "must be a valid date (YYYY-MM-DD)"})
	}
	if fromErr == nil && toErr == nil && !dateTo.After(dateFrom) {
		validationErrors = append(validationErrors, httpx.FieldError{Field: "dateTo", Error: "must be after dateFrom"})
	}

	if len(validationErrors) > 0 {
		httpx.WriteValidationError(w, http.StatusBadRequest, "validation failed", validationErrors)
		return
	}

	rentalUID := request.RentalUID
	if rentalUID == "" {
		rentalUID = uuid.New()
	} else if !uuid.Valid(rentalUID) {
		httpx.WriteValidationError(w, http.StatusBadRequest, "validation failed", []httpx.FieldError{
			{Field: "rentalUid", Error: "must be a valid UUID"},
		})
		return
	}

	rental := Rental{
		RentalUID:  rentalUID,
		Username:   request.Username,
		PaymentUID: request.PaymentUID,
		CarUID:     request.CarUID,
		DateFrom:   dateFrom,
		DateTo:     dateTo,
		Status:     api.RentalStatusInProgress,
	}
	if err := h.store.Create(r.Context(), rental); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to create rental")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, rental.ToRecord())
}

func (h *Handler) finish(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.URL.Query().Get("username"))
	if username == "" {
		httpx.WriteError(w, http.StatusBadRequest, "username is required")
		return
	}

	rental, err := h.store.Get(r.Context(), r.PathValue("rentalUid"), username)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "rental not found")
		return
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load rental")
		return
	}

	switch rental.Status {
	case api.RentalStatusCanceled:
		httpx.WriteError(w, http.StatusConflict, "canceled rental cannot be finished")
	case api.RentalStatusFinished:
		httpx.WriteNoContent(w)
	default:
		if err := h.store.UpdateStatus(r.Context(), rental.RentalUID, username, api.RentalStatusFinished); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "failed to finish rental")
			return
		}
		httpx.WriteNoContent(w)
	}
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.URL.Query().Get("username"))
	if username == "" {
		httpx.WriteError(w, http.StatusBadRequest, "username is required")
		return
	}

	rental, err := h.store.Get(r.Context(), r.PathValue("rentalUid"), username)
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "rental not found")
		return
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load rental")
		return
	}

	switch rental.Status {
	case api.RentalStatusFinished:
		httpx.WriteError(w, http.StatusConflict, "finished rental cannot be canceled")
	case api.RentalStatusCanceled:
		httpx.WriteNoContent(w)
	default:
		if err := h.store.UpdateStatus(r.Context(), rental.RentalUID, username, api.RentalStatusCanceled); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "failed to cancel rental")
			return
		}
		httpx.WriteNoContent(w)
	}
}
