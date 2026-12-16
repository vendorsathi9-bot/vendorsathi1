package weather

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (t transport) RoundTrip(r *http.Request) (*http.Response, error) { return t(r) }
func TestCurrentCachesAndMarksStaleOnProviderFailure(t *testing.T) {
	calls := 0
	client := &Client{Key: "test", BaseURL: "https://example.test/data/2.5", TTL: time.Millisecond, HTTP: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path != "/data/2.5/weather" || r.URL.Query().Get("appid") != "test" {
			t.Fatalf("unexpected request %s", r.URL)
		}
		if calls > 1 {
			return &http.Response{StatusCode: 429, Body: io.NopCloser(strings.NewReader("")), Header: http.Header{}}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"dt":1796140800,"main":{"temp":25,"humidity":70},"wind":{"speed":3},"rain":{"1h":2},"weather":[{"description":"rain","icon":"10d"}]}`)), Header: http.Header{}}, nil
	})}}
	first, err := client.Get(context.Background(), 12, 77)
	if err != nil || first.Stale || first.RainMillimetresLastHour == nil {
		t.Fatalf("first: %+v %v", first, err)
	}
	_, err = client.Get(context.Background(), 12, 77)
	if err != nil || calls != 1 {
		t.Fatalf("cache: %d %v", calls, err)
	}
	time.Sleep(2 * time.Millisecond)
	stale, err := client.Get(context.Background(), 12, 77)
	if err != nil || !stale.Stale || calls != 2 {
		t.Fatalf("stale: %+v %v %d", stale, err, calls)
	}
}
func TestMissingKeyUnavailable(t *testing.T) {
	_, err := (&Client{}).Get(context.Background(), 12, 77)
	if err != ErrUnavailable {
		t.Fatal(err)
	}
}
