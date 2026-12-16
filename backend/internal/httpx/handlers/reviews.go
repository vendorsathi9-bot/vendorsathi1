package handlers

import (
	"net/http"
	"strings"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/reviews/domain"
	reviewsservice "github.com/vendorsaathi/vendorsaathi/backend/internal/reviews/service"
)

// ReviewHandler exposes customer submission, vendor review visibility, and
// Super Admin moderation. Vendor ids are always derived from the
// authenticated owner, never from the request.
type ReviewHandler struct {
	Svc        *reviewsservice.Service
	Onboarding *onboardingservice.Service
}

func (h *ReviewHandler) SubmitCustomerReview(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req domain.CreateReviewRequest
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	review, err := h.Svc.SubmitReview(r.Context(), user.ID, r.PathValue("id"), req, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{"review": review})
}

func (h *ReviewHandler) ListCustomerOrderReviews(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	reviews, err := h.Svc.ListForOrder(r.Context(), user.ID, r.PathValue("id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if reviews == nil {
		reviews = []domain.Review{}
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"reviews": reviews})
}

func (h *ReviewHandler) ListVendorReviews(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	profile, err := h.Onboarding.GetVendorProfile(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	reviews, next, summary, err := h.Svc.ListVendor(r.Context(), profile.ID, orderLimit(r), r.URL.Query().Get("cursor"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if reviews == nil {
		reviews = []domain.Review{}
	}
	response.JSON(w, r, http.StatusOK, map[string]any{
		"reviews": reviews,
		"cursor":  next,
		"summary": summary,
	})
}

func (h *ReviewHandler) AdminListReviews(w http.ResponseWriter, r *http.Request) {
	includeRemoved := strings.EqualFold(r.URL.Query().Get("include_removed"), "true")
	reviews, next, err := h.Svc.ListAll(r.Context(), includeRemoved, orderLimit(r), r.URL.Query().Get("cursor"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if reviews == nil {
		reviews = []domain.Review{}
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"reviews": reviews, "cursor": next})
}

func (h *ReviewHandler) AdminRemoveReview(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req domain.RemoveReviewRequest
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	review, err := h.Svc.Remove(r.Context(), user.ID, r.PathValue("id"), req.Reason, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"review": review})
}
