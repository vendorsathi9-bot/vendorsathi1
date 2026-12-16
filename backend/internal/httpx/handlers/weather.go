package handlers

import (
	"errors"
	"net/http"

	customerservice "github.com/vendorsaathi/vendorsaathi/backend/internal/customer/service"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/weather"
)

type WeatherHandler struct {
	Client     *weather.Client
	Onboarding *onboardingservice.Service
	Customer   *customerservice.Service
}

func (h *WeatherHandler) CustomerWeather(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	lat, lon, pincode, err := h.Customer.WeatherCoordinates(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	switch r.URL.Path {
	case "/api/v1/customer/weather/current":
		v, err := h.Client.Get(r.Context(), lat, lon)
		if err != nil {
			response.Error(w, r, 503, "WEATHER_UNAVAILABLE", "Weather is unavailable", nil, true)
			return
		}
		response.JSON(w, r, 200, map[string]any{"weather": v, "location_pincode": pincode})
	case "/api/v1/customer/weather/hourly", "/api/v1/customer/weather/daily":
		v, err := h.Client.GetForecast(r.Context(), lat, lon)
		if err != nil {
			response.Error(w, r, 503, "WEATHER_CAPABILITY_UNAVAILABLE", "Forecast is unavailable for this account or location", nil, true)
			return
		}
		points := v.Hourly
		if r.URL.Path == "/api/v1/customer/weather/daily" {
			points = v.Daily
		}
		response.JSON(w, r, 200, map[string]any{"forecast": points, "fetched_at": v.FetchedAt, "stale": v.Stale, "location_pincode": pincode})
	}
}

func (h *WeatherHandler) Current(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	profile, err := h.Onboarding.GetVendorProfile(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if profile.Latitude == nil || profile.Longitude == nil {
		response.Error(w, r, http.StatusUnprocessableEntity, "WEATHER_LOCATION_UNAVAILABLE", "Set shop coordinates to view weather", nil, false)
		return
	}
	current, err := h.Client.Get(r.Context(), *profile.Latitude, *profile.Longitude)
	if err != nil {
		if errors.Is(err, weather.ErrUnavailable) {
			response.Error(w, r, http.StatusServiceUnavailable, "WEATHER_UNAVAILABLE", "Weather is unavailable", nil, true)
		} else {
			httpxerrors.Write(w, r, err)
		}
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"weather": current})
}
func (h *WeatherHandler) Forecast(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	profile, err := h.Onboarding.GetVendorProfile(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if profile.Latitude == nil || profile.Longitude == nil {
		response.Error(w, r, 422, "WEATHER_LOCATION_UNAVAILABLE", "Set shop coordinates to view weather", nil, false)
		return
	}
	forecast, err := h.Client.GetForecast(r.Context(), *profile.Latitude, *profile.Longitude)
	if err != nil {
		response.Error(w, r, 503, "WEATHER_CAPABILITY_UNAVAILABLE", "Forecast is unavailable for this account or location", nil, true)
		return
	}
	if r.URL.Path == "/api/v1/weather/hourly" {
		response.JSON(w, r, 200, map[string]any{"forecast": forecast.Hourly, "fetched_at": forecast.FetchedAt, "stale": forecast.Stale, "source": forecast.Source})
		return
	}
	response.JSON(w, r, 200, map[string]any{"forecast": forecast.Daily, "fetched_at": forecast.FetchedAt, "stale": forecast.Stale, "source": forecast.Source})
}
