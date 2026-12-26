package ticketpro

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL: "https://legacy-widget.ticketpro.by",
	}
}

func (c *Client) FetchPlaces(ctx context.Context, eventID string) ([]Seat, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf(
			"%s/api/v1/booking-service/events/%s/places?widgetId=3",
			c.baseURL,
			eventID,
		),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch places: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"unexpected status code: %d",
			resp.StatusCode)
	}

	var placesResponse PlacesResponse

	err = json.NewDecoder(resp.Body).Decode(&placesResponse)
	if err != nil {
		return nil, fmt.Errorf("decode places: %w", err)
	}

	return placesResponse.Seats, nil
}
