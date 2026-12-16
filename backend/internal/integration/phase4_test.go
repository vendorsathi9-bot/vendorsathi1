package integration_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	cartrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/cart/repository"
	cartservice "github.com/vendorsaathi/vendorsaathi/backend/internal/cart/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/config"
	customerrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/customer/repository"
	customerservice "github.com/vendorsaathi/vendorsaathi/backend/internal/customer/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/handlers"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/middleware"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/router"
	identityrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/identity/repository"
	identityservice "github.com/vendorsaathi/vendorsaathi/backend/internal/identity/service"
	inventoryrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/repository"
	inventoryservice "github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/migrations"
	onboardingrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/repository"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
	onboardingstorage "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/storage"
	ordersrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/repository"
	ordersservice "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/service"
	paymentsrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/payments/repository"
	paymentsservice "github.com/vendorsaathi/vendorsaathi/backend/internal/payments/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/platform/postgres"
	udhaardomain "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/domain"
	udhaarrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/repository"
	udhaarservice "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/service"
)

type phase4Env struct {
	t      *testing.T
	client func(token, method, path, body string, headers map[string]string) (int, map[string]any)
}

type p4Client struct {
	h     http.Handler
	token string
	t     *testing.T
}

func (c p4Client) expect(method, path, body string, headers map[string]string, want int) map[string]any {
	c.t.Helper()
	req := newJSONRequest(c.t, method, path, body)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := newRecorder()
	c.h.ServeHTTP(rec, req)
	var payload map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &payload)
	if rec.Code != want {
		c.t.Fatalf("%s %s: status=%d want=%d body=%s", method, path, rec.Code, want, rec.Body.String())
	}
	return payload
}

