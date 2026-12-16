package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type ForecastPoint struct {
	At                  time.Time `json:"at"`
	TemperatureC        float64   `json:"temperature_c"`
	HumidityPercent     int       `json:"humidity_percent"`
	WindMetresPerSecond float64   `json:"wind_metres_per_second"`
	RainProbability     float64   `json:"rain_probability"`
	Description         string    `json:"description"`
	IconCode            string    `json:"icon_code"`
}
type Forecast struct {
	Hourly    []ForecastPoint `json:"hourly"`
	Daily     []ForecastPoint `json:"daily"`
	FetchedAt time.Time       `json:"fetched_at"`
	Stale     bool            `json:"stale"`
	Source    string          `json:"source"`
}
type forecastEntry struct {
	data    Forecast
	expires time.Time
}

func (c *Client) GetForecast(ctx context.Context, lat, lon float64) (Forecast, error) {
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 || c.Key == "" {
		return Forecast{}, ErrUnavailable
	}
	key := fmt.Sprintf("%.4f,%.4f", lat, lon)
	c.mu.Lock()
	cached, ok := c.forecastCache[key]
	c.mu.Unlock()
	if ok && time.Now().Before(cached.expires) {
		return cached.data, nil
	}

	// Primary: 5 day / 3 hour forecast (works with standard OpenWeather keys).
	// Also supports an explicit OneCall 3.0 URL when the account is entitled.
	base := strings.TrimSpace(c.OneCallBaseURL)
	source := "OpenWeather 5 Day / 3 Hour"
	if base == "" {
		base = "https://api.openweathermap.org/data/2.5/forecast"
	}
	endpoint, err := url.Parse(base)
	if err != nil {
		return Forecast{}, ErrUnavailable
	}
	q := endpoint.Query()
	q.Set("lat", strconv.FormatFloat(lat, 'f', 6, 64))
	q.Set("lon", strconv.FormatFloat(lon, 'f', 6, 64))
	q.Set("units", "metric")
	q.Set("appid", c.Key)
	// One Call supports excludes; the 2.5 forecast endpoint ignores them safely.
	if strings.Contains(endpoint.Path, "/onecall") {
		q.Set("exclude", "current,minutely,alerts")
		source = "OpenWeather One Call 3.0"
	}
	endpoint.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return Forecast{}, ErrUnavailable
	}
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	response, err := client.Do(req)
	if err != nil {
		return staleForecast(cached, ok)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return staleForecast(cached, ok)
	}

	var result Forecast
	if strings.Contains(endpoint.Path, "/onecall") {
		result, err = c.parseOneCallForecast(response, cached, ok)
	} else {
		result, err = c.parseFiveDayForecast(response, cached, ok, source)
	}
	if err != nil {
		return Forecast{}, err
	}
	c.storeForecast(key, result)
	return result, nil
}

func (c *Client) parseOneCallForecast(response *http.Response, cached forecastEntry, ok bool) (Forecast, error) {
	var raw struct {
		Hourly []struct {
			DT       int64   `json:"dt"`
			Temp     float64 `json:"temp"`
			Humidity int     `json:"humidity"`
			Wind     float64 `json:"wind_speed"`
			Pop      float64 `json:"pop"`
			Weather  []struct {
				Description string `json:"description"`
				Icon        string `json:"icon"`
			} `json:"weather"`
		} `json:"hourly"`
		Daily []struct {
			DT   int64 `json:"dt"`
			Temp struct {
				Day float64 `json:"day"`
			} `json:"temp"`
			Humidity int     `json:"humidity"`
			Wind     float64 `json:"wind_speed"`
			Pop      float64 `json:"pop"`
			Weather  []struct {
				Description string `json:"description"`
				Icon        string `json:"icon"`
			} `json:"weather"`
		} `json:"daily"`
	}
	if err := json.NewDecoder(response.Body).Decode(&raw); err != nil || len(raw.Hourly) == 0 || len(raw.Daily) == 0 {
		return staleForecast(cached, ok)
	}
	result := Forecast{Hourly: []ForecastPoint{}, Daily: []ForecastPoint{}, FetchedAt: time.Now().UTC(), Source: "OpenWeather One Call 3.0"}
	for _, v := range raw.Hourly {
		if len(result.Hourly) == 48 {
			break
		}
		if v.DT <= 0 || len(v.Weather) == 0 || v.Humidity < 0 || v.Humidity > 100 || v.Pop < 0 || v.Pop > 1 {
			continue
		}
		result.Hourly = append(result.Hourly, ForecastPoint{At: time.Unix(v.DT, 0).UTC(), TemperatureC: v.Temp, HumidityPercent: v.Humidity, WindMetresPerSecond: v.Wind, RainProbability: v.Pop, Description: v.Weather[0].Description, IconCode: v.Weather[0].Icon})
	}
	for _, v := range raw.Daily {
		if len(result.Daily) == 7 {
			break
		}
		if v.DT <= 0 || len(v.Weather) == 0 || v.Humidity < 0 || v.Humidity > 100 || v.Pop < 0 || v.Pop > 1 {
			continue
		}
		result.Daily = append(result.Daily, ForecastPoint{At: time.Unix(v.DT, 0).UTC(), TemperatureC: v.Temp.Day, HumidityPercent: v.Humidity, WindMetresPerSecond: v.Wind, RainProbability: v.Pop, Description: v.Weather[0].Description, IconCode: v.Weather[0].Icon})
	}
	if len(result.Hourly) == 0 || len(result.Daily) == 0 {
		return staleForecast(cached, ok)
	}
	return result, nil
}

