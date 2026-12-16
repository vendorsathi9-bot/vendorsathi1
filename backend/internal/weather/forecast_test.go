package weather

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type forecastTransport func(*http.Request) (*http.Response, error)

func (f forecastTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestForecastUsesFiveDayEndpointAndCachesResult(t *testing.T) {
	calls := 0
	c := &Client{Key: "test-key", HTTP: &http.Client{Transport: forecastTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path != "/data/2.5/forecast" || r.URL.Query().Get("units") != "metric" {
			t.Fatalf("wrong forecast request: %s", r.URL.String())
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"list":[
{"dt":1796000400,"main":{"temp":27,"humidity":65},"wind":{"speed":3},"pop":0.2,"weather":[{"description":"cloudy","icon":"03d"}]},
{"dt":1796011200,"main":{"temp":29,"humidity":60},"wind":{"speed":4},"pop":0.4,"weather":[{"description":"rain","icon":"10d"}]},
{"dt":1796086800,"main":{"temp":26,"humidity":70},"wind":{"speed":2},"pop":0.1,"weather":[{"description":"clear","icon":"01d"}]}
]}`))}, nil
	})}}
	a, err := c.GetForecast(context.Background(), 12.3, 76.6)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Hourly) != 3 || len(a.Daily) < 1 || a.Daily[0].RainProbability != 0.4 {
		t.Fatalf("unexpected forecast: %+v", a)
	}
	if a.Source != "OpenWeather 5 Day / 3 Hour" {
		t.Fatalf("unexpected source: %s", a.Source)
	}
	_, err = c.GetForecast(context.Background(), 12.3, 76.6)
	if err != nil || calls != 1 {
		t.Fatalf("cache missed: calls=%d err=%v", calls, err)
	}
}

func TestForecastSupportsOneCallWhenConfigured(t *testing.T) {
	c := &Client{Key: "test-key", OneCallBaseURL: "https://api.openweathermap.org/data/3.0/onecall", HTTP: &http.Client{Transport: forecastTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/data/3.0/onecall" {
			t.Fatalf("wrong onecall path: %s", r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"hourly":[{"dt":1796000000,"temp":27,"humidity":65,"wind_speed":3,"pop":0.2,"weather":[{"description":"cloudy","icon":"03d"}]}],"daily":[{"dt":1796000000,"temp":{"day":28},"humidity":60,"wind_speed":4,"pop":0.3,"weather":[{"description":"rain","icon":"10d"}]}]}`))}, nil
	})}}
	a, err := c.GetForecast(context.Background(), 12.3, 76.6)
	if err != nil {
		t.Fatal(err)
	}
	if a.Source != "OpenWeather One Call 3.0" || len(a.Hourly) != 1 || len(a.Daily) != 1 {
		t.Fatalf("unexpected forecast: %+v", a)
	}
}
func TestForecastUnavailableWithoutKey(t *testing.T) {
	if _, err := (&Client{}).GetForecast(context.Background(), 12, 77); err != ErrUnavailable {
		t.Fatalf("wanted unavailable, got %v", err)
	}
}