func TestPhase4OrderLifecycleAndUdhaar(t *testing.T) {
	dsn := os.Getenv("PHASE4_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("PHASE4_TEST_DATABASE_URL not configured")
	}
	db, err := postgres.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var tables int
	if err := db.QueryRow(`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE'`).Scan(&tables); err != nil {
		t.Fatal(err)
	}
	if tables != 0 {
		t.Fatalf("test database must be empty, found %d tables", tables)
	}
	ctx := context.Background()
	if _, err := migrations.Up(ctx, db); err != nil {
		t.Fatal(err)
	}

	adminID := insertID(t, db, `INSERT INTO users(name,email,status,password_hash) VALUES ('Admin','phase4-admin@example.test','active','test-hash') RETURNING id`)
	customerID := insertID(t, db, `INSERT INTO users(name,email,status,password_hash) VALUES ('Customer','phase4-customer@example.test','active','test-hash') RETURNING id`)
	vendorUserID := insertID(t, db, `INSERT INTO users(name,email,status,password_hash) VALUES ('Vendor','phase4-vendor@example.test','active','test-hash') RETURNING id`)
	otherVendorUserID := insertID(t, db, `INSERT INTO users(name,email,status,password_hash) VALUES ('Other','phase4-other@example.test','active','test-hash') RETURNING id`)
	for userID, code := range map[string]string{
		adminID: "super_admin", customerID: "customer", vendorUserID: "vendor", otherVendorUserID: "vendor",
	} {
		if _, err := db.Exec(`INSERT INTO user_roles(user_id, role_id) SELECT $1, id FROM roles WHERE code = $2`, userID, code); err != nil {
			t.Fatal(err)
		}
	}
	vendorID := insertID(t, db, `INSERT INTO vendors(owner_user_id,business_name,owner_name,phone,email,business_address,latitude,longitude,approval_status,online_status,delivery_enabled,pickup_enabled)
		VALUES ($1,'Phase4 Shop','Vendor','9876543210','phase4-shop@example.test','Street',12.1,77.1,'approved','online',true,true) RETURNING id`, vendorUserID)
	otherVendorID := insertID(t, db, `INSERT INTO vendors(owner_user_id,business_name,owner_name,phone,email,business_address,latitude,longitude,approval_status,online_status,delivery_enabled,pickup_enabled)
		VALUES ($1,'Other Shop','Other','9876543211','phase4-other-shop@example.test','Street',12.1,77.1,'approved','online',true,true) RETURNING id`, otherVendorUserID)
	categoryID := insertID(t, db, `INSERT INTO categories(name,slug,created_by) VALUES ('Food','phase4-food',$1) RETURNING id`, adminID)
	productID := insertID(t, db, `INSERT INTO products(vendor_id,category_id,name,base_price,stock_quantity,image_key) VALUES ($1,$2,'Rice',10.00,5,'supplied/product/rice.webp') RETURNING id`, vendorID, categoryID)

	cfg := config.Config{DatabaseURL: dsn}
	identityRepo := identityrepo.NewPostgres(db)
	tm := identityservice.NewTokenManager("phase4-integration-secret-1234567890", 30*time.Minute)
	identitySvc := identityservice.New(identityRepo, tm, audit.Logger{DB: db}, 24*time.Hour)
	onboardingSvc := onboardingservice.New(onboardingrepo.NewPostgres(db), onboardingstorage.Disabled{}, audit.Logger{DB: db})
	customerSvc := customerservice.New(customerrepo.NewPostgresRepository(db), audit.Logger{DB: db})
	cartSvc := cartservice.New(cartrepo.NewPostgresRepository(db).WithRouting(fixedRoute{metres: 2000}), audit.Logger{DB: db})
	inventorySvc := inventoryservice.New(inventoryrepo.NewPostgres(db), audit.Logger{DB: db})
	udhaarSvc := udhaarservice.New(udhaarrepo.NewPostgresRepository(db), audit.Logger{DB: db})
	ordersRepo := ordersrepo.NewPostgresRepository(db)
	ordersSvc := ordersservice.New(ordersRepo, cartSvc, customerSvc, onboardingSvc, inventorySvc, udhaarSvc, audit.Logger{DB: db})
	paymentsSvc := paymentsservice.New(paymentsrepo.NewPostgresRepository(db), ordersRepo, ordersSvc, &cfg, audit.Logger{DB: db})

	h := router.New(router.Deps{
		Auth:            &handlers.AuthHandler{Svc: identitySvc, AppEnv: "test", RefreshTTL: 24 * time.Hour},
		Admin:           &handlers.AdminHandler{Svc: identitySvc},
		Onboarding:      &handlers.OnboardingHandler{Svc: onboardingSvc},
		VendorOps:       &handlers.VendorOperationsHandler{Svc: onboardingSvc},
		AdminOnboarding: &handlers.AdminOnboardingHandler{Svc: onboardingSvc},
		Customer:        &handlers.CustomerHandler{CustomerSvc: customerSvc, CartSvc: cartSvc},
		Orders:          &handlers.OrderHandler{Svc: ordersSvc},
		Payments:        &handlers.PaymentHandler{Svc: paymentsSvc, OrderSvc: ordersSvc},
		Udhaar:          &handlers.UdhaarHandler{Svc: udhaarSvc, Onboarding: onboardingSvc},
		Health:          &handlers.HealthHandler{DB: db},
		AuthMW:          middleware.AuthDeps{Tokens: tm, Users: identityRepo},
		RateLimit:       func(string) bool { return true },
	})

	token := func(userID string, roles []string) string {
		tok, _, err := tm.IssueAccessToken(userID, roles, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	customer := p4Client{t: t, h: h, token: token(customerID, []string{"customer"})}
	vendor := p4Client{t: t, h: h, token: token(vendorUserID, []string{"vendor"})}
	otherVendor := p4Client{t: t, h: h, token: token(otherVendorUserID, []string{"vendor"})}
	_ = otherVendorID

	// Order creation requires an idempotency key.
	customer.expect(http.MethodPost, "/api/v1/orders", `{"items":[{"product_id":"`+productID+`","quantity":2}],"fulfilment_type":"pickup","payment_method":"cash"}`, nil, http.StatusBadRequest)

	orderBody := `{"items":[{"product_id":"` + productID + `","quantity":2}],"fulfilment_type":"pickup","payment_method":"cash"}`
	idem := map[string]string{"Idempotency-Key": "phase4-order-1"}
	first := customer.expect(http.MethodPost, "/api/v1/orders", orderBody, idem, http.StatusCreated)
	orderID := first["data"].(map[string]any)["order"].(map[string]any)["id"].(string)
	second := customer.expect(http.MethodPost, "/api/v1/orders", orderBody, idem, http.StatusCreated)
	secondID := second["data"].(map[string]any)["order"].(map[string]any)["id"].(string)
	if orderID != secondID {
		t.Fatalf("idempotent create returned %s and %s", orderID, secondID)
	}
	var orderCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&orderCount); err != nil || orderCount != 1 {
		t.Fatalf("order count=%d err=%v", orderCount, err)
	}

	// Vendor isolation and role enforcement.
	otherVendor.expect(http.MethodPost, "/api/v1/vendor/orders/"+orderID+"/accept", "", nil, http.StatusForbidden)
	customer.expect(http.MethodPost, "/api/v1/vendor/orders/"+orderID+"/accept", "", nil, http.StatusForbidden)
	otherVendor.expect(http.MethodGet, "/api/v1/vendor/orders", "", nil, http.StatusOK)

	// Accept reserves stock; prepare, ready, picked up consumes it.
	vendor.expect(http.MethodPost, "/api/v1/vendor/orders/"+orderID+"/accept", "", nil, http.StatusOK)
	var reserved, stock int
	if err := db.QueryRow(`SELECT reserved_quantity, stock_quantity FROM products WHERE id=$1`, productID).Scan(&reserved, &stock); err != nil || reserved != 2 || stock != 5 {
		t.Fatalf("after accept reserved=%d stock=%d err=%v", reserved, stock, err)
	}
	vendor.expect(http.MethodPost, "/api/v1/vendor/orders/"+orderID+"/start-preparation", "", nil, http.StatusOK)
	vendor.expect(http.MethodPost, "/api/v1/vendor/orders/"+orderID+"/ready", "", nil, http.StatusOK)
	vendor.expect(http.MethodPost, "/api/v1/vendor/orders/"+orderID+"/picked-up", "", nil, http.StatusOK)
	if err := db.QueryRow(`SELECT reserved_quantity, stock_quantity FROM products WHERE id=$1`, productID).Scan(&reserved, &stock); err != nil || reserved != 0 || stock != 3 {
		t.Fatalf("after pickup reserved=%d stock=%d err=%v", reserved, stock, err)
	}
	// Cash can only be confirmed after handover and is idempotent.
	vendor.expect(http.MethodPost, "/api/v1/vendor/orders/"+orderID+"/cash", "", nil, http.StatusOK)
	vendor.expect(http.MethodPost, "/api/v1/vendor/orders/"+orderID+"/cash", "", nil, http.StatusOK)
	vendor.expect(http.MethodPost, "/api/v1/vendor/orders/"+orderID+"/accept", "", nil, http.StatusConflict)

	// UPI payment creation fails closed without Razorpay configuration and
	// writes no payment row.
	upiBody := `{"items":[{"product_id":"` + productID + `","quantity":1}],"fulfilment_type":"pickup","payment_method":"upi"}`
	upi := customer.expect(http.MethodPost, "/api/v1/orders", upiBody, map[string]string{"Idempotency-Key": "phase4-upi-1"}, http.StatusCreated)
	upiOrderID := upi["data"].(map[string]any)["order"].(map[string]any)["id"].(string)
	vendor.expect(http.MethodPost, "/api/v1/vendor/orders/"+upiOrderID+"/accept", "", nil, http.StatusOK)
	customer.expect(http.MethodPost, "/api/v1/orders/"+upiOrderID+"/payments/razorpay", "", nil, http.StatusServiceUnavailable)
	var paymentCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM payments WHERE order_id=$1`, upiOrderID).Scan(&paymentCount); err != nil || paymentCount != 0 {
		t.Fatalf("payment rows=%d err=%v", paymentCount, err)
	}

	// Vendor response timeout transitions a placed order to timed_out.
	timeoutBody := `{"items":[{"product_id":"` + productID + `","quantity":1}],"fulfilment_type":"pickup","payment_method":"cash"}`
	timeoutOrder := customer.expect(http.MethodPost, "/api/v1/orders", timeoutBody, map[string]string{"Idempotency-Key": "phase4-timeout-1"}, http.StatusCreated)
	timeoutID := timeoutOrder["data"].(map[string]any)["order"].(map[string]any)["id"].(string)
	if _, err := db.Exec(`UPDATE orders SET vendor_response_expires_at = NOW() - interval '5 minutes' WHERE id=$1`, timeoutID); err != nil {
		t.Fatal(err)
	}
	if n, err := ordersSvc.ExpireUnansweredOrders(ctx); err != nil || n != 1 {
		t.Fatalf("expired=%d err=%v", n, err)
	}
	vendor.expect(http.MethodPost, "/api/v1/vendor/orders/"+timeoutID+"/accept", "", nil, http.StatusConflict)

	// Udhaar: approve, charge, then repay idempotently.
	vendor.expect(http.MethodPost, "/api/v1/vendor/udhaar/customers/"+customerID+"/approve", `{"credit_limit":"500.00"}`, nil, http.StatusOK)
	if err := udhaarSvc.PostOrderCredit(ctx, vendorID, customerID, orderID, udhaardomain.NewMoney(10000), "phase4-udhaar-charge-1"); err != nil {
		t.Fatal(err)
	}
	repay := `{"amount":"40.00","method":"cash"}`
	r1 := vendor.expect(http.MethodPost, "/api/v1/vendor/udhaar/customers/"+customerID+"/repayments", repay, map[string]string{"Idempotency-Key": "phase4-repay-1"}, http.StatusCreated)
	r2 := vendor.expect(http.MethodPost, "/api/v1/vendor/udhaar/customers/"+customerID+"/repayments", repay, map[string]string{"Idempotency-Key": "phase4-repay-1"}, http.StatusCreated)
	tx1 := r1["data"].(map[string]any)["transaction"].(map[string]any)["id"]
	tx2 := r2["data"].(map[string]any)["transaction"].(map[string]any)["id"]
	if tx1 != tx2 {
		t.Fatalf("duplicate repayment created %v and %v", tx1, tx2)
	}
	var outstanding int64
	if err := db.QueryRow(`SELECT (outstanding_balance*100)::bigint FROM vendor_customer_credit WHERE vendor_id=$1 AND customer_user_id=$2`, vendorID, customerID).Scan(&outstanding); err != nil || outstanding != 6000 {
		t.Fatalf("outstanding=%d err=%v want=6000", outstanding, err)
	}

	// Webhook fail-closed: no configured secret means 503 and no processing.
	if err := paymentsSvc.ProcessRazorpayWebhook(ctx, "evt-1", "payment.captured", []byte(`{}`), "bad"); err == nil {
		t.Fatal("webhook without configured secret must fail")
	}

	// With a secret, invalid signatures are rejected; valid signatures are
	// accepted but a missing payment cannot be marked paid.
	signedCfg := config.Config{RazorpayKeyID: "rzp_test", RazorpayKeySecret: "secret", RazorpayWebhookSecret: "whsec", RazorpayMode: "test"}
	signed := paymentsservice.New(paymentsrepo.NewPostgresRepository(db), ordersRepo, ordersSvc, &signedCfg, audit.Logger{DB: db})
	payload := []byte(`{"payload":{"payment":{"id":"pay_x","order_id":"order_x","amount":100,"currency":"INR"}}}`)
	if err := signed.ProcessRazorpayWebhook(ctx, "evt-bad", "payment.captured", payload, "deadbeef"); err == nil {
		t.Fatal("invalid webhook signature must fail")
	}
	mac := hmac.New(sha256.New, []byte("whsec"))
	mac.Write(payload)
	sig := hex.EncodeToString(mac.Sum(nil))
	if err := signed.ProcessRazorpayWebhook(ctx, "evt-good", "payment.captured", payload, sig); err == nil {
		t.Fatal("known payment not found must fail rather than mark paid")
	}
	var failed int
	if err := db.QueryRow(`SELECT COUNT(*) FROM payment_webhook_events WHERE processing_status='failed'`).Scan(&failed); err != nil || failed != 2 {
		t.Fatalf("failed webhook events=%d err=%v", failed, err)
	}

	// Duplicate webhook delivery is idempotent: one event row, one paid order.
	var upiTotal int64
	if err := db.QueryRow(`SELECT (total*100)::bigint FROM orders WHERE id=$1`, upiOrderID).Scan(&upiTotal); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO payments (id, order_id, method, provider, provider_order_reference, amount, currency, status, expires_at)
		VALUES (gen_random_uuid(), $1, 'upi', 'razorpay', 'order_phase4_capture', ($2::numeric/100), 'INR', 'pending', NOW() + interval '10 minutes')`, upiOrderID, upiTotal); err != nil {
		t.Fatal(err)
	}
	capPayload := []byte(`{"payload":{"payment":{"id":"pay_capture","order_id":"order_phase4_capture","amount":` + itoa(upiTotal) + `,"currency":"INR"}}}`)
	mac2 := hmac.New(sha256.New, []byte("whsec"))
	mac2.Write(capPayload)
	capSig := hex.EncodeToString(mac2.Sum(nil))
	if err := signed.ProcessRazorpayWebhook(ctx, "evt-dup", "payment.captured", capPayload, capSig); err != nil {
		t.Fatalf("first capture: %v", err)
	}
	if err := signed.ProcessRazorpayWebhook(ctx, "evt-dup", "payment.captured", capPayload, capSig); err != nil {
		t.Fatalf("duplicate capture must be a no-op: %v", err)
	}
	var payStatus, orderPay string
	var events int
	if err := db.QueryRow(`SELECT status FROM payments WHERE provider_order_reference='order_phase4_capture'`).Scan(&payStatus); err != nil || payStatus != "paid" {
		t.Fatalf("payment status=%q err=%v", payStatus, err)
	}
	if err := db.QueryRow(`SELECT payment_status FROM orders WHERE id=$1`, upiOrderID).Scan(&orderPay); err != nil || orderPay != "paid" {
		t.Fatalf("order payment status=%q err=%v", orderPay, err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM payment_webhook_events WHERE provider_event_id='evt-dup'`).Scan(&events); err != nil || events != 1 {
		t.Fatalf("webhook event rows=%d err=%v", events, err)
	}

	// A signed payload whose amount differs from the stored payment is rejected.
	mismatch := []byte(`{"payload":{"payment":{"id":"pay_capture","order_id":"order_phase4_capture","amount":1,"currency":"INR"}}}`)
	mac3 := hmac.New(sha256.New, []byte("whsec"))
	mac3.Write(mismatch)
	if err := signed.ProcessRazorpayWebhook(ctx, "evt-mismatch", "payment.captured", mismatch, hex.EncodeToString(mac3.Sum(nil))); err == nil {
		t.Fatal("amount mismatch webhook must fail")
	}
}

func itoa(v int64) string {
	return strconv.FormatInt(v, 10)
}

func newJSONRequest(t *testing.T, method, path, body string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader([]byte(body)))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

func newRecorder() *httptest.ResponseRecorder { return httptest.NewRecorder() }
