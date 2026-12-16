package handlers

import (
	"net/http"
	"time"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/reports"
)

type ReportHandler struct {
	Service    *reports.Service
	Onboarding *onboardingservice.Service
}

func (h *ReportHandler) vendor(w http.ResponseWriter, r *http.Request) (string, bool) {
	user, ok := currentUser(w, r)
	if !ok {
		return "", false
	}
	profile, err := h.Onboarding.GetVendorProfile(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return "", false
	}
	return profile.ID, true
}
func reportPeriod(w http.ResponseWriter, r *http.Request) (string, bool) {
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "monthly"
	}
	if _, _, ok := reports.Window(time.Now(), period); !ok {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "period must be daily, weekly or monthly", nil, false)
		return "", false
	}
	return period, true
}
func (h *ReportHandler) Overview(w http.ResponseWriter, r *http.Request) {
	vendorID, ok := h.vendor(w, r)
	if !ok {
		return
	}
	period, ok := reportPeriod(w, r)
	if !ok {
		return
	}
	summary, err := h.Service.Summary(r.Context(), vendorID, period, time.Now())
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"summary": summary})
}
func (h *ReportHandler) Products(w http.ResponseWriter, r *http.Request) {
	vendorID, ok := h.vendor(w, r)
	if !ok {
		return
	}
	period, ok := reportPeriod(w, r)
	if !ok {
		return
	}
	from, to, _ := reports.Window(time.Now(), period)
	products, err := h.Service.Products(r.Context(), vendorID, from, to)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"period": period, "timezone": "Asia/Kolkata", "products": products})
}