func (c *Client) parseFiveDayForecast(response *http.Response, cached forecastEntry, ok bool, source string) (Forecast, error) {
	var raw struct {
		List []struct {
			DT   int64 `json:"dt"`
			Main struct {
				Temp     *float64 `json:"temp"`
				Humidity *int     `json:"humidity"`
			} `json:"main"`
			Wind struct {
				Speed *float64 `json:"speed"`
			} `json:"wind"`
			Pop     float64 `json:"pop"`
			Weather []struct {
				Description string `json:"description"`
				Icon        string `json:"icon"`
			} `json:"weather"`
		} `json:"list"`
	}
	if err := json.NewDecoder(response.Body).Decode(&raw); err != nil || len(raw.List) == 0 {
		return staleForecast(cached, ok)
	}
	result := Forecast{Hourly: []ForecastPoint{}, Daily: []ForecastPoint{}, FetchedAt: time.Now().UTC(), Source: source}
	type dayAgg struct {
		date        string
		at          time.Time
		tempSum     float64
		humiditySum int
		windSum     float64
		popMax      float64
		count       int
		desc        string
		icon        string
		noonScore   int
	}
	days := map[string]*dayAgg{}
	order := []string{}
	for _, v := range raw.List {
		if v.DT <= 0 || len(v.Weather) == 0 || v.Main.Temp == nil || v.Main.Humidity == nil || v.Wind.Speed == nil || *v.Main.Humidity < 0 || *v.Main.Humidity > 100 || v.Pop < 0 || v.Pop > 1 {
			continue
		}
		at := time.Unix(v.DT, 0).UTC()
		point := ForecastPoint{At: at, TemperatureC: *v.Main.Temp, HumidityPercent: *v.Main.Humidity, WindMetresPerSecond: *v.Wind.Speed, RainProbability: v.Pop, Description: v.Weather[0].Description, IconCode: v.Weather[0].Icon}
		if len(result.Hourly) < 24 {
			result.Hourly = append(result.Hourly, point)
		}
		day := at.Format("2006-01-02")
		agg := days[day]
		if agg == nil {
			agg = &dayAgg{date: day, at: at, desc: point.Description, icon: point.IconCode, noonScore: 999}
			days[day] = agg
			order = append(order, day)
		}
		agg.tempSum += point.TemperatureC
		agg.humiditySum += point.HumidityPercent
		agg.windSum += point.WindMetresPerSecond
		agg.count++
		if point.RainProbability > agg.popMax {
			agg.popMax = point.RainProbability
		}
		// Prefer a midday sample for representative description/icon.
		hour := at.UTC().Hour()
		score := hour - 12
		if score < 0 {
			score = -score
		}
		if score < agg.noonScore {
			agg.noonScore = score
			agg.desc = point.Description
			agg.icon = point.IconCode
			agg.at = at
		}
	}
	for _, day := range order {
		if len(result.Daily) == 7 {
			break
		}
		agg := days[day]
		if agg == nil || agg.count == 0 {
			continue
		}
		result.Daily = append(result.Daily, ForecastPoint{
			At:                  agg.at,
			TemperatureC:        agg.tempSum / float64(agg.count),
			HumidityPercent:     int(float64(agg.humiditySum)/float64(agg.count) + 0.5),
			WindMetresPerSecond: agg.windSum / float64(agg.count),
			RainProbability:     agg.popMax,
			Description:         agg.desc,
			IconCode:            agg.icon,
		})
	}
	if len(result.Hourly) == 0 || len(result.Daily) == 0 {
		return staleForecast(cached, ok)
	}
	return result, nil
}

func (c *Client) storeForecast(key string, result Forecast) {
	ttl := c.TTL
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	c.mu.Lock()
	if c.forecastCache == nil {
		c.forecastCache = map[string]forecastEntry{}
	}
	c.forecastCache[key] = forecastEntry{data: result, expires: result.FetchedAt.Add(ttl)}
	c.mu.Unlock()
}
func staleForecast(cached forecastEntry, ok bool) (Forecast, error) {
	if ok {
		v := cached.data
		v.Stale = true
		return v, nil
	}
	return Forecast{}, ErrUnavailable
}
