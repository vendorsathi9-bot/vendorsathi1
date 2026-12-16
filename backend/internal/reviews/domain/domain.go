package domain

import "time"

// Review statuses follow the PRD: a submitted review is published immediately
// and a Super Admin may later remove it.
const (
	StatusPublished = "published"
	StatusRemoved   = "removed"
)

// Review is a customer's rating of a vendor or one of that vendor's products
// for a specific completed order.
type Review struct {
	ID             string     `json:"id"`
	CustomerUserID string     `json:"customer_user_id"`
	CustomerName   string     `json:"customer_name"`
	VendorID       string     `json:"vendor_id"`
	VendorName     string     `json:"vendor_name,omitempty"`
	ProductID      *string    `json:"product_id,omitempty"`
	ProductName    string     `json:"product_name,omitempty"`
	OrderID        string     `json:"order_id"`
	OrderNumber    string     `json:"order_number"`
	Rating         int        `json:"rating"`
	ReviewText     string     `json:"review_text,omitempty"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	ModeratedAt    *time.Time `json:"moderated_at,omitempty"`
}

// CreateReviewRequest is the customer-supplied body. ProductID is optional;
// when absent the review rates the vendor.
type CreateReviewRequest struct {
	ProductID  string `json:"product_id,omitempty"`
	Rating     int    `json:"rating"`
	ReviewText string `json:"review_text,omitempty"`
}

// RemoveReviewRequest is the Super Admin moderation body.
type RemoveReviewRequest struct {
	Reason string `json:"reason"`
}

// ReviewList is a paginated vendor/admin review response.
type ReviewList struct {
	Reviews []Review `json:"reviews"`
	Cursor  string   `json:"cursor,omitempty"`
}

// VendorReviewSummary accompanies a vendor review list.
type VendorReviewSummary struct {
	ReviewCount   int     `json:"review_count"`
	AverageRating float64 `json:"average_rating"`
}

// MaxReviewTextLength keeps stored review text bounded.
const MaxReviewTextLength = 1000
