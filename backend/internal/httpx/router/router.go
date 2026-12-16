package router

import (
	"net/http"
	"sort"
	"strings"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/handlers"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/middleware"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/domain"
)

type Deps struct {
	Auth            *handlers.AuthHandler
	Admin           *handlers.AdminHandler
	Onboarding      *handlers.OnboardingHandler
	VendorOps       *handlers.VendorOperationsHandler
	Catalogue       *handlers.CatalogueHandler
	AdminOnboarding *handlers.AdminOnboardingHandler
	Customer        *handlers.CustomerHandler
	Orders          *handlers.OrderHandler
	Payments        *handlers.PaymentHandler
	Udhaar          *handlers.UdhaarHandler
	Reviews         *handlers.ReviewHandler
	Reports         *handlers.ReportHandler
	Weather         *handlers.WeatherHandler
	UdhaarOnline    *handlers.UdhaarOnlineHandler
	AgentOps        *handlers.AgentOpsHandler
	Dispatch        *handlers.DispatchHandler
	Assistant       *handlers.AssistantHandler
	Health          *handlers.HealthHandler
	AuthMW          middleware.AuthDeps
	RateLimit       func(key string) bool
}

func New(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", method(http.MethodGet, d.Health.Health))
	mux.HandleFunc("/ready", method(http.MethodGet, d.Health.Ready))

	mux.HandleFunc("/api/v1/auth/register", method(http.MethodPost, rateLimited(d, "register", d.Auth.Register)))
	mux.HandleFunc("/api/v1/auth/login", method(http.MethodPost, rateLimited(d, "login", d.Auth.Login)))
	mux.HandleFunc("/api/v1/auth/refresh", method(http.MethodPost, rateLimited(d, "refresh", d.Auth.Refresh)))
	mux.HandleFunc("/api/v1/auth/logout", method(http.MethodPost, d.Auth.Logout))
	mux.HandleFunc("/api/v1/auth/me", method(http.MethodGet, wrapAuth(d.AuthMW, d.Auth.Me)))
	mux.HandleFunc("/api/v1/auth/email/verify", method(http.MethodPost, rateLimited(d, "email_verify", d.Auth.VerifyEmail)))
	mux.HandleFunc("/api/v1/auth/email/resend-verification", method(http.MethodPost, rateLimited(d, "email_resend", d.Auth.ResendVerification)))
	mux.HandleFunc("/api/v1/auth/password/forgot", method(http.MethodPost, rateLimited(d, "password_forgot", d.Auth.ForgotPassword)))
	mux.HandleFunc("/api/v1/auth/password/reset", method(http.MethodPost, rateLimited(d, "password_reset", d.Auth.ResetPassword)))

	adminOnly := func(h http.HandlerFunc) http.HandlerFunc {
		return wrapAuthRole(d.AuthMW, domain.RoleSuperAdmin, h)
	}
	customerOnly := func(h http.HandlerFunc) http.HandlerFunc {
		return wrapAuthRole(d.AuthMW, domain.RoleCustomer, h)
	}
	vendorOnly := func(h http.HandlerFunc) http.HandlerFunc {
		return wrapAuthRole(d.AuthMW, domain.RoleVendor, h)
	}
	agentOnly := func(h http.HandlerFunc) http.HandlerFunc {
		return wrapAuthRole(d.AuthMW, domain.RoleDeliveryAgent, h)
	}
	adminOverview := wrapAuthRole(d.AuthMW, domain.RoleSuperAdmin, d.Admin.Overview)
	mux.HandleFunc("/api/v1/admin/overview", method(http.MethodGet, adminOverview))
	mux.HandleFunc("/api/v1/admin/products", method(http.MethodGet, adminOnly(d.Admin.ListProducts)))
	mux.HandleFunc("/api/v1/admin/products/{id}/remove", method(http.MethodPost, adminOnly(d.Admin.RemoveProduct)))
	mux.HandleFunc("/api/v1/admin/customers", method(http.MethodGet, adminOnly(d.Admin.ListCustomers)))
	mux.HandleFunc("/api/v1/admin/customers/{id}/status", method(http.MethodPatch, adminOnly(d.Admin.SetCustomerStatus)))
	mux.HandleFunc("/api/v1/admin/orders", method(http.MethodGet, adminOnly(d.Admin.ListOrders)))
	mux.HandleFunc("/api/v1/admin/orders/{id}", method(http.MethodGet, adminOnly(d.Admin.OrderDetail)))
	mux.HandleFunc("/api/v1/admin/orders/{id}/cancel", method(http.MethodPost, adminOnly(d.Admin.CancelPlacedOrder)))
	mux.HandleFunc("/api/v1/admin/reports/overview", method(http.MethodGet, adminOnly(d.Admin.PlatformReport)))
	mux.HandleFunc("/api/v1/admin/finance/reconciliation", method(http.MethodGet, adminOnly(d.Admin.Reconciliation)))
	mux.HandleFunc("/api/v1/admin/refundable-payments", method(http.MethodGet, adminOnly(d.Admin.RefundablePayments)))
	mux.HandleFunc("/api/v1/admin/refunds", methods(map[string]http.HandlerFunc{http.MethodGet: adminOnly(d.Admin.ListRefunds), http.MethodPost: adminOnly(d.Admin.RequestRefund)}))
	mux.HandleFunc("/api/v1/admin/audit-logs", method(http.MethodGet, adminOnly(d.Admin.ListAudit)))
	mux.HandleFunc("/api/v1/admin/settings/commission", methods(map[string]http.HandlerFunc{http.MethodGet: adminOnly(d.Admin.GetCommission), http.MethodPatch: adminOnly(d.Admin.SetCommission)}))

	// Applicant-owned onboarding routes. Ownership is resolved from the
	// authenticated principal, never from a client-supplied user ID.
	mux.HandleFunc("/api/v1/vendor/applications", method(http.MethodPost, wrapAuth(d.AuthMW, d.Onboarding.SubmitVendorApplication)))
	mux.HandleFunc("/api/v1/vendor/application", method(http.MethodGet, wrapAuth(d.AuthMW, d.Onboarding.GetVendorApplication)))
	mux.HandleFunc("/api/v1/vendor/profile", methods(map[string]http.HandlerFunc{
		http.MethodGet:   vendorOnly(d.VendorOps.GetProfile),
		http.MethodPatch: vendorOnly(d.VendorOps.UpdateProfile),
	}))
	mux.HandleFunc("/api/v1/vendor/availability", method(http.MethodPatch, vendorOnly(d.VendorOps.SetAvailability)))
	mux.HandleFunc("/api/v1/vendor/fulfilment", method(http.MethodPatch, vendorOnly(d.VendorOps.SetFulfilment)))

	// Catalogue: public discovery, vendor-owned management, and Super Admin
	// category administration. Ownership checks remain in the Go service.
	mux.HandleFunc("/api/v1/categories", method(http.MethodGet, d.Catalogue.ListCategories))
	mux.HandleFunc("/api/v1/vendors/{vendor_id}/products", method(http.MethodGet, d.Catalogue.BrowseVendorProducts))
	mux.HandleFunc("/api/v1/products/{id}", method(http.MethodGet, d.Catalogue.ProductDetail))
	mux.HandleFunc("/api/v1/vendor/products", methods(map[string]http.HandlerFunc{
		http.MethodGet:  vendorOnly(d.Catalogue.ListVendorProducts),
		http.MethodPost: vendorOnly(d.Catalogue.CreateVendorProduct),
	}))
	mux.HandleFunc("/api/v1/vendor/products/image-upload", method(http.MethodPost, vendorOnly(d.Catalogue.UploadProductImage)))
	mux.HandleFunc("/api/v1/vendor/products/{id}", methods(map[string]http.HandlerFunc{
		http.MethodGet:    vendorOnly(d.Catalogue.GetVendorProduct),
		http.MethodPatch:  vendorOnly(d.Catalogue.UpdateVendorProduct),
		http.MethodDelete: vendorOnly(d.Catalogue.SoftDeleteVendorProduct),
	}))
	mux.HandleFunc("/api/v1/vendor/products/{id}/availability", method(http.MethodPatch, vendorOnly(d.Catalogue.SetVendorProductAvailability)))
	mux.HandleFunc("/api/v1/vendor/products/{id}/stock", method(http.MethodPatch, vendorOnly(d.Catalogue.SetVendorProductStock)))
	mux.HandleFunc("/api/v1/vendor/products/{id}/variants", method(http.MethodPost, vendorOnly(d.Catalogue.AddVendorVariant)))
	mux.HandleFunc("/api/v1/vendor/products/{id}/variants/{variant_id}", methods(map[string]http.HandlerFunc{
		http.MethodPatch:  vendorOnly(d.Catalogue.UpdateVendorVariant),
		http.MethodDelete: vendorOnly(d.Catalogue.DisableVendorVariant),
	}))
	mux.HandleFunc("/api/v1/admin/categories", methods(map[string]http.HandlerFunc{
		http.MethodGet:  adminOnly(d.Catalogue.AdminListCategories),
		http.MethodPost: adminOnly(d.Catalogue.AdminCreateCategory),
	}))
	mux.HandleFunc("/api/v1/admin/categories/{id}", methods(map[string]http.HandlerFunc{
		http.MethodPatch:  adminOnly(d.Catalogue.AdminUpdateCategory),
		http.MethodDelete: adminOnly(d.Catalogue.AdminDeactivateCategory),
	}))

	mux.HandleFunc("/api/v1/agent/application/licence-upload", method(http.MethodPost, wrapAuth(d.AuthMW, d.Onboarding.UploadAgentLicence)))
	mux.HandleFunc("/api/v1/agent/applications", method(http.MethodPost, wrapAuth(d.AuthMW, d.Onboarding.SubmitAgentApplication)))
	mux.HandleFunc("/api/v1/agent/application", method(http.MethodGet, wrapAuth(d.AuthMW, d.Onboarding.GetAgentApplication)))
	mux.HandleFunc("/api/v1/agent/availability", methods(map[string]http.HandlerFunc{
		http.MethodGet:   agentOnly(d.AgentOps.GetAvailability),
		http.MethodPatch: agentOnly(d.AgentOps.SetAvailability),
	}))
	mux.HandleFunc("/api/v1/agent/delivery-requests", method(http.MethodGet, agentOnly(d.Dispatch.List)))
	mux.HandleFunc("/api/v1/agent/delivery-requests/{id}/accept", method(http.MethodPost, agentOnly(d.Dispatch.Accept)))
	mux.HandleFunc("/api/v1/agent/delivery-requests/{id}/decline", method(http.MethodPost, agentOnly(d.Dispatch.Decline)))
	mux.HandleFunc("/api/v1/agent/deliveries", method(http.MethodGet, agentOnly(d.Dispatch.Deliveries)))
	mux.HandleFunc("/api/v1/agent/deliveries/{id}", method(http.MethodGet, agentOnly(d.Dispatch.DeliveryDetail)))
	for _, action := range []string{"cancel", "picked-up", "delivered", "failed"} {
		mux.HandleFunc("/api/v1/agent/deliveries/{id}/"+action, method(http.MethodPost, agentOnly(d.Dispatch.Transition)))
	}
	mux.HandleFunc("/api/v1/agent/location", method(http.MethodPut, agentOnly(d.Dispatch.Location)))
	mux.HandleFunc("/api/v1/agent/earnings", method(http.MethodGet, agentOnly(d.Dispatch.AgentEarnings)))
	mux.HandleFunc("/api/v1/agent/deliveries/{id}/cash-handover", method(http.MethodPost, agentOnly(d.Dispatch.RecordCashHandover)))
	mux.HandleFunc("/api/v1/vendor/cash-handovers", method(http.MethodGet, vendorOnly(d.Dispatch.VendorCashHandovers)))
	mux.HandleFunc("/api/v1/vendor/cash-handovers/{id}/confirm", method(http.MethodPost, vendorOnly(d.Dispatch.ConfirmCashHandover)))
	mux.HandleFunc("/api/v1/admin/cash-handovers", method(http.MethodGet, adminOnly(d.Dispatch.AdminCashHandovers)))
	mux.HandleFunc("/api/v1/admin/delivery-requests/escalated", method(http.MethodGet, adminOnly(d.Dispatch.Escalated)))
	mux.HandleFunc("/api/v1/admin/delivery-requests/{id}/reoffer", method(http.MethodPost, adminOnly(d.Dispatch.Reoffer)))
	mux.HandleFunc("/api/v1/admin/payout-batches", methods(map[string]http.HandlerFunc{http.MethodGet: adminOnly(d.Dispatch.ListPayouts), http.MethodPost: adminOnly(d.Dispatch.CreatePayout)}))
	mux.HandleFunc("/api/v1/admin/payout-batches/{id}", method(http.MethodGet, adminOnly(d.Dispatch.PayoutDetail)))
	for _, action := range []string{"review", "approve", "record", "cancel"} {
		mux.HandleFunc("/api/v1/admin/payout-batches/{id}/"+action, method(http.MethodPost, adminOnly(d.Dispatch.AdvancePayout)))
	}
	mux.HandleFunc("/api/v1/admin/settings/agent-capacity", methods(map[string]http.HandlerFunc{
		http.MethodGet: adminOnly(d.AgentOps.GetCapacity),
		http.MethodPut: adminOnly(d.AgentOps.SetCapacity),
	}))
	mux.HandleFunc("/api/v1/admin/settings/agent-earnings", methods(map[string]http.HandlerFunc{
		http.MethodGet: adminOnly(d.AgentOps.GetEarningRates),
		http.MethodPut: adminOnly(d.AgentOps.SetEarningRates),
	}))

	mux.HandleFunc("/api/v1/admin/vendors", method(http.MethodGet, adminOnly(d.AdminOnboarding.ListVendors)))
	mux.HandleFunc("/api/v1/admin/vendors/{id}", method(http.MethodGet, adminOnly(d.AdminOnboarding.VendorDetail)))
	mux.HandleFunc("/api/v1/admin/vendors/{id}/approve", method(http.MethodPost, adminOnly(d.AdminOnboarding.VendorApprove)))
	mux.HandleFunc("/api/v1/admin/vendors/{id}/reject", method(http.MethodPost, adminOnly(d.AdminOnboarding.VendorReject)))
	mux.HandleFunc("/api/v1/admin/vendors/{id}/suspend", method(http.MethodPost, adminOnly(d.AdminOnboarding.VendorSuspend)))
	mux.HandleFunc("/api/v1/admin/vendors/{id}/reactivate", method(http.MethodPost, adminOnly(d.AdminOnboarding.VendorReactivate)))
	mux.HandleFunc("/api/v1/admin/agents", method(http.MethodGet, adminOnly(d.AdminOnboarding.ListAgents)))
	mux.HandleFunc("/api/v1/admin/agents/{id}", method(http.MethodGet, adminOnly(d.AdminOnboarding.AgentDetail)))
	mux.HandleFunc("/api/v1/admin/agents/{id}/summary", method(http.MethodGet, adminOnly(d.Admin.AgentSummary)))
	mux.HandleFunc("/api/v1/admin/agents/{id}/approve", method(http.MethodPost, adminOnly(d.AdminOnboarding.AgentApprove)))
	mux.HandleFunc("/api/v1/admin/agents/{id}/reject", method(http.MethodPost, adminOnly(d.AdminOnboarding.AgentReject)))
	mux.HandleFunc("/api/v1/admin/agents/{id}/suspend", method(http.MethodPost, adminOnly(d.AdminOnboarding.AgentSuspend)))
	mux.HandleFunc("/api/v1/admin/agents/{id}/reactivate", method(http.MethodPost, adminOnly(d.AdminOnboarding.AgentReactivate)))

	// Customer address and serviceability
	mux.HandleFunc("/api/v1/customer/profile", method(http.MethodPut, customerOnly(d.Customer.UpdateProfile)))
	customerAuth := customerOnly(d.Customer.GetAddress)
	mux.HandleFunc("/api/v1/customer/address", methods(map[string]http.HandlerFunc{
		http.MethodGet:    customerAuth,
		http.MethodPut:    customerOnly(d.Customer.UpsertAddress),
		http.MethodDelete: customerOnly(d.Customer.DeleteAddress),
	}))
	mux.HandleFunc("/api/v1/serviceability/pincodes/{pincode}", method(http.MethodGet, d.Customer.CheckServiceability))

	// Admin service pincodes
	mux.HandleFunc("/api/v1/admin/service-pincodes", methods(map[string]http.HandlerFunc{
		http.MethodGet:  adminOnly(d.Customer.AdminListServicePincodes),
		http.MethodPost: adminOnly(d.Customer.AdminCreateServicePincode),
	}))
	mux.HandleFunc("/api/v1/admin/service-pincodes/{id}", methods(map[string]http.HandlerFunc{
		http.MethodGet:    adminOnly(d.Customer.AdminGetServicePincode),
		http.MethodPatch:  adminOnly(d.Customer.AdminUpdateServicePincode),
		http.MethodDelete: adminOnly(d.Customer.AdminDeleteServicePincode),
	}))
	mux.HandleFunc("/api/v1/admin/delivery-rate", methods(map[string]http.HandlerFunc{
		http.MethodGet: adminOnly(d.Customer.AdminGetDeliveryRate),
		http.MethodPut: adminOnly(d.Customer.AdminSetDeliveryRate),
	}))

	// Discovery endpoints (public/customer)
	mux.HandleFunc("/api/v1/discovery/vendors", method(http.MethodGet, d.Customer.DiscoverVendors))
	mux.HandleFunc("/api/v1/discovery/products", method(http.MethodGet, d.Customer.DiscoverProducts))
	mux.HandleFunc("/api/v1/discovery/vendors/{id}/products", method(http.MethodGet, d.Customer.GetVendorProducts))

	// Cart endpoints
	mux.HandleFunc("/api/v1/cart/validate", method(http.MethodPost, customerOnly(d.Customer.ValidateCart)))
	mux.HandleFunc("/api/v1/cart/quote", method(http.MethodPost, customerOnly(d.Customer.GetQuote)))

	// Orders: customer lifecycle
	mux.HandleFunc("/api/v1/orders", methods(map[string]http.HandlerFunc{
		http.MethodGet:  customerOnly(d.Orders.ListCustomerOrders),
		http.MethodPost: customerOnly(d.Orders.CreateOrder),
	}))
	mux.HandleFunc("/api/v1/orders/{id}", method(http.MethodGet, customerOnly(d.Orders.GetCustomerOrder)))
	mux.HandleFunc("/api/v1/orders/{id}/cancel", method(http.MethodPost, customerOnly(d.Orders.CancelOrder)))
	mux.HandleFunc("/api/v1/orders/{id}/reviews", methods(map[string]http.HandlerFunc{
		http.MethodGet:  customerOnly(d.Reviews.ListCustomerOrderReviews),
		http.MethodPost: customerOnly(d.Reviews.SubmitCustomerReview),
	}))
	mux.HandleFunc("/api/v1/vendor/reviews", method(http.MethodGet, vendorOnly(d.Reviews.ListVendorReviews)))
	mux.HandleFunc("/api/v1/vendor/reports/overview", method(http.MethodGet, vendorOnly(d.Reports.Overview)))
	mux.HandleFunc("/api/v1/vendor/reports/orders", method(http.MethodGet, vendorOnly(d.Reports.Overview)))
	mux.HandleFunc("/api/v1/vendor/reports/sales", method(http.MethodGet, vendorOnly(d.Reports.Overview)))
	mux.HandleFunc("/api/v1/vendor/reports/products", method(http.MethodGet, vendorOnly(d.Reports.Products)))
	mux.HandleFunc("/api/v1/vendor/reports/udhaar", method(http.MethodGet, vendorOnly(d.Udhaar.GetVendorSummary)))
	mux.HandleFunc("/api/v1/vendor/reports/reviews", method(http.MethodGet, vendorOnly(d.Reviews.ListVendorReviews)))
	mux.HandleFunc("/api/v1/weather/current", method(http.MethodGet, vendorOnly(d.Weather.Current)))
	mux.HandleFunc("/api/v1/weather/hourly", method(http.MethodGet, vendorOnly(d.Weather.Forecast)))
	mux.HandleFunc("/api/v1/weather/daily", method(http.MethodGet, vendorOnly(d.Weather.Forecast)))
	mux.HandleFunc("/api/v1/customer/weather/current", method(http.MethodGet, customerOnly(d.Weather.CustomerWeather)))
	mux.HandleFunc("/api/v1/customer/weather/hourly", method(http.MethodGet, customerOnly(d.Weather.CustomerWeather)))
	mux.HandleFunc("/api/v1/customer/weather/daily", method(http.MethodGet, customerOnly(d.Weather.CustomerWeather)))
	mux.HandleFunc("/api/v1/admin/reviews", method(http.MethodGet, adminOnly(d.Reviews.AdminListReviews)))
	mux.HandleFunc("/api/v1/admin/reviews/{id}/remove", method(http.MethodPost, adminOnly(d.Reviews.AdminRemoveReview)))

	// Assistant
	mux.HandleFunc("/api/v1/assistant/sessions", methods(map[string]http.HandlerFunc{
		http.MethodPost: vendorOnly(d.Assistant.CreateSession),
	}))
	mux.HandleFunc("/api/v1/assistant/sessions/{id}/messages", methods(map[string]http.HandlerFunc{
		http.MethodPost: vendorOnly(d.Assistant.SendMessage),
	}))
	mux.HandleFunc("/api/v1/assistant/actions/{id}/confirm", method(http.MethodPost, vendorOnly(d.Assistant.ConfirmAction)))
	mux.HandleFunc("/api/v1/assistant/status", method(http.MethodGet, vendorOnly(d.Assistant.Status)))

	// Orders: vendor lifecycle. Ownership is resolved from the vendor's user id.
	mux.HandleFunc("/api/v1/vendor/orders", method(http.MethodGet, vendorOnly(d.Orders.ListVendorOrders)))
	mux.HandleFunc("/api/v1/vendor/orders/{id}", method(http.MethodGet, vendorOnly(d.Orders.GetVendorOrder)))
	mux.HandleFunc("/api/v1/vendor/orders/{id}/accept", method(http.MethodPost, vendorOnly(d.Orders.AcceptOrder)))
	mux.HandleFunc("/api/v1/vendor/orders/{id}/reject", method(http.MethodPost, vendorOnly(d.Orders.RejectOrder)))
	mux.HandleFunc("/api/v1/vendor/orders/{id}/start-preparation", method(http.MethodPost, vendorOnly(d.Orders.StartPreparation)))
	mux.HandleFunc("/api/v1/vendor/orders/{id}/ready", method(http.MethodPost, vendorOnly(d.Orders.MarkReady)))
	mux.HandleFunc("/api/v1/vendor/orders/{id}/picked-up", method(http.MethodPost, vendorOnly(d.Orders.MarkPickedUp)))

	// Payments
	mux.HandleFunc("/api/v1/orders/{id}/payments/razorpay", method(http.MethodPost, customerOnly(d.Payments.CreateRazorpayPayment)))
	mux.HandleFunc("/api/v1/orders/{id}/payment", method(http.MethodGet, customerOnly(d.Payments.GetCustomerOrderPayment)))
	mux.HandleFunc("/api/v1/payments/razorpay/verify", method(http.MethodPost, customerOnly(d.Payments.VerifyRazorpayPayment)))
	mux.HandleFunc("/api/v1/webhooks/razorpay", method(http.MethodPost, d.Payments.RazorpayWebhook))
	mux.HandleFunc("/api/v1/vendor/orders/{id}/payment", method(http.MethodGet, vendorOnly(d.Payments.GetVendorOrderPayment)))
	mux.HandleFunc("/api/v1/vendor/orders/{id}/cash", method(http.MethodPost, vendorOnly(d.Payments.RecordCashPayment)))

	// Udhaar
	mux.HandleFunc("/api/v1/customer/udhaar", method(http.MethodGet, customerOnly(d.Udhaar.ListCustomerAccounts)))
	mux.HandleFunc("/api/v1/customer/udhaar/accounts/{account_id}/repayments/razorpay", method(http.MethodPost, customerOnly(d.UdhaarOnline.Create)))
	mux.HandleFunc("/api/v1/customer/udhaar/repayments/razorpay/verify", method(http.MethodPost, customerOnly(d.UdhaarOnline.Verify)))
	mux.HandleFunc("/api/v1/webhooks/razorpay/udhaar", method(http.MethodPost, d.UdhaarOnline.Webhook))
	mux.HandleFunc("/api/v1/vendor/udhaar/customers", method(http.MethodGet, vendorOnly(d.Udhaar.ListVendorAccounts)))
	mux.HandleFunc("/api/v1/vendor/udhaar/summary", method(http.MethodGet, vendorOnly(d.Udhaar.GetVendorSummary)))
	mux.HandleFunc("/api/v1/vendor/udhaar/customers/{customer_id}/approve", method(http.MethodPost, vendorOnly(d.Udhaar.ApproveAccount)))
	mux.HandleFunc("/api/v1/vendor/udhaar/customers/{customer_id}/limit", method(http.MethodPatch, vendorOnly(d.Udhaar.UpdateLimit)))
	mux.HandleFunc("/api/v1/vendor/udhaar/customers/{customer_id}/repayments", method(http.MethodPost, vendorOnly(d.Udhaar.RecordRepayment)))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "Resource not found.", nil, false)
	})
	return mux
}

