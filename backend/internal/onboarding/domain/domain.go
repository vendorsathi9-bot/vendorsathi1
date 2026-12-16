package domain

import "time"

// Application statuses follow PRD §3.7: Pending Review -> Approved or
// Rejected; an approved application may later be Suspended. Re-submission is
// not defined by the approved PRD and is deliberately not invented here.
const (
	StatusPendingReview = "pending_review"
	StatusApproved      = "approved"
	StatusRejected      = "rejected"
	StatusSuspended     = "suspended"

	DecisionApprove    = "approve"
	DecisionReject     = "reject"
	DecisionSuspend    = "suspend"
	DecisionReactivate = "reactivate"

	PurposeAgentLicence = "agent_licence"

	Online  = "online"
	Offline = "offline"
)

type VendorApplication struct {
	ID              string    `json:"id"`
	OwnerUserID     string    `json:"owner_user_id"`
	BusinessName    string    `json:"business_name"`
	OwnerName       string    `json:"owner_name"`
	Phone           string    `json:"phone"`
	Email           string    `json:"email"`
	BusinessAddress string    `json:"business_address"`
	Latitude        *float64  `json:"latitude"`
	Longitude       *float64  `json:"longitude"`
	ApprovalStatus  string    `json:"approval_status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type VendorApplicationDetail struct {
	VendorApplication
	ApprovedBy      *string    `json:"approved_by"`
	ApprovedAt      *time.Time `json:"approved_at"`
	RejectedAt      *time.Time `json:"rejected_at"`
	RejectionReason *string    `json:"rejection_reason"`
	SuspendedAt     *time.Time `json:"suspended_at"`
	OnlineStatus    string     `json:"online_status"`
	DeliveryEnabled bool       `json:"delivery_enabled"`
	PickupEnabled   bool       `json:"pickup_enabled"`
}

type AgentApplication struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	Name               string    `json:"name"`
	Phone              string    `json:"phone"`
	Address            string    `json:"address"`
	LicenceNumber      string    `json:"licence_number"`
	LicenceDocumentKey string    `json:"licence_document_key"`
	ApprovalStatus     string    `json:"approval_status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type AgentApplicationDetail struct {
	AgentApplication
	ApprovedBy               *string    `json:"approved_by"`
	ApprovedAt               *time.Time `json:"approved_at"`
	RejectedAt               *time.Time `json:"rejected_at"`
	RejectionReason          *string    `json:"rejection_reason"`
	SuspendedAt              *time.Time `json:"suspended_at"`
	AvailabilityStatus       string     `json:"availability_status"`
	ActiveDeliveryCount      int        `json:"active_delivery_count"`
	LicenceDownloadAvailable bool       `json:"licence_download_available"`
}

type VendorApplicationInput struct {
	BusinessName    string
	OwnerName       string
	Phone           string
	Email           string
	BusinessAddress string
	Latitude        *float64
	Longitude       *float64
}

type AgentApplicationInput struct {
	Name               string
	Phone              string
	Address            string
	LicenceNumber      string
	LicenceDocumentKey string
}

type DocumentUpload struct {
	ID          string     `json:"id"`
	OwnerUserID string     `json:"owner_user_id"`
	Purpose     string     `json:"purpose"`
	ObjectKey   string     `json:"object_key"`
	ContentType string     `json:"content_type"`
	ByteSize    int        `json:"byte_size"`
	CreatedAt   time.Time  `json:"created_at"`
	ConsumedAt  *time.Time `json:"consumed_at,omitempty"`
}

type Pagination struct {
	Limit      int     `json:"limit"`
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}

type ListFilter struct {
	Query  string
	Status string
	Limit  int
	Cursor *Cursor
}

type Cursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        string    `json:"id"`
}

// VendorProfile is the authenticated vendor's own profile, including the
// server-derived operating eligibility. Clients must not compute this flag.
type VendorProfile struct {
	ID                string    `json:"id"`
	OwnerUserID       string    `json:"owner_user_id"`
	BusinessName      string    `json:"business_name"`
	OwnerName         string    `json:"owner_name"`
	Phone             string    `json:"phone"`
	Email             string    `json:"email"`
	BusinessAddress   string    `json:"business_address"`
	Latitude          *float64  `json:"latitude"`
	Longitude         *float64  `json:"longitude"`
	ApprovalStatus    string    `json:"approval_status"`
	OnlineStatus      string    `json:"online_status"`
	DeliveryEnabled   bool      `json:"delivery_enabled"`
	PickupEnabled     bool      `json:"pickup_enabled"`
	CanAcceptNewOrder bool      `json:"can_accept_new_orders"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// ProfileUpdate contains only fields the vendor may edit. Owner identity,
// approval status and operational flags are deliberately absent.
type ProfileUpdate struct {
	BusinessName    *string
	OwnerName       *string
	Phone           *string
	Email           *string
	BusinessAddress *string
	Latitude        *float64
	Longitude       *float64
}

// CanAcceptNewOrders is the single server-side rule for new-order eligibility.
// PRD §7.2: Offline vendors remain discoverable but cannot accept new orders,
// and Delivery/Pickup are independent. A vendor with neither mode enabled
// cannot fulfil any order, so eligibility is false (API_SPEC §5.4 checkout
// eligibility). Existing accepted orders are unaffected by this flag.
func CanAcceptNewOrders(approvalStatus, onlineStatus string, deliveryEnabled, pickupEnabled bool) bool {
	return approvalStatus == StatusApproved &&
		onlineStatus == Online &&
		(deliveryEnabled || pickupEnabled)
}
