package routing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrUnavailable = errors.New("road route unavailable")

type Client struct {
	BaseURL    string
	Profile    string
	HTTPClient *http.Client
	Timeout    time.Duration
	MaxRetries int
}

func NewClient(baseURL, productBucket string) *Client {
	return &Client{
		BaseURL:    baseURL,
		Profile:    "driving",
		Timeout:    5 * time.Second,
		MaxRetries: 1,
	}
}

func (c *Client) DistanceMetres(ctx context.Context, fromLat, fromLon, toLat, toLon float64) (int64, error) {
	if c == nil || c.BaseURL == "" || c.Profile == "" || !valid(fromLat, fromLon) || !valid(toLat, toLon) {
		return 0, ErrUnavailable
	}
	endpoint := fmt.Sprintf("%s/route/v1/%s/%f,%f;%f,%f?overview=false", strings.TrimRight(c.BaseURL, "/"), url.PathEscape(c.Profile), fromLon, fromLat, toLon, toLat)
	client := c.HTTPClient
	if client == nil {
		timeout := c.Timeout
		if timeout <= 0 {
			timeout = 5 * time.Second
		}
		client = &http.Client{Timeout: timeout}
	}
	retries := c.MaxRetries
	if retries < 0 || retries > 3 {
		retries = 1
	}
	for attempt := 0; attempt <= retries; attempt++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return 0, ErrUnavailable
		}
		response, err := client.Do(request)
		if err != nil {
			continue
		}
		var payload struct {
			Code   string `json:"code"`
			Routes []struct {
				Distance float64 `json:"distance"`
			} `json:"routes"`
		}
		decodeErr := json.NewDecoder(response.Body).Decode(&payload)
		response.Body.Close()
		if response.StatusCode != http.StatusOK || decodeErr != nil || payload.Code != "Ok" || len(payload.Routes) == 0 {
			continue
		}
		distance := payload.Routes[0].Distance
		if math.IsNaN(distance) || math.IsInf(distance, 0) || distance < 0 || distance > math.MaxInt64 {
			continue
		}
		return int64(math.Round(distance)), nil
	}
	return 0, ErrUnavailable
}

func valid(lat, lon float64) bool {
	return !math.IsNaN(lat) && !math.IsNaN(lon) && lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}
