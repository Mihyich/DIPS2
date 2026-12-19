package cars

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/dips2/car-rental/internal/api"
	"github.com/dips2/car-rental/internal/httpx"
)

// Handler serves the HTTP API of the cars service.
type Handler struct {
	store *Store
}

// NewHandler builds the cars service router.
func NewHandler(store *Store) http.Handler {
	h := &Handler{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /manage/health", httpx.Health)
	mux.HandleFunc("GET /api/v1/cars", h.list)
	mux.HandleFunc("GET /api/v1/cars/{carUid}", h.get)
	mux.HandleFunc("POST /api/v1/cars/{carUid}/reserve", h.reserve)
	mux.HandleFunc("POST /api/v1/cars/{carUid}/release", h.release)

	return httpx.Logging(mux)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	page, size := parsePagination(r.URL.Query())
	showAll := r.URL.Query().Get("showAll") == "true"

	cars, total, err := h.store.List(r.Context(), showAll, size, (page-1)*size)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load cars")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, api.PaginationResponse{
		Page:          page,
		PageSize:      len(cars),
		TotalElements: total,
		Items:         cars,
	})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	car, err := h.store.Get(r.Context(), r.PathValue("carUid"))
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "car not found")
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load car")
	default:
		httpx.WriteJSON(w, http.StatusOK, car)
	}
}

func (h *Handler) reserve(w http.ResponseWriter, r *http.Request) {
	car, err := h.store.Reserve(r.Context(), r.PathValue("carUid"))
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "car not found")
	case errors.Is(err, ErrNotAvailable):
		httpx.WriteError(w, http.StatusConflict, "car is not available")
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "failed to reserve car")
	default:
		httpx.WriteJSON(w, http.StatusOK, car)
	}
}

func (h *Handler) release(w http.ResponseWriter, r *http.Request) {
	err := h.store.Release(r.Context(), r.PathValue("carUid"))
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "car not found")
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "failed to release car")
	default:
		httpx.WriteNoContent(w)
	}
}

// parsePagination normalizes the page/size query parameters. The public API
// uses 1-based pages (page=1 is the first page).
func parsePagination(values url.Values) (page int, size int) {
	page = 1
	if raw := values.Get("page"); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil {
			page = value
		}
	}
	if page < 1 {
		page = 1
	}

	size = 10
	if raw := values.Get("size"); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil && value > 0 {
			size = value
		}
	}
	if size > 100 {
		size = 100
	}
	return page, size
}