func method(m string, h http.HandlerFunc) http.HandlerFunc {
	return methods(map[string]http.HandlerFunc{m: h})
}

// methods dispatches multiple HTTP methods on a single ServeMux pattern,
// which Go 1.22+ requires (duplicate patterns are rejected).
func methods(handlers map[string]http.HandlerFunc) http.HandlerFunc {
	allowed := make([]string, 0, len(handlers))
	for m := range handlers {
		allowed = append(allowed, m)
	}
	sort.Strings(allowed)
	return func(w http.ResponseWriter, r *http.Request) {
		h, ok := handlers[r.Method]
		if !ok {
			w.Header().Set("Allow", strings.Join(allowed, ", "))
			response.Error(w, r, http.StatusMethodNotAllowed, "VALIDATION_ERROR", "Method not allowed.", nil, false)
			return
		}
		h(w, r)
	}
}

func wrapAuth(deps middleware.AuthDeps, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		middleware.RequireAuth(deps, http.HandlerFunc(h)).ServeHTTP(w, r)
	}
}

func wrapAuthRole(deps middleware.AuthDeps, role string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		middleware.RequireAuth(deps, middleware.RequireRole(role, http.HandlerFunc(h))).ServeHTTP(w, r)
	}
}

func rateLimited(d Deps, name string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.RateLimit != nil {
			key := name + ":" + r.RemoteAddr
			if !d.RateLimit(key) {
				response.Error(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests.", nil, true)
				return
			}
		}
		h(w, r)
	}
}
