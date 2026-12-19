// Package api contains the wire types shared by the services.
//
// Every service still owns its own database and its own storage layer. These
// structs only describe the HTTP contracts (JSON field names) so that the
// gateway and the downstream services agree on the format.
package api

// Payment statuses.
const (
	PaymentStatusPaid     = "PAID"
	PaymentStatusCanceled = "CANCELED"
)

// Rental statuses.
const (
	RentalStatusInProgress = "IN_PROGRESS"
	RentalStatusFinished   = "FINISHED"
	RentalStatusCanceled   = "CANCELED"
)

// Car is a car representation returned by the cars service.
type Car struct {
	CarUID             string  `json:"carUid"`
	Brand              string  `json:"brand"`
	Model              string  `json:"model"`
	RegistrationNumber string  `json:"registrationNumber"`
	Power              *int    `json:"power"`
	Type               *string `json:"type"`
	Price              int     `json:"price"`
	Available          bool    `json:"available"`
}

// PaginationResponse is the paginated list of cars.
type PaginationResponse struct {
	Page          int   `json:"page"`
	PageSize      int   `json:"pageSize"`
	TotalElements int   `json:"totalElements"`
	Items         []Car `json:"items"`
}

// Payment is a payment record.
type Payment struct {
	PaymentUID string `json:"paymentUid"`
	Status     string `json:"status"`
	Price      int    `json:"price"`
}

// CreatePaymentRequest is the body of POST /api/v1/payment.
type CreatePaymentRequest struct {
	Price int `json:"price"`
}

// RentalRecord is the rental representation stored by the rental service.
// The gateway enriches it with car and payment information before returning
// it to the client.
type RentalRecord struct {
	RentalUID  string `json:"rentalUid"`
	Username   string `json:"username"`
	PaymentUID string `json:"paymentUid"`
	CarUID     string `json:"carUid"`
	DateFrom   string `json:"dateFrom"`
	DateTo     string `json:"dateTo"`
	Status     string `json:"status"`
}

// CreateRentalPayload is the body of the internal rental creation request.
type CreateRentalPayload struct {
	RentalUID  string `json:"rentalUid,omitempty"`
	Username   string `json:"username"`
	PaymentUID string `json:"paymentUid"`
	CarUID     string `json:"carUid"`
	DateFrom   string `json:"dateFrom"`
	DateTo     string `json:"dateTo"`
}

// CreateRentalRequest is the body of POST /api/v1/rental on the gateway.
type CreateRentalRequest struct {
	CarUID   string `json:"carUid"`
	DateFrom string `json:"dateFrom"`
	DateTo   string `json:"dateTo"`
}

// CarInfo is the short car representation embedded into a rental response.
type CarInfo struct {
	CarUID             string `json:"carUid"`
	Brand              string `json:"brand"`
	Model              string `json:"model"`
	RegistrationNumber string `json:"registrationNumber"`
}

// PaymentInfo is the payment representation embedded into a rental response.
type PaymentInfo struct {
	PaymentUID string `json:"paymentUid"`
	Status     string `json:"status"`
	Price      int    `json:"price"`
}

// RentalResponse is the rental representation returned by the gateway.
type RentalResponse struct {
	RentalUID string      `json:"rentalUid"`
	Status    string      `json:"status"`
	DateFrom  string      `json:"dateFrom"`
	DateTo    string      `json:"dateTo"`
	Car       CarInfo     `json:"car"`
	Payment   PaymentInfo `json:"payment"`
}

// CreateRentalResponse is returned by POST /api/v1/rental on the gateway.
type CreateRentalResponse struct {
	RentalUID string      `json:"rentalUid"`
	Status    string      `json:"status"`
	CarUID    string      `json:"carUid"`
	DateFrom  string      `json:"dateFrom"`
	DateTo    string      `json:"dateTo"`
	Payment   PaymentInfo `json:"payment"`
}
