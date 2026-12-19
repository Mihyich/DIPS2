package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dips2/car-rental/internal/api"
)

const testCarUID = "109b42f3-198d-4c89-9276-a7520a7120ab"

// TestCreateRentalOrchestration checks the whole "book a car" flow: the
// gateway must reserve the car, create a payment for days*price and finally
// create the rental.
func TestCreateRentalOrchestration(t *testing.T) {
	var (
		reserved  bool
		paidPrice int
		created   api.CreateRentalPayload
	)

	cars := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/cars/"+testCarUID+"/reserve" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		reserved = true
		writeTestJSON(w, http.StatusOK, api.Car{
			CarUID:             testCarUID,
			Brand:              "Mercedes Benz",
			Model:              "GLA 250",
			RegistrationNumber: "ЛО777Х799",
			Price:              3500,
			Available:          false,
		})
	}))
	defer cars.Close()

	payments := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request api.CreatePaymentRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		paidPrice = request.Price
		writeTestJSON(w, http.StatusCreated, api.Payment{
			PaymentUID: "238c733c-fb1e-40a9-aadb-73cb8f90675d",
			Status:     api.PaymentStatusPaid,
			Price:      request.Price,
		})
	}))
	defer payments.Close()

	rentals := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&created); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		writeTestJSON(w, http.StatusCreated, api.RentalRecord{
			RentalUID:  "4fd4fc0c-7840-483c-bcf5-3e2be7d4ea69",
			Username:   created.Username,
			PaymentUID: created.PaymentUID,
			CarUID:     created.CarUID,
			DateFrom:   created.DateFrom,
			DateTo:     created.DateTo,
			Status:     api.RentalStatusInProgress,
		})
	}))
	defer rentals.Close()

	handler := NewHandler(NewCarsClient(cars.URL), NewPaymentsClient(payments.URL), NewRentalsClient(rentals.URL))

	body := strings.NewReader(`{"carUid":"` + testCarUID + `","dateFrom":"2021-10-08","dateTo":"2021-10-11"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/rental", body)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-Name", "Test Max")

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if !reserved {
		t.Fatal("the car was not reserved")
	}
	if paidPrice != 3*3500 {
		t.Fatalf("payment price = %d, want %d", paidPrice, 3*3500)
	}
	if created.Username != "Test Max" {
		t.Fatalf("username = %q, want %q", created.Username, "Test Max")
	}
	if created.DateFrom != "2021-10-08" || created.DateTo != "2021-10-11" {
		t.Fatalf("unexpected dates: %s - %s", created.DateFrom, created.DateTo)
	}

	var response api.CreateRentalResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Status != api.RentalStatusInProgress {
		t.Fatalf("status = %q, want %q", response.Status, api.RentalStatusInProgress)
	}
	if response.Payment.Price != 10500 {
		t.Fatalf("response price = %d, want %d", response.Payment.Price, 10500)
	}
}

func TestRequireUsername(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/rental", nil)
	recorder := httptest.NewRecorder()

	if _, ok := requireUsername(recorder, request); ok {
		t.Fatal("empty X-User-Name must be rejected")
	}
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}

	request.Header.Set("X-User-Name", "Test Max")
	if username, ok := requireUsername(recorder, request); !ok || username != "Test Max" {
		t.Fatalf("unexpected result: %q, %v", username, ok)
	}
}

func writeTestJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
