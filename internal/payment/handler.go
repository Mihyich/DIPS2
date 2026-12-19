package payment

import (
	"errors"
	"net/http"

	"github.com/dips2/car-rental/internal/api"
	"github.com/dips2/car-rental/internal/httpx"
	"github.com/dips2/car-rental/internal/uuid"
)

// Handler serves the HTTP API of the payment service.
type Handler struct {
	store *Store
}

// NewHandler builds the payment service router.
func NewHandler(store *Store) http.Handler {
	h := &Handler{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /manage/health", httpx.Health)
	mux.HandleFunc("POST /api/v1/payment", h.create)
	mux.HandleFunc("GET /api/v1/payment/{paymentUid}", h.get)
	mux.HandleFunc("POST /api/v1/payment/{paymentUid}/cancel", h.cancel)

	return httpx.Logging(mux)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var request api.CreatePaymentRequest
	if err := httpx.DecodeJSON(r, &request); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if request.Price < 0 {
		httpx.WriteValidationError(w, http.StatusBadRequest, "validation failed", []httpx.FieldError{
			{Field: "price", Error: "must not be negative"},
		})
		return
	}

	created := api.Payment{
		PaymentUID: uuid.New(),
		Status:     api.PaymentStatusPaid,
		Price:      request.Price,
	}
	if err := h.store.Create(r.Context(), created); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to create payment")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	p, err := h.store.Get(r.Context(), r.PathValue("paymentUid"))
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "payment not found")
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load payment")
	default:
		httpx.WriteJSON(w, http.StatusOK, p)
	}
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	err := h.store.Cancel(r.Context(), r.PathValue("paymentUid"))
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "payment not found")
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "failed to cancel payment")
	default:
		httpx.WriteNoContent(w)
	}
}
