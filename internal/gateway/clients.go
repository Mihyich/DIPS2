package gateway

import (
	"context"
	"net/http"
	"net/url"

	"github.com/dips2/car-rental/internal/api"
	"github.com/dips2/car-rental/internal/httpx"
)

type CarsClient struct {
	client *httpx.Client
}

func NewCarsClient(baseURL string) *CarsClient {
	return &CarsClient{client: httpx.NewClient(baseURL)}
}

func (c *CarsClient) List(ctx context.Context, query url.Values) (api.PaginationResponse, error) {
	var result api.PaginationResponse
	err := c.client.Do(ctx, httpx.RequestOptions{
		Method: http.MethodGet,
		Path:   "/api/v1/cars",
		Query:  query,
		Out:    &result,
	})
	return result, err
}

func (c *CarsClient) Get(ctx context.Context, uid string) (api.Car, error) {
	var car api.Car
	err := c.client.Do(ctx, httpx.RequestOptions{
		Method: http.MethodGet,
		Path:   "/api/v1/cars/" + url.PathEscape(uid),
		Out:    &car,
	})
	return car, err
}

func (c *CarsClient) Reserve(ctx context.Context, uid string) (api.Car, error) {
	var car api.Car
	err := c.client.Do(ctx, httpx.RequestOptions{
		Method: http.MethodPost,
		Path:   "/api/v1/cars/" + url.PathEscape(uid) + "/reserve",
		Out:    &car,
	})
	return car, err
}

func (c *CarsClient) Release(ctx context.Context, uid string) error {
	return c.client.Do(ctx, httpx.RequestOptions{
		Method: http.MethodPost,
		Path:   "/api/v1/cars/" + url.PathEscape(uid) + "/release",
	})
}

// ===================================================================

type PaymentsClient struct {
	client *httpx.Client
}

func NewPaymentsClient(baseURL string) *PaymentsClient {
	return &PaymentsClient{client: httpx.NewClient(baseURL)}
}

func (c *PaymentsClient) Create(ctx context.Context, price int) (api.Payment, error) {
	var payment api.Payment
	err := c.client.Do(ctx, httpx.RequestOptions{
		Method: http.MethodPost,
		Path:   "/api/v1/payment",
		Body:   api.CreatePaymentRequest{Price: price},
		Out:    &payment,
	})
	return payment, err
}

func (c *PaymentsClient) Get(ctx context.Context, uid string) (api.Payment, error) {
	var payment api.Payment
	err := c.client.Do(ctx, httpx.RequestOptions{
		Method: http.MethodGet,
		Path:   "/api/v1/payment/" + url.PathEscape(uid),
		Out:    &payment,
	})
	return payment, err
}

func (c *PaymentsClient) Cancel(ctx context.Context, uid string) error {
	return c.client.Do(ctx, httpx.RequestOptions{
		Method: http.MethodPost,
		Path:   "/api/v1/payment/" + url.PathEscape(uid) + "/cancel",
	})
}

// ===================================================================

type RentalsClient struct {
	client *httpx.Client
}

func NewRentalsClient(baseURL string) *RentalsClient {
	return &RentalsClient{client: httpx.NewClient(baseURL)}
}

func (c *RentalsClient) Create(ctx context.Context, payload api.CreateRentalPayload) (api.RentalRecord, error) {
	var record api.RentalRecord
	err := c.client.Do(ctx, httpx.RequestOptions{
		Method: http.MethodPost,
		Path:   "/api/v1/rental",
		Body:   payload,
		Out:    &record,
	})
	return record, err
}

func (c *RentalsClient) List(ctx context.Context, username string) ([]api.RentalRecord, error) {
	query := url.Values{}
	query.Set("username", username)

	var records []api.RentalRecord
	err := c.client.Do(ctx, httpx.RequestOptions{
		Method: http.MethodGet,
		Path:   "/api/v1/rental",
		Query:  query,
		Out:    &records,
	})
	return records, err
}

func (c *RentalsClient) Get(ctx context.Context, uid, username string) (api.RentalRecord, error) {
	query := url.Values{}
	query.Set("username", username)

	var record api.RentalRecord
	err := c.client.Do(ctx, httpx.RequestOptions{
		Method: http.MethodGet,
		Path:   "/api/v1/rental/" + url.PathEscape(uid),
		Query:  query,
		Out:    &record,
	})
	return record, err
}

func (c *RentalsClient) Finish(ctx context.Context, uid, username string) error {
	return c.updateStatus(ctx, uid, username, "finish")
}

func (c *RentalsClient) Cancel(ctx context.Context, uid, username string) error {
	return c.client.Do(ctx, httpx.RequestOptions{
		Method: http.MethodDelete,
		Path:   "/api/v1/rental/" + url.PathEscape(uid),
		Query:  url.Values{"username": {username}},
	})
}

func (c *RentalsClient) updateStatus(ctx context.Context, uid, username, action string) error {
	return c.client.Do(ctx, httpx.RequestOptions{
		Method: http.MethodPost,
		Path:   "/api/v1/rental/" + url.PathEscape(uid) + "/" + action,
		Query:  url.Values{"username": {username}},
	})
}
