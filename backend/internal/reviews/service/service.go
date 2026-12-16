package service

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/reviews/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/reviews/repository"
)

type Service struct {
	Repo  *repository.PostgresRepository
	Audit audit.Logger
}

func New(repo *repository.PostgresRepository, logger audit.Logger) *Service {
	return &Service{Repo: repo, Audit: logger}
}

func (s *Service) SubmitReview(ctx context.Context, customerUserID, orderID string, req domain.CreateReviewRequest, requestID string) (*domain.Review, error) {
	req.ProductID = strings.TrimSpace(req.ProductID)
	req.ReviewText = strings.TrimSpace(req.ReviewText)
	if req.Rating < 1 || req.Rating > 5 {
		return nil, httpxerrors.Validation([]response.FieldError{
			{Field: "rating", Code: "INVALID", Message: "Rating must be between 1 and 5."},
		})
	}
	if len([]rune(req.ReviewText)) > domain.MaxReviewTextLength {
		return nil, httpxerrors.Validation([]response.FieldError{
			{Field: "review_text", Code: "TOO_LONG", Message: "Review text is too long."},
		})
	}

	review, err := s.Repo.Create(ctx, customerUserID, orderID, req)
	switch {
	case errors.Is(err, repository.ErrOrderNotFound):
		return nil, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Order not found")
	case errors.Is(err, repository.ErrForbidden):
		return nil, httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "Order does not belong to this customer")
	case errors.Is(err, repository.ErrOrderNotEligible):
		return nil, httpxerrors.New(http.StatusConflict, httpxerrors.Code("REVIEW_NOT_ELIGIBLE"), "Only completed delivered or picked-up orders can be reviewed")
	case errors.Is(err, repository.ErrProductNotInOrder):
		return nil, httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("PRODUCT_NOT_IN_ORDER"), "Product is not part of this order")
	case errors.Is(err, repository.ErrDuplicateReview):
		return nil, httpxerrors.New(http.StatusConflict, httpxerrors.Code("REVIEW_ALREADY_SUBMITTED"), "A review has already been submitted for this target")
	case err != nil:
		return nil, err
	}

	_ = s.Audit.Log(ctx, &customerUserID, "customer", "review.submit", "review", &review.ID, nil,
		map[string]any{"order_id": review.OrderID, "rating": review.Rating, "product_id": review.ProductID},
		"", requestID)
	return review, nil
}

func (s *Service) ListForOrder(ctx context.Context, customerUserID, orderID string) ([]domain.Review, error) {
	reviews, err := s.Repo.ListForOrder(ctx, customerUserID, orderID)
	switch {
	case errors.Is(err, repository.ErrOrderNotFound):
		return nil, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Order not found")
	case errors.Is(err, repository.ErrForbidden):
		return nil, httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "Order does not belong to this customer")
	case err != nil:
		return nil, err
	}
	return reviews, nil
}

func (s *Service) ListVendor(ctx context.Context, vendorID string, limit int, cursor string) ([]domain.Review, string, domain.VendorReviewSummary, error) {
	reviews, next, err := s.Repo.ListVendor(ctx, vendorID, limit, cursor)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidCursor) {
			return nil, "", domain.VendorReviewSummary{}, httpxerrors.Validation([]response.FieldError{
				{Field: "cursor", Code: "INVALID", Message: "Invalid cursor."},
			})
		}
		return nil, "", domain.VendorReviewSummary{}, err
	}
	summary, err := s.Repo.VendorSummary(ctx, vendorID)
	if err != nil {
		return nil, "", domain.VendorReviewSummary{}, err
	}
	return reviews, next, summary, nil
}

func (s *Service) ListAll(ctx context.Context, includeRemoved bool, limit int, cursor string) ([]domain.Review, string, error) {
	reviews, next, err := s.Repo.ListAll(ctx, includeRemoved, limit, cursor)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidCursor) {
			return nil, "", httpxerrors.Validation([]response.FieldError{
				{Field: "cursor", Code: "INVALID", Message: "Invalid cursor."},
			})
		}
		return nil, "", err
	}
	return reviews, next, nil
}

func (s *Service) Remove(ctx context.Context, adminUserID, reviewID, reason, requestID string) (*domain.Review, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, httpxerrors.Validation([]response.FieldError{
			{Field: "reason", Code: "REQUIRED", Message: "A moderation reason is required."},
		})
	}
	if err := s.Repo.Remove(ctx, reviewID, adminUserID, reason); err != nil {
		if errors.Is(err, repository.ErrReviewNotFound) {
			return nil, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Review not found")
		}
		return nil, err
	}
	review, err := s.Repo.GetByID(ctx, reviewID)
	if err != nil {
		return nil, err
	}
	_ = s.Audit.Log(ctx, &adminUserID, "admin", "review.remove", "review", &reviewID, nil,
		map[string]any{"reason": reason, "vendor_id": review.VendorID}, "", requestID)
	return review, nil
}
