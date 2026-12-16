package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assets"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	cataloguedomain "github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/domain"
	cataloguerepo "github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/repository"
	catalogueservice "github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/handlers"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/middleware"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/router"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/repository"
	identityservice "github.com/vendorsaathi/vendorsaathi/backend/internal/identity/service"
	inventorydomain "github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/domain"
	inventoryrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/repository"
	inventoryservice "github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/migrations"
	onboardingdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/domain"
	onboardingrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/repository"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
	onboardingstorage "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/storage"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/platform/postgres"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/storageurls"
)

type testClient struct {
	t     *testing.T
	h     http.Handler
	token string
}

func (c testClient) do(method, path, body string) (int, map[string]any) {
	c.t.Helper()
	var reader *bytes.Reader
	if body == "" {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader([]byte(body))
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	var payload map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &payload)
	return w.Code, payload
}

func (c testClient) expect(method, path, body string, want int) map[string]any {
	c.t.Helper()
	code, payload := c.do(method, path, body)
	if code != want {
		c.t.Fatalf("%s %s: status=%d want=%d body=%s", method, path, code, want, wBody(payload))
	}
	return payload
}

func wBody(payload map[string]any) string {
	b, _ := json.Marshal(payload)
	return string(b)
}

func dataObject(payload map[string]any) map[string]any {
	data, _ := payload["data"].(map[string]any)
	return data
}

func accessToken(payload map[string]any) string {
	data := dataObject(payload)
	tok, _ := data["access_token"].(string)
	return tok
}

