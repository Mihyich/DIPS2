package gateway

import (
	"testing"

	"github.com/dips2/car-rental/internal/api"
)

func TestValidateCreateRental(t *testing.T) {
	tests := []struct {
		name       string
		request    api.CreateRentalRequest
		wantErrors int
	}{
		{
			name: "valid request",
			request: api.CreateRentalRequest{
				CarUID:   "109b42f3-198d-4c89-9276-a7520a7120ab",
				DateFrom: "2021-10-08",
				DateTo:   "2021-10-11",
			},
			wantErrors: 0,
		},
		{
			name:       "empty request",
			request:    api.CreateRentalRequest{},
			wantErrors: 3,
		},
		{
			name: "invalid uuid",
			request: api.CreateRentalRequest{
				CarUID:   "not-a-uuid",
				DateFrom: "2021-10-08",
				DateTo:   "2021-10-11",
			},
			wantErrors: 1,
		},
		{
			name: "invalid dates",
			request: api.CreateRentalRequest{
				CarUID:   "109b42f3-198d-4c89-9276-a7520a7120ab",
				DateFrom: "08.10.2021",
				DateTo:   "11.10.2021",
			},
			wantErrors: 2,
		},
		{
			name: "dateTo before dateFrom",
			request: api.CreateRentalRequest{
				CarUID:   "109b42f3-198d-4c89-9276-a7520a7120ab",
				DateFrom: "2021-10-11",
				DateTo:   "2021-10-08",
			},
			wantErrors: 1,
		},
		{
			name: "dateTo equals dateFrom",
			request: api.CreateRentalRequest{
				CarUID:   "109b42f3-198d-4c89-9276-a7520a7120ab",
				DateFrom: "2021-10-08",
				DateTo:   "2021-10-08",
			},
			wantErrors: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, errs := validateCreateRental(test.request)
			if len(errs) != test.wantErrors {
				t.Fatalf("got %d validation errors, want %d: %+v", len(errs), test.wantErrors, errs)
			}
		})
	}
}
