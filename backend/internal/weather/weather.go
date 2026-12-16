package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ErrUnavailable = errors.New("weather provider unavailable")

type Current struct {
	TemperatureC            float64   `json:"temperature_c"`
	HumidityPercent         int       `json:"humidity_percent"`
	WindMetresPerSecond     float64   `json:"wind_metres_per_second"`
	RainMillimetresLastHour *float64  `json:"rain_mm_last_hour,omitempty"`
	Description             string    `json:"description"`
	IconCode                string    `json:"icon_code"`
	ObservedAt              time.Time `json:"observed_at"`
	FetchedAt               time.Time `json:"fetched_at"`
	Stale                   bool      `json:"stale"`
	Source                  string    `json:"source"`
}
type entry struct {
	data    Current
	expires time.Time
}
type Client struct {
	Key, BaseURL   string
	OneCallBaseURL string
	TTL            time.Duration
	HTTP           *http.Client
	mu             sync.Mutex
	cache          map[string]entry
	forecastCache  map[string]forecastEntry
}

func (c *Client) Get(ctx context.Context, lat, lon float64) (Current, error) {
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return Current{}, fmt.Errorf("invalid coordinates")
	}
	if c.Key == "" {
		return Current{}, ErrUnavailable
	}
	key := fmt.Sprintf("%.4f,%.4f", lat, lon)
	c.mu.Lock()
	cached, ok := c.cache[key]
	c.mu.Unlock()
	if ok && time.Now().Before(cached.expires) {
		return cached.data, nil
	}
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = "https://api.openweathermap.org/data/2.5"
	}
	endpoint, err := url.Parse(base + "/weather")
	if err != nil {
		return Current{}, ErrUnavailable
	}
	query := endpoint.Query()
	query.Set("lat", strconv.FormatFloat(lat, 'f', 6, 64))
	query.Set("lon", strconv.FormatFloat(lon, 'f', 6, 64))
	query.Set("units", "metric")
	query.Set("appid", c.Key)
	endpoint.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return Current{}, ErrUnavailable
	}
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	response, err := client.Do(req)
	if err != nil {
		return stale(cached, ok)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return stale(cached, ok)
	}
	var raw struct {
		Main struct {
			Temp     *float64 `json:"temp"`
			Humidity *int     `json:"humidity"`
		} `json:"main"`
		Wind struct {
			Speed *float64 `json:"speed"`
		} `json:"wind"`
		Rain    map[string]float64 `json:"rain"`
		Weather []struct {
			Description string `json:"description"`
			Icon        string `json:"icon"`
		} `json:"weather"`
		DT int64 `json:"dt"`
	}
	if err := json.NewDecoder(response.Body).Decode(&raw); err != nil {
		return stale(cached, ok)
	}
	if raw.DT <= 0 || len(raw.Weather) == 0 || raw.Main.Temp == nil || raw.Main.Humidity == nil || raw.Wind.Speed == nil || *raw.Main.Humidity < 0 || *raw.Main.Humidity > 100 {
		return stale(cached, ok)
	}
	now := time.Now().UTC()
	data := Current{TemperatureC: *raw.Main.Temp, HumidityPercent: *raw.Main.Humidity, WindMetresPerSecond: *raw.Wind.Speed, Description: raw.Weather[0].Description, IconCode: raw.Weather[0].Icon, ObservedAt: time.Unix(raw.DT, 0).UTC(), FetchedAt: now, Source: "OpenWeather"}
	if rain, exists := raw.Rain["1h"]; exists {
		data.RainMillimetresLastHour = &rain
	}
	ttl := c.TTL
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	c.mu.Lock()
	if c.cache == nil {
		c.cache = map[string]entry{}
	}
	c.cache[key] = entry{data: data, expires: now.Add(ttl)}
	c.mu.Unlock()
	return data, nil
}
func stale(cached entry, ok bool) (Current, error) {
	if ok {
		data := cached.data
		data.Stale = true
		return data, nil
	}
	return Current{}, ErrUnavailable
}