func errorCode(payload map[string]any) string {
	e, _ := payload["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

func TestIntegration_FoundationAndOnboarding(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skipping integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	db, err := postgres.Open(dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	// Only run on an empty/fresh DB to avoid touching existing environments.
	var tableCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE'`).Scan(&tableCount); err != nil {
		t.Fatalf("count tables: %v", err)
	}
	if tableCount > 0 {
		t.Skipf("database not empty (%d tables); refusing to run integration migrations against non-fresh DB", tableCount)
	}

	applied, err := migrations.Up(ctx, db)
	if err != nil {
		t.Fatalf("migrations up: %v", err)
	}
	if len(applied) < 2 {
		t.Fatalf("expected at least 2 migrations applied, got %v", applied)
	}
	statuses, err := migrations.Statuses(ctx, db)
	if err != nil {
		t.Fatalf("statuses: %v", err)
	}
	for _, s := range statuses {
		if !s.Applied || s.Drift {
			t.Fatalf("bad status: %+v", s)
		}
	}

	repo := repository.NewPostgres(db)
	tm := identityservice.NewTokenManager("integration-secret-12345678901234567890", 15*time.Minute)
	identitySvc := identityservice.New(repo, tm, audit.Logger{DB: db}, 24*time.Hour)
	// No storage credentials in integration: uploads must fail closed.
	onboardingSvc := onboardingservice.New(onboardingrepo.NewPostgres(db), onboardingstorage.Disabled{}, audit.Logger{DB: db})
	imageURLs := storageurls.New("https://example.supabase.co", "product-images")
	catalogueRepo := cataloguerepo.NewPostgres(db).WithImageURLResolver(imageURLs.PublicProductImageURL)
	catalogueSvc := catalogueservice.New(catalogueRepo, onboardingstorage.Disabled{}, audit.Logger{DB: db})
	h := router.New(router.Deps{
		Auth:            &handlers.AuthHandler{Svc: identitySvc, AppEnv: "test", RefreshTTL: 24 * time.Hour},
		Admin:           &handlers.AdminHandler{Svc: identitySvc},
		Onboarding:      &handlers.OnboardingHandler{Svc: onboardingSvc},
		VendorOps:       &handlers.VendorOperationsHandler{Svc: onboardingSvc},
		Catalogue:       &handlers.CatalogueHandler{Svc: catalogueSvc},
		AdminOnboarding: &handlers.AdminOnboardingHandler{Svc: onboardingSvc},
		Health:          &handlers.HealthHandler{DB: db},
		AuthMW:          middleware.AuthDeps{Tokens: tm, Users: repo},
		RateLimit:       func(string) bool { return true },
	})

	register := func(name, email string) testClient {
		t.Helper()
		customer := testClient{t: t, h: h}
		customer.expect(http.MethodPost, "/api/v1/auth/register", `{"name":"`+name+`","email":"`+email+`","password":"strong-password"}`, http.StatusCreated)
		login := customer.expect(http.MethodPost, "/api/v1/auth/login", `{"email":"`+email+`","password":"strong-password"}`, http.StatusOK)
		customer.token = accessToken(login)
		return customer
	}

	vendorApplicant := register("Vendor One", "vendor-one@example.com")
	otherApplicant := register("Vendor Two", "vendor-two@example.com")

	// Cross-role denial before onboarding.
	vendorApplicant.expect(http.MethodGet, "/api/v1/admin/vendors", "", http.StatusForbidden)
	vendorApplicant.expect(http.MethodGet, "/api/v1/admin/overview", "", http.StatusForbidden)

	vendorBody := `{"business_name":"Example Stores","owner_name":"Vendor One","phone":"+919999999999","email":"store@example.test","business_address":"123 Example Street","latitude":12.3,"longitude":76.6}`
	created := vendorApplicant.expect(http.MethodPost, "/api/v1/vendor/applications", vendorBody, http.StatusCreated)
	vendorID, _ := dataObject(created)["application"].(map[string]any)["id"].(string)
	if vendorID == "" {
		t.Fatal("missing vendor application id")
	}
	statusPayload := vendorApplicant.expect(http.MethodGet, "/api/v1/vendor/application", "", http.StatusOK)
	app, _ := dataObject(statusPayload)["application"].(map[string]any)
	if app["approval_status"] != onboardingdomain.StatusPendingReview {
		t.Fatalf("expected pending_review, got %v", app["approval_status"])
	}
	// Duplicate application is deterministic.
	code, dup := vendorApplicant.do(http.MethodPost, "/api/v1/vendor/applications", vendorBody)
	if code != http.StatusConflict || errorCode(dup) != "RESOURCE_CONFLICT" {
		t.Fatalf("duplicate vendor application: status=%d body=%s", code, wBody(dup))
	}
	// Invalid coordinates are rejected by the server.
	_, invalid := vendorApplicant.do(http.MethodPost, "/api/v1/vendor/applications", `{"business_name":"X","owner_name":"Y","phone":"+919999999999","email":"x@test.test","business_address":"Z","latitude":120,"longitude":76}`)
	if errorCode(invalid) != "VALIDATION_ERROR" {
		t.Fatalf("invalid coordinates not rejected: %s", wBody(invalid))
	}

	_, _, err = identitySvc.BootstrapSuperAdmin(ctx, "Admin", "admin@example.com", "strong-password", "itest")
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	admin := testClient{t: t, h: h, token: accessToken(vendorApplicant.expect(http.MethodPost, "/api/v1/auth/login", `{"email":"admin@example.com","password":"strong-password"}`, http.StatusOK))}
	admin.expect(http.MethodGet, "/api/v1/admin/overview", "", http.StatusOK)

	list := admin.expect(http.MethodGet, "/api/v1/admin/vendors?status=pending_review&limit=1", "", http.StatusOK)
	meta, _ := list["meta"].(map[string]any)
	if _, ok := meta["pagination"]; !ok {
		t.Fatalf("missing pagination in vendor list: %s", wBody(list))
	}
	items, _ := list["data"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected one pending vendor, got %d", len(items))
	}

	// Rejection reason is required and transitions are not repeatable.
	code, noReason := admin.do(http.MethodPost, "/api/v1/admin/vendors/"+vendorID+"/reject", `{}`)
	if code != http.StatusBadRequest || errorCode(noReason) != "VALIDATION_ERROR" {
		t.Fatalf("reject without reason: status=%d body=%s", code, wBody(noReason))
	}
	admin.expect(http.MethodPost, "/api/v1/admin/vendors/"+vendorID+"/reject", `{"reason":"Incomplete address"}`, http.StatusOK)
	code, conflict := admin.do(http.MethodPost, "/api/v1/admin/vendors/"+vendorID+"/approve", `{}`)
	if code != http.StatusConflict || errorCode(conflict) != "RESOURCE_CONFLICT" {
		t.Fatalf("decision after rejection: status=%d body=%s", code, wBody(conflict))
	}

	// Approval grants the vendor role from server-side data only.
	created = otherApplicant.expect(http.MethodPost, "/api/v1/vendor/applications", `{"business_name":"Second Stores","owner_name":"Vendor Two","phone":"+918888888888","email":"store2@example.test","business_address":"456 Example Street","latitude":13.0,"longitude":77.0}`, http.StatusCreated)
	approvedID, _ := dataObject(created)["application"].(map[string]any)["id"].(string)
	admin.expect(http.MethodPost, "/api/v1/admin/vendors/"+approvedID+"/approve", `{}`, http.StatusOK)
	me := otherApplicant.expect(http.MethodGet, "/api/v1/auth/me", "", http.StatusOK)
	roles, _ := dataObject(me)["user"].(map[string]any)["roles"].([]any)
	if !containsString(roles, "vendor") {
		t.Fatalf("vendor role not granted after approval: %v", roles)
	}
	// PLAN-2.3: profile and operating controls.
	// A pending/rejected vendor can read (but not change) their own profile.
	vendorApplicant.expect(http.MethodGet, "/api/v1/vendor/profile", "", http.StatusOK)
	code, pendingToggle := vendorApplicant.do(http.MethodPatch, "/api/v1/vendor/availability", `{"status":"online"}`)
	if code != http.StatusForbidden || errorCode(pendingToggle) != "FORBIDDEN" {
		t.Fatalf("pending vendor changed availability: status=%d body=%s", code, wBody(pendingToggle))
	}

	profilePayload := otherApplicant.expect(http.MethodGet, "/api/v1/vendor/profile", "", http.StatusOK)
	profile := dataObject(profilePayload)["profile"].(map[string]any)
	if profile["online_status"] != "offline" || profile["can_accept_new_orders"] != false {
		t.Fatalf("unexpected initial operating state: %s", wBody(profilePayload))
	}

	// Online alone is insufficient: a vendor with no fulfilment mode cannot accept orders.
	on := otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/availability", `{"status":"online"}`, http.StatusOK)
	if dataObject(on)["profile"].(map[string]any)["can_accept_new_orders"] != false {
		t.Fatal("online with no fulfilment mode must not accept orders")
	}
	// Toggles are independent; delivery alone makes the vendor eligible.
	withDelivery := otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/fulfilment", `{"delivery_enabled":true,"pickup_enabled":false}`, http.StatusOK)
	pd := dataObject(withDelivery)["profile"].(map[string]any)
	if pd["delivery_enabled"] != true || pd["pickup_enabled"] != false || pd["can_accept_new_orders"] != true {
		t.Fatalf("independent toggles not reflected: %s", wBody(withDelivery))
	}
	withPickup := otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/fulfilment", `{"delivery_enabled":false,"pickup_enabled":true}`, http.StatusOK)
	pp := dataObject(withPickup)["profile"].(map[string]any)
	if pp["delivery_enabled"] != false || pp["pickup_enabled"] != true || pp["can_accept_new_orders"] != true {
		t.Fatalf("pickup-only mode not reflected: %s", wBody(withPickup))
	}
	// Neither mode enabled blocks new orders; offline also blocks them.
	none := otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/fulfilment", `{"delivery_enabled":false,"pickup_enabled":false}`, http.StatusOK)
	if dataObject(none)["profile"].(map[string]any)["can_accept_new_orders"] != false {
		t.Fatal("no fulfilment mode must block new orders")
	}
	otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/fulfilment", `{"delivery_enabled":true,"pickup_enabled":false}`, http.StatusOK)
	off := otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/availability", `{"status":"offline"}`, http.StatusOK)
	if dataObject(off)["profile"].(map[string]any)["can_accept_new_orders"] != false {
		t.Fatal("offline vendor must not accept new orders")
	}
	// Invalid inputs are rejected and a partial coordinate pair is refused.
	code, badStatus := otherApplicant.do(http.MethodPatch, "/api/v1/vendor/availability", `{"status":"busy"}`)
	if code != http.StatusBadRequest || errorCode(badStatus) != "VALIDATION_ERROR" {
		t.Fatalf("invalid availability status accepted: status=%d body=%s", code, wBody(badStatus))
	}
	code, partialCoord := otherApplicant.do(http.MethodPatch, "/api/v1/vendor/profile", `{"latitude":12.3}`)
	if code != http.StatusBadRequest || errorCode(partialCoord) != "VALIDATION_ERROR" {
		t.Fatalf("half coordinate pair accepted: status=%d body=%s", code, wBody(partialCoord))
	}
	updated := otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/profile", `{"business_name":"Renamed Store","phone":"+917777777777"}`, http.StatusOK)
	up := dataObject(updated)["profile"].(map[string]any)
	if up["business_name"] != "Renamed Store" || up["phone"] != "+917777777777" {
		t.Fatalf("profile update not persisted: %s", wBody(updated))
	}

	// Suspension and reactivation follow the approved lifecycle; while
	// suspended the vendor cannot change operating controls.
	admin.expect(http.MethodPost, "/api/v1/admin/vendors/"+approvedID+"/suspend", `{"reason":"Review"}`, http.StatusOK)
	code, suspendedToggle := otherApplicant.do(http.MethodPatch, "/api/v1/vendor/availability", `{"status":"online"}`)
	if code != http.StatusForbidden || errorCode(suspendedToggle) != "FORBIDDEN" {
		t.Fatalf("suspended vendor changed availability: status=%d body=%s", code, wBody(suspendedToggle))
	}
	admin.expect(http.MethodPost, "/api/v1/admin/vendors/"+approvedID+"/reactivate", `{}`, http.StatusOK)

	var opsAudit int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE action LIKE 'vendor.%'`).Scan(&opsAudit); err != nil {
		t.Fatalf("count vendor audit logs: %v", err)
	}
	if opsAudit < 6 {
		t.Fatalf("expected at least 6 audited vendor operations, got %d", opsAudit)
	}

	// Agent licence upload fails closed when Supabase credentials are absent.
	uploadReq := httptest.NewRequest(http.MethodPost, "/api/v1/agent/application/licence-upload", nil)
	uploadReq.Header.Set("Authorization", "Bearer "+otherApplicant.token)
	uploadW := httptest.NewRecorder()
	h.ServeHTTP(uploadW, uploadReq)
	if uploadW.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected fail-closed upload 503, got %d: %s", uploadW.Code, uploadW.Body.String())
	}

	// A client-invented licence key is rejected.
	code, badKey := vendorApplicant.do(http.MethodPost, "/api/v1/agent/applications", `{"name":"Vendor One","phone":"+919999999999","address":"123 Example Street","licence_number":"DL-1","licence_document_key":"https://example.test/licence.png"}`)
	if code != http.StatusBadRequest || errorCode(badKey) != "VALIDATION_ERROR" {
		t.Fatalf("client-supplied licence URL accepted: status=%d body=%s", code, wBody(badKey))
	}

	// Simulate a server-issued key in the private store (upload is disabled here).
	objectKey := "agent-licences/server-issued-key.png"
	var vendorUserID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM users WHERE email=$1`, "vendor-one@example.com").Scan(&vendorUserID); err != nil {
		t.Fatalf("find vendor user: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO document_uploads(owner_user_id, purpose, object_key, content_type, byte_size) VALUES ($1,$2,$3,$4,$5)`,
		vendorUserID, onboardingdomain.PurposeAgentLicence, objectKey, "image/png", 128); err != nil {
		t.Fatalf("insert document upload: %v", err)
	}
	agentBody := `{"name":"Vendor One","phone":"+919999999999","address":"123 Example Street","licence_number":"DL-EXAMPLE","licence_document_key":"` + objectKey + `"}`
	agentCreated := vendorApplicant.expect(http.MethodPost, "/api/v1/agent/applications", agentBody, http.StatusCreated)
	agentID, _ := dataObject(agentCreated)["application"].(map[string]any)["id"].(string)
	agentDetail := admin.expect(http.MethodGet, "/api/v1/admin/agents/"+agentID, "", http.StatusOK)
	ad, _ := dataObject(agentDetail)["application"].(map[string]any)
	if ad["licence_download_available"] != false {
		t.Fatalf("licence download must be unavailable without storage: %v", ad["licence_download_available"])
	}
	// A consumed key cannot be reused by another account.
	code, reused := otherApplicant.do(http.MethodPost, "/api/v1/agent/applications", agentBody)
	if code != http.StatusBadRequest || errorCode(reused) != "VALIDATION_ERROR" {
		t.Fatalf("consumed document key accepted: status=%d body=%s", code, wBody(reused))
	}
	admin.expect(http.MethodPost, "/api/v1/admin/agents/"+agentID+"/approve", `{}`, http.StatusOK)
	agentMe := vendorApplicant.expect(http.MethodGet, "/api/v1/auth/me", "", http.StatusOK)
	agentRoles, _ := dataObject(agentMe)["user"].(map[string]any)["roles"].([]any)
	if !containsString(agentRoles, "delivery_agent") {
		t.Fatalf("delivery_agent role not granted after approval: %v", agentRoles)
	}

	// Audit events persist for both decisions.
	var decisionCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE action LIKE '%.application.decision'`).Scan(&decisionCount); err != nil {
		t.Fatalf("count audit decisions: %v", err)
	}
	if decisionCount < 4 {
		t.Fatalf("expected at least 4 audited decisions, got %d", decisionCount)
	}
	var eventCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM vendor_application_events WHERE to_status='approved'`).Scan(&eventCount); err != nil {
		t.Fatalf("count vendor events: %v", err)
	}
	if eventCount < 1 {
		t.Fatalf("expected approved vendor event, got %d", eventCount)
	}

	// ------------------------------------------------------------------
	// PLAN-2.4: categories, vendor catalogue, variants and snapshots.
	// ------------------------------------------------------------------
	var adminUserID, approvedVendorUserID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM users WHERE email=$1`, "admin@example.com").Scan(&adminUserID); err != nil {
		t.Fatalf("find admin user: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT id FROM users WHERE email=$1`, "vendor-two@example.com").Scan(&approvedVendorUserID); err != nil {
		t.Fatalf("find approved vendor user: %v", err)
	}
	// Seeding is explicit; the API must never seed on boot.
	if err := catalogueSvc.SeedCategories(ctx, adminUserID); err != nil {
		t.Fatalf("seed categories: %v", err)
	}
	public := testClient{t: t, h: h}
	categoriesPayload := public.expect(http.MethodGet, "/api/v1/categories", "", http.StatusOK)
	categories := arrayField(dataObject(categoriesPayload), "categories")
	if len(categories) < 6 {
		t.Fatalf("expected seeded categories, got %d", len(categories))
	}
	vegetablesID := ""
	for _, raw := range categories {
		category, _ := raw.(map[string]any)
		if stringField(category, "slug") == "vegetables" {
			vegetablesID = stringField(category, "id")
		}
	}
	if vegetablesID == "" {
		t.Fatal("vegetables category missing")
	}

	// Category management is Super Admin only.
	otherApplicant.expect(http.MethodGet, "/api/v1/admin/categories", "", http.StatusForbidden)
	otherApplicant.expect(http.MethodPost, "/api/v1/admin/categories", `{"name":"Nope","slug":"nope"}`, http.StatusForbidden)
	newCategory := admin.expect(http.MethodPost, "/api/v1/admin/categories",
		`{"name":"Temporary Category","slug":"temporary-category","description":"Test only","sort_order":5}`, http.StatusCreated)
	temporaryID := stringField(objectField(newCategory, "category"), "id")
	if temporaryID == "" {
		t.Fatalf("missing category id: %s", wBody(newCategory))
	}
	code, duplicateCategory := admin.do(http.MethodPost, "/api/v1/admin/categories", `{"name":"Duplicate","slug":"temporary-category"}`)
	if code != http.StatusConflict || errorCode(duplicateCategory) != "RESOURCE_CONFLICT" {
		t.Fatalf("duplicate category accepted: status=%d body=%s", code, wBody(duplicateCategory))
	}
	code, badSlug := admin.do(http.MethodPost, "/api/v1/admin/categories", `{"name":"Bad Slug","slug":"Not A Slug"}`)
	if code != http.StatusBadRequest || errorCode(badSlug) != "VALIDATION_ERROR" {
		t.Fatalf("invalid category slug accepted: status=%d body=%s", code, wBody(badSlug))
	}
	patchedCategory := admin.expect(http.MethodPatch, "/api/v1/admin/categories/"+temporaryID,
		`{"name":"Renamed Temporary"}`, http.StatusOK)
	if stringField(objectField(patchedCategory, "category"), "name") != "Renamed Temporary" {
		t.Fatalf("category patch not persisted: %s", wBody(patchedCategory))
	}
	admin.expect(http.MethodDelete, "/api/v1/admin/categories/"+temporaryID, "", http.StatusOK)
	categoriesPayload = public.expect(http.MethodGet, "/api/v1/categories", "", http.StatusOK)
	for _, raw := range arrayField(dataObject(categoriesPayload), "categories") {
		category, _ := raw.(map[string]any)
		if stringField(category, "id") == temporaryID {
			t.Fatal("deactivated category still listed publicly")
		}
	}

	// A second approved vendor is needed to prove ownership boundaries.
	third := register("Vendor Three", "vendor-three@example.com")
	thirdApplication := third.expect(http.MethodPost, "/api/v1/vendor/applications",
		`{"business_name":"Third Stores","owner_name":"Vendor Three","phone":"+917777777766","email":"store3@example.test","business_address":"789 Example Street","latitude":14.0,"longitude":78.0}`, http.StatusCreated)
	thirdID := stringField(objectField(thirdApplication, "application"), "id")
	admin.expect(http.MethodPost, "/api/v1/admin/vendors/"+thirdID+"/approve", `{}`, http.StatusOK)

	productBody := `{"category_id":"` + vegetablesID + `","name":"Fresh Tomatoes","description":"Local farm tomatoes","base_price":"120.50","stock_quantity":25,"manual_availability":true}`
	createdProduct := otherApplicant.expect(http.MethodPost, "/api/v1/vendor/products", productBody, http.StatusCreated)
	product := objectField(createdProduct, "product")
	productID := stringField(product, "id")
	catalogueVendorID := stringField(product, "vendor_id")
	if productID == "" || catalogueVendorID == "" || stringField(product, "base_price") != "120.50" {
		t.Fatalf("unexpected product response: %s", wBody(createdProduct))
	}
	if product["orderable"] != false {
		t.Fatal("offline vendor must not publish an orderable product")
	}

	code, badPrice := otherApplicant.do(http.MethodPost, "/api/v1/vendor/products",
		`{"category_id":"`+vegetablesID+`","name":"Bad Price","base_price":"-1.00","stock_quantity":1}`)
	if code != http.StatusBadRequest || errorCode(badPrice) != "VALIDATION_ERROR" {
		t.Fatalf("negative price accepted: status=%d body=%s", code, wBody(badPrice))
	}
	code, badStock := otherApplicant.do(http.MethodPost, "/api/v1/vendor/products",
		`{"category_id":"`+vegetablesID+`","name":"Bad Stock","base_price":"10.00","stock_quantity":-1}`)
	if code != http.StatusBadRequest || errorCode(badStock) != "VALIDATION_ERROR" {
		t.Fatalf("negative stock accepted: status=%d body=%s", code, wBody(badStock))
	}
	code, badImage := otherApplicant.do(http.MethodPost, "/api/v1/vendor/products",
		`{"category_id":"`+vegetablesID+`","name":"Bad Image","base_price":"10.00","stock_quantity":1,"image_key":"https://example.test/x.png"}`)
	if code != http.StatusBadRequest || errorCode(badImage) != "VALIDATION_ERROR" {
		t.Fatalf("client image URL accepted: status=%d body=%s", code, wBody(badImage))
	}
	code, inactive := otherApplicant.do(http.MethodPost, "/api/v1/vendor/products",
		`{"category_id":"`+temporaryID+`","name":"Inactive Category","base_price":"10.00","stock_quantity":1}`)
	if code != http.StatusBadRequest || errorCode(inactive) != "VALIDATION_ERROR" {
		t.Fatalf("inactive category accepted: status=%d body=%s", code, wBody(inactive))
	}
	vendorApplicant.expect(http.MethodPost, "/api/v1/vendor/products", productBody, http.StatusForbidden)

	// Only a server-issued, unconsumed object key may be referenced.
	issuedKey := "products/11111111-1111-1111-1111-111111111111/server-issued.webp"
	if _, err := db.ExecContext(ctx, `INSERT INTO document_uploads(owner_user_id, purpose, object_key, content_type, byte_size) VALUES ($1,$2,$3,$4,$5)`,
		approvedVendorUserID, "product_image", issuedKey, "image/webp", 128); err != nil {
		t.Fatalf("insert product image upload: %v", err)
	}
	withImage := otherApplicant.expect(http.MethodPost, "/api/v1/vendor/products",
		`{"category_id":"`+vegetablesID+`","name":"Image Product","base_price":"10.00","stock_quantity":1,"image_key":"`+issuedKey+`"}`, http.StatusCreated)
	imageProduct := objectField(withImage, "product")
	if stringField(imageProduct, "image_key") != issuedKey {
		t.Fatalf("issued image key not persisted: %s", wBody(withImage))
	}
	wantImageURL := "https://example.supabase.co/storage/v1/object/public/product-images/" + issuedKey
	if stringField(imageProduct, "image_url") != wantImageURL {
		t.Fatalf("runtime image URL missing or wrong: %s", wBody(withImage))
	}
	code, traversalKey := otherApplicant.do(http.MethodPost, "/api/v1/vendor/products",
		`{"category_id":"`+vegetablesID+`","name":"Traversal Key","base_price":"10.00","stock_quantity":1,"image_key":"products/11111111-1111-1111-1111-111111111111/../../secret.webp"}`)
	if code != http.StatusBadRequest || errorCode(traversalKey) != "VALIDATION_ERROR" {
		t.Fatalf("traversal image key accepted: status=%d body=%s", code, wBody(traversalKey))
	}
	code, reusedKey := otherApplicant.do(http.MethodPost, "/api/v1/vendor/products",
		`{"category_id":"`+vegetablesID+`","name":"Reused Key","base_price":"10.00","stock_quantity":1,"image_key":"`+issuedKey+`"}`)
	if code != http.StatusBadRequest || errorCode(reusedKey) != "VALIDATION_ERROR" {
		t.Fatalf("consumed image key accepted: status=%d body=%s", code, wBody(reusedKey))
	}

	// Cross-vendor access is denied even with a valid authenticated principal.
	third.expect(http.MethodGet, "/api/v1/vendor/products/"+productID, "", http.StatusNotFound)
	third.expect(http.MethodPatch, "/api/v1/vendor/products/"+productID, `{"name":"Stolen"}`, http.StatusNotFound)
	third.expect(http.MethodDelete, "/api/v1/vendor/products/"+productID, "", http.StatusNotFound)
	code, invalidID := otherApplicant.do(http.MethodGet, "/api/v1/vendor/products/not-a-uuid", "")
	if code != http.StatusBadRequest || errorCode(invalidID) != "INVALID_ID" {
		t.Fatalf("invalid product id accepted: status=%d body=%s", code, wBody(invalidID))
	}

	// Variants have independent prices but no stock of their own.
	firstVariant := otherApplicant.expect(http.MethodPost, "/api/v1/vendor/products/"+productID+"/variants",
		`{"label":"500 g","price":"75.25","active":true}`, http.StatusCreated)
	variantID := stringField(objectField(firstVariant, "variant"), "id")
	if variantID == "" || stringField(objectField(firstVariant, "variant"), "price") != "75.25" {
		t.Fatalf("unexpected variant response: %s", wBody(firstVariant))
	}
	otherApplicant.expect(http.MethodPost, "/api/v1/vendor/products/"+productID+"/variants",
		`{"label":"1 kg","price":"140.00","active":true}`, http.StatusCreated)
	code, duplicateVariant := otherApplicant.do(http.MethodPost, "/api/v1/vendor/products/"+productID+"/variants",
		`{"label":"500 g","price":"75.25","active":true}`)
	if code != http.StatusConflict || errorCode(duplicateVariant) != "RESOURCE_CONFLICT" {
		t.Fatalf("duplicate variant label accepted: status=%d body=%s", code, wBody(duplicateVariant))
	}
	variantList := objectField(otherApplicant.expect(http.MethodGet, "/api/v1/vendor/products/"+productID, "", http.StatusOK), "product")
	if len(arrayField(variantList, "variants")) != 2 || variantList["stock_quantity"] != float64(25) {
		t.Fatalf("shared stock / variants mismatch: %s", wBody(otherApplicant.expect(http.MethodGet, "/api/v1/vendor/products/"+productID, "", http.StatusOK)))
	}
	for _, raw := range arrayField(variantList, "variants") {
		variant, _ := raw.(map[string]any)
		if _, hasStock := variant["stock_quantity"]; hasStock {
			t.Fatalf("variant must not expose per-variant stock: %s", wBody(variant))
		}
	}
	updatedVariant := otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/products/"+productID+"/variants/"+variantID,
		`{"price":"150.00"}`, http.StatusOK)
	if stringField(objectField(updatedVariant, "variant"), "price") != "150.00" {
		t.Fatalf("variant price update failed: %s", wBody(updatedVariant))
	}
	disabledVariant := otherApplicant.expect(http.MethodDelete, "/api/v1/vendor/products/"+productID+"/variants/"+variantID, "", http.StatusOK)
	if objectField(disabledVariant, "variant")["active"] != false {
		t.Fatalf("variant disable failed: %s", wBody(disabledVariant))
	}

	// Orderability is derived server-side from vendor state and product stock.
	otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/availability", `{"status":"online"}`, http.StatusOK)
	orderable := objectField(otherApplicant.expect(http.MethodGet, "/api/v1/vendor/products/"+productID, "", http.StatusOK), "product")
	if orderable["orderable"] != true {
		t.Fatalf("online vendor with stock must be orderable: %s", wBody(orderable))
	}
	unavailable := otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/products/"+productID+"/availability", `{"available":false}`, http.StatusOK)
	if objectField(unavailable, "product")["orderable"] != false {
		t.Fatalf("manual availability must block ordering: %s", wBody(unavailable))
	}
	otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/products/"+productID+"/availability", `{"available":true}`, http.StatusOK)
	zeroStock := otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/products/"+productID+"/stock", `{"stock_quantity":0}`, http.StatusOK)
	if objectField(zeroStock, "product")["orderable"] != false {
		t.Fatalf("zero stock must block ordering: %s", wBody(zeroStock))
	}
	code, lowStock := otherApplicant.do(http.MethodPatch, "/api/v1/vendor/products/"+productID+"/stock", `{"stock_quantity":-3}`)
	if code != http.StatusBadRequest || errorCode(lowStock) != "VALIDATION_ERROR" {
		t.Fatalf("negative stock update accepted: status=%d body=%s", code, wBody(lowStock))
	}
	otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/products/"+productID+"/stock", `{"stock_quantity":25}`, http.StatusOK)

	// ------------------------------------------------------------------
	// PLAN-2.5: inventory invariants. No HTTP endpoint is invented here;
	// the order slice will call this service during vendor acceptance.
	// ------------------------------------------------------------------
	inventoryRepo := inventoryrepo.NewPostgres(db)
	inventorySvc := inventoryservice.New(inventoryRepo, audit.Logger{DB: db})
	inventoryProductPayload := objectField(otherApplicant.expect(http.MethodPost, "/api/v1/vendor/products",
		`{"category_id":"`+vegetablesID+`","name":"Inventory Apples","base_price":"100.00","stock_quantity":1,"manual_availability":true}`, http.StatusCreated), "product")
	inventoryProductID := stringField(inventoryProductPayload, "id")
	if inventoryProductID == "" {
		t.Fatal("missing inventory product id")
	}

	// createOrder inserts a minimal parent order so that order_items rows
	// satisfy the fk_order_items_order_id foreign key. These inventory tests
	// exercise reservation logic, not order-state semantics, so the parent
	// row only needs to be valid.
	createOrder := func(orderID string) {
		t.Helper()
		if _, err := db.ExecContext(ctx, `
			INSERT INTO orders (id, order_number, customer_user_id, vendor_id, fulfilment_type,
				order_status, payment_method, payment_status, subtotal, delivery_fee, pickup_fee,
				commission_basis_snapshot, commission_rate_snapshot, commission_amount, total)
			VALUES ($1,$2,$3,$4,'pickup','CREATED','cash','unpaid',100.00,0,0,'subtotal',0,0,100.00)
			ON CONFLICT (id) DO NOTHING`,
			orderID, "ORD-"+orderID, approvedVendorUserID, catalogueVendorID); err != nil {
			t.Fatalf("create test order %s: %v", orderID, err)
		}
	}

	insertOrderItem := func(orderID, name string, quantity int) string {
		t.Helper()
		createOrder(orderID)
		if err := catalogueRepo.InsertOrderItemSnapshot(ctx, orderID, inventoryProductID, "", catalogueVendorID,
			name, cataloguedomain.NewMoney(10000), quantity); err != nil {
			t.Fatalf("insert inventory order item: %v", err)
		}
		var itemID string
		if err := db.QueryRowContext(ctx, `SELECT id FROM order_items WHERE order_id=$1`, orderID).Scan(&itemID); err != nil {
			t.Fatalf("find inventory order item: %v", err)
		}
		return itemID
	}
	stockState := func() (int, int) {
		t.Helper()
		var stock, reserved int
		if err := db.QueryRowContext(ctx,
			`SELECT stock_quantity, reserved_quantity FROM products WHERE id=$1`, inventoryProductID).
			Scan(&stock, &reserved); err != nil {
			t.Fatalf("read inventory stock: %v", err)
		}
		return stock, reserved
	}
	reserveItem := func(itemID, orderID, key string) ([]inventorydomain.Reservation, error) {
		return inventorySvc.Reserve(ctx, inventorydomain.ReserveInput{
			IdempotencyKey: key,
			OwnerUserID:    approvedVendorUserID,
			OrderID:        orderID,
			ActorType:      "vendor",
			Lines: []inventorydomain.ReservationLine{{
				OrderItemID: itemID,
				ProductID:   inventoryProductID,
				Quantity:    1,
			}},
		})
	}

	orderA := "44444444-4444-4444-4444-444444444444"
	orderB := "55555555-5555-5555-5555-555555555555"
	itemA := insertOrderItem(orderA, "Inventory Apples A", 1)
	itemB := insertOrderItem(orderB, "Inventory Apples B", 1)
	keyA := "accept-inventory-a"
	keyB := "accept-inventory-b"

	// Two simultaneous acceptances race for the one available unit. Exactly
	// one must reserve it.
	errs := make(chan error, 2)
	go func() { _, err := reserveItem(itemA, orderA, keyA); errs <- err }()
	go func() { _, err := reserveItem(itemB, orderB, keyB); errs <- err }()
	errA, errB := <-errs, <-errs
	successes := 0
	for _, err := range []error{errA, errB} {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, inventorydomain.ErrInsufficientStock):
		default:
			t.Fatalf("unexpected concurrent reserve error: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("expected exactly one reserve to win, got %d", successes)
	}
	stock, reserved := stockState()
	if stock != 1 || reserved != 1 {
		t.Fatalf("reserved stock inconsistency: stock=%d reserved=%d", stock, reserved)
	}

	firstItem, secondItem := itemA, itemB
	firstOrder, secondOrder := orderA, orderB
	firstKey, secondKey := keyA, keyB
	if _, err := inventoryRepo.FindReservation(ctx, itemA); err != nil {
		if !errors.Is(err, inventorydomain.ErrNotFound) {
			t.Fatalf("find reservation A: %v", err)
		}
		firstItem, secondItem = itemB, itemA
		firstOrder, secondOrder = orderB, orderA
		firstKey, secondKey = keyB, keyA
	}

	// Idempotent retry returns the existing reservation without a second
	// stock effect.
	repeated, err := reserveItem(firstItem, firstOrder, firstKey)
	if err != nil || len(repeated) != 1 || repeated[0].AppliedNow {
		t.Fatalf("reserve retry was not idempotent: reservations=%v err=%v", repeated, err)
	}
	stock, reserved = stockState()
	if stock != 1 || reserved != 1 {
		t.Fatalf("reserve retry changed stock: stock=%d reserved=%d", stock, reserved)
	}

	// A multi-line acceptance that cannot reserve every line must leave no
	// partial reservation behind.
	rollbackProduct := objectField(otherApplicant.expect(http.MethodPost, "/api/v1/vendor/products",
		`{"category_id":"`+vegetablesID+`","name":"Rollback Apples","base_price":"100.00","stock_quantity":1}`, http.StatusCreated), "product")
	rollbackProductID := stringField(rollbackProduct, "id")
	orderC := "66666666-6666-6666-6666-666666666666"
	orderD := "77777777-7777-7777-7777-777777777777"
	for _, item := range []struct {
		order    string
		quantity int
	}{{orderC, 1}, {orderD, 2}} {
		createOrder(item.order)
		if err := catalogueRepo.InsertOrderItemSnapshot(ctx, item.order, rollbackProductID, "", catalogueVendorID,
			"Rollback Apples", cataloguedomain.NewMoney(10000), item.quantity); err != nil {
			t.Fatalf("insert rollback order item: %v", err)
		}
	}
	var itemC, itemD string
	if err := db.QueryRowContext(ctx, `SELECT id FROM order_items WHERE order_id=$1`, orderC).Scan(&itemC); err != nil {
		t.Fatalf("find rollback item C: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT id FROM order_items WHERE order_id=$1`, orderD).Scan(&itemD); err != nil {
		t.Fatalf("find rollback item D: %v", err)
	}
	_, err = inventorySvc.Reserve(ctx, inventorydomain.ReserveInput{
		IdempotencyKey: "accept-rollback",
		OwnerUserID:    approvedVendorUserID,
		OrderID:        orderC,
		Lines: []inventorydomain.ReservationLine{
			{OrderItemID: itemC, ProductID: rollbackProductID, Quantity: 1},
			{OrderItemID: itemD, ProductID: rollbackProductID, Quantity: 2},
		},
	})
	if !errors.Is(err, inventorydomain.ErrInsufficientStock) {
		t.Fatalf("expected rollback reservation to fail, got %v", err)
	}
	var rollbackReservations, rollbackStock, rollbackReserved int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM stock_reservations WHERE product_id=$1`, rollbackProductID).Scan(&rollbackReservations); err != nil {
		t.Fatalf("count rollback reservations: %v", err)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT stock_quantity, reserved_quantity FROM products WHERE id=$1`, rollbackProductID).
		Scan(&rollbackStock, &rollbackReserved); err != nil {
		t.Fatalf("read rollback stock: %v", err)
	}
	if rollbackReservations != 0 || rollbackStock != 1 || rollbackReserved != 0 {
		t.Fatalf("partial reservation survived rollback: rows=%d stock=%d reserved=%d", rollbackReservations, rollbackStock, rollbackReserved)
	}

	// Release restores availability and is idempotent.
	releaseKey := "cancel-" + firstKey
	released, err := inventorySvc.Release(ctx, inventorydomain.ReleaseInput{
		OrderItemID:    firstItem,
		IdempotencyKey: releaseKey,
		Reason:         "vendor rejected",
		ActorUserID:    approvedVendorUserID,
		ActorType:      "vendor",
	})
	if err != nil || released.Status != inventorydomain.StatusReleased || !released.AppliedNow {
		t.Fatalf("release failed: reservation=%+v err=%v", released, err)
	}
	stock, reserved = stockState()
	if stock != 1 || reserved != 0 {
		t.Fatalf("release did not restore stock: stock=%d reserved=%d", stock, reserved)
	}
	releasedAgain, err := inventorySvc.Release(ctx, inventorydomain.ReleaseInput{
		OrderItemID:    firstItem,
		IdempotencyKey: releaseKey,
		Reason:         "vendor rejected",
		ActorUserID:    approvedVendorUserID,
		ActorType:      "vendor",
	})
	if err != nil || releasedAgain.AppliedNow {
		t.Fatalf("release retry was not idempotent: reservation=%+v err=%v", releasedAgain, err)
	}

	// The other order can now reserve the restored unit. Physical stock
	// cannot be set below the active reservation.
	if _, err := reserveItem(secondItem, secondOrder, secondKey); err != nil {
		t.Fatalf("reserve after release: %v", err)
	}
	stock, reserved = stockState()
	if stock != 1 || reserved != 1 {
		t.Fatalf("reserve after release failed: stock=%d reserved=%d", stock, reserved)
	}
	code, belowReserved := otherApplicant.do(http.MethodPatch, "/api/v1/vendor/products/"+inventoryProductID+"/stock", `{"stock_quantity":0}`)
	if code != http.StatusBadRequest || errorCode(belowReserved) != "VALIDATION_ERROR" {
		t.Fatalf("stock below reserved accepted: status=%d body=%s", code, wBody(belowReserved))
	}

	// Consumption removes physical and reserved stock exactly once;
	// a released reservation can never be consumed.
	consumeKey := "delivered-" + secondKey
	consumed, err := inventorySvc.Consume(ctx, inventorydomain.ConsumeInput{
		OrderItemID:    secondItem,
		IdempotencyKey: consumeKey,
		ActorUserID:    approvedVendorUserID,
		ActorType:      "vendor",
	})
	if err != nil || consumed.Status != inventorydomain.StatusConsumed || !consumed.AppliedNow {
		t.Fatalf("consume failed: reservation=%+v err=%v", consumed, err)
	}
	stock, reserved = stockState()
	if stock != 0 || reserved != 0 {
		t.Fatalf("consume did not reduce stock: stock=%d reserved=%d", stock, reserved)
	}
	consumedAgain, err := inventorySvc.Consume(ctx, inventorydomain.ConsumeInput{
		OrderItemID:    secondItem,
		IdempotencyKey: consumeKey,
		ActorUserID:    approvedVendorUserID,
		ActorType:      "vendor",
	})
	if err != nil || consumedAgain.AppliedNow {
		t.Fatalf("consume retry was not idempotent: reservation=%+v err=%v", consumedAgain, err)
	}
	if _, err := inventorySvc.Release(ctx, inventorydomain.ReleaseInput{
		OrderItemID:    secondItem,
		IdempotencyKey: "late-cancel-" + secondKey,
		Reason:         "late cancellation",
		ActorUserID:    approvedVendorUserID,
		ActorType:      "vendor",
	}); !errors.Is(err, inventorydomain.ErrInvalidState) {
		t.Fatalf("consumed reservation was released: %v", err)
	}

	var manualAdjustments, inventoryAudit int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM inventory_events WHERE event_type='manual_adjustment'`).Scan(&manualAdjustments); err != nil {
		t.Fatalf("count manual adjustments: %v", err)
	}
	if manualAdjustments < 2 {
		t.Fatalf("expected audited manual stock changes, got %d", manualAdjustments)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM audit_logs WHERE action LIKE 'inventory.%'`).Scan(&inventoryAudit); err != nil {
		t.Fatalf("count inventory audit logs: %v", err)
	}
	if inventoryAudit < 3 {
		t.Fatalf("expected audited inventory transitions, got %d", inventoryAudit)
	}

	// PLAN-2.6: supplied asset metadata is persisted idempotently and stays
	// in the public product bucket. No network call is made here.
	assetMeta := assets.NewPostgres(db)
	suppliedAsset := assets.Asset{
		Filename:    "product-test.webp",
		AssetClass:  "product",
		Label:       "test",
		Purpose:     "Catalogue product image",
		Mapping:     "test",
		ContentType: "image/webp",
		ByteSize:    88,
		Width:       1024,
		Height:      1024,
		SHA256:      strings.Repeat("a", 64),
		ObjectKey:   "supplied/product/product-test.webp",
	}
	for i := 0; i < 2; i++ {
		if err := assetMeta.Upsert(ctx, suppliedAsset, "product-images"); err != nil {
			t.Fatalf("upsert supplied asset metadata: %v", err)
		}
	}
	var storedAssets, privateAssets int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM storage_assets WHERE object_key=$1 AND bucket='product-images' AND storage_class='public'`,
		suppliedAsset.ObjectKey).Scan(&storedAssets); err != nil {
		t.Fatalf("read stored asset metadata: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM storage_assets WHERE bucket LIKE '%private%'`).Scan(&privateAssets); err != nil {
		t.Fatalf("check private asset metadata: %v", err)
	}
	if storedAssets != 1 || privateAssets != 0 {
		t.Fatalf("stored assets=%d private=%d", storedAssets, privateAssets)
	}

	// Product image uploads fail closed with no Supabase Storage credentials.
	uploadBody := &bytes.Buffer{}
	writer := multipart.NewWriter(uploadBody)
	part, err := writer.CreateFormFile("image", "renamed.png")
	if err != nil {
		t.Fatalf("multipart part: %v", err)
	}
	if _, err := part.Write([]byte("\x89PNG\r\n\x1a\nnot-a-real-image")); err != nil {
		t.Fatalf("multipart write: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("multipart close: %v", err)
	}
	imageUploadReq := httptest.NewRequest(http.MethodPost, "/api/v1/vendor/products/image-upload", uploadBody)
	imageUploadReq.Header.Set("Content-Type", writer.FormDataContentType())
	imageUploadReq.Header.Set("Authorization", "Bearer "+otherApplicant.token)
	imageUploadW := httptest.NewRecorder()
	h.ServeHTTP(imageUploadW, imageUploadReq)
	if imageUploadW.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected product image upload 503, got %d: %s", imageUploadW.Code, imageUploadW.Body.String())
	}

	// Snapshots are immutable: later renames and soft deletes cannot rewrite
	// what an order line showed at purchase time.
	orderID := "11111111-1111-1111-1111-111111111111"
	createOrder(orderID)
	if err := catalogueRepo.InsertOrderItemSnapshot(ctx, orderID, productID, "", catalogueVendorID,
		"Fresh Tomatoes", cataloguedomain.NewMoney(12050), 2); err != nil {
		t.Fatalf("insert order snapshot: %v", err)
	}
	renamed := otherApplicant.expect(http.MethodPatch, "/api/v1/vendor/products/"+productID,
		`{"name":"Renamed Tomatoes"}`, http.StatusOK)
	if stringField(objectField(renamed, "product"), "name") != "Renamed Tomatoes" {
		t.Fatalf("product rename failed: %s", wBody(renamed))
	}
	snapshotName, err := catalogueRepo.ReadOrderItemSnapshot(ctx, orderID)
	if err != nil || snapshotName != "Fresh Tomatoes" {
		t.Fatalf("snapshot rewritten after rename: name=%q err=%v", snapshotName, err)
	}
	deleted := otherApplicant.expect(http.MethodDelete, "/api/v1/vendor/products/"+productID, "", http.StatusOK)
	if objectField(deleted, "product")["soft_deleted_at"] == nil {
		t.Fatalf("soft delete timestamp missing: %s", wBody(deleted))
	}
	public.expect(http.MethodGet, "/api/v1/products/"+productID, "", http.StatusNotFound)
	snapshotName, err = catalogueRepo.ReadOrderItemSnapshot(ctx, orderID)
	if err != nil || snapshotName != "Fresh Tomatoes" {
		t.Fatalf("snapshot rewritten after soft delete: name=%q err=%v", snapshotName, err)
	}
	code, mutateDeleted := otherApplicant.do(http.MethodPatch, "/api/v1/vendor/products/"+productID, `{"name":"Again"}`)
	if code != http.StatusNotFound || errorCode(mutateDeleted) != "NOT_FOUND" {
		t.Fatalf("soft-deleted product was mutable: status=%d body=%s", code, wBody(mutateDeleted))
	}
	third.expect(http.MethodPatch, "/api/v1/vendor/products/"+productID, `{"name":"Stolen"}`, http.StatusNotFound)

	var catalogueAudit int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE action LIKE 'product.%' OR action LIKE 'variant.%' OR action LIKE 'category.%'`).Scan(&catalogueAudit); err != nil {
		t.Fatalf("count catalogue audit logs: %v", err)
	}
	if catalogueAudit < 8 {
		t.Fatalf("expected audited catalogue operations, got %d", catalogueAudit)
	}
}

func objectField(payload map[string]any, key string) map[string]any {
	object, _ := dataObject(payload)[key].(map[string]any)
	return object
}

func stringField(object map[string]any, key string) string {
	value, _ := object[key].(string)
	return value
}

func arrayField(object map[string]any, key string) []any {
	values, _ := object[key].([]any)
	return values
}

func containsString(values []any, want string) bool {
	for _, v := range values {
		if s, ok := v.(string); ok && strings.EqualFold(s, want) {
			return true
		}
	}
	return false
}
