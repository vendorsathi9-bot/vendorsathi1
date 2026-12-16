package seed

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	cartrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/cart/repository"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/cart/service"
	cataloguerepo "github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/repository"
	catalogueservice "github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/config"
	customerrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/customer/repository"
	customerservice "github.com/vendorsaathi/vendorsaathi/backend/internal/customer/service"
	discoveryrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/repository"
	discoveryservice "github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/dispatch"
	identityrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/identity/repository"
	identityservice "github.com/vendorsaathi/vendorsaathi/backend/internal/identity/service"
	inventoryrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/repository"
	inventoryservice "github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/repository"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
	onboardingstorage "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/storage"
	ordersrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/repository"
	ordersservice "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/service"
	paymentsrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/payments/repository"
	paymentsservice "github.com/vendorsaathi/vendorsaathi/backend/internal/payments/service"
	reviewsrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/reviews/repository"
	reviewsservice "github.com/vendorsaathi/vendorsaathi/backend/internal/reviews/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/routing"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/storageurls"
	udhaarrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/repository"
	udhaarservice "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/weather"
)

type Config struct {
	DatasetKey     string
	DatasetVersion int
	ForceReset     bool
	SkipAssets     bool
	DemoEnvOnly    bool
}

func LoadFromEnv() Config {
	return Config{
		DatasetKey:     getEnv("SEED_DATASET_KEY", "vendorsaathi_judge_demo"),
		DatasetVersion: parseInt(getEnv("SEED_DATASET_VERSION", "2")),
		ForceReset:     getEnv("SEED_FORCE_RESET", "false") == "true",
		SkipAssets:     getEnv("SEED_SKIP_ASSETS", "false") == "true",
		DemoEnvOnly:    getEnv("SEED_DEMO_ENV_ONLY", "true") == "true",
	}
}

type Runner struct {
	DB        *sql.DB
	Cfg       config.Config
	SeedCfg   Config
	Audit     audit.Logger
	Tokens    *identityservice.TokenManager
	Identity  *identityservice.Service
	Onboard   *onboardingservice.Service
	Customer  *customerservice.Service
	Catalogue *catalogueservice.Service
	Inventory *inventoryservice.Service
	Orders    *ordersservice.Service
	Payments  *paymentsservice.Service
	Udhaar    *udhaarservice.Service
	Dispatch  *dispatch.Service
	Reviews   *reviewsservice.Service
	Weather   *weather.Client
	Routing   *routing.Client
}

func NewRunner(cfg config.Config, seedCfg Config, db *sql.DB) (*Runner, error) {
	logger := audit.Logger{DB: db}

	repo := identityrepo.NewPostgres(db)
	tokens := identityservice.NewTokenManager(cfg.JWTSigningSecret, cfg.SessionTTL)
	svc := identityservice.New(repo, tokens, logger, cfg.RefreshTTL)

	var store onboardingstorage.ObjectStore = onboardingstorage.Disabled{}
	if cfg.AgentStorageEnabled() {
		store = onboardingstorage.NewSupabase(cfg.SupabaseURL, cfg.SupabaseServiceKey, cfg.SupabaseAgentBucket)
	}
	onboardingSvc := onboardingservice.New(repository.NewPostgres(db), store, logger)

	var productStore catalogueservice.ObjectStore = onboardingstorage.Disabled{}
	if cfg.ProductStorageEnabled() {
		productStore = onboardingstorage.NewSupabase(cfg.SupabaseURL, cfg.SupabaseServiceKey, cfg.SupabaseProductBucket)
	}
	imageURLs := storageurls.New(cfg.SupabaseURL, cfg.SupabaseProductBucket)
	catalogueRepo := cataloguerepo.NewPostgres(db).WithImageURLResolver(imageURLs.PublicProductImageURL)
	catalogueSvc := catalogueservice.New(catalogueRepo, productStore, logger)

	customerRepo := customerrepo.NewPostgresRepository(db)
	customerSvc := customerservice.New(customerRepo, logger)

	var roadRouter *routing.Client
	if cfg.OSRMBaseURL != "" {
		roadRouter = &routing.Client{BaseURL: cfg.OSRMBaseURL, Profile: cfg.OSRMProfile, Timeout: cfg.OSRMRequestTimeout, MaxRetries: cfg.OSRMMaxRetries}
	}
	discoveryRepo := discoveryrepo.NewPostgresRepository(db).WithImageURLResolver(imageURLs.PublicProductImageURL).WithRouting(roadRouter)
	_ = discoveryservice.New(discoveryRepo, logger)

	cartRepo := cartrepo.NewPostgresRepository(db).WithRouting(roadRouter)
	cartSvc := service.New(cartRepo, logger)

	inventorySvc := inventoryservice.New(inventoryrepo.NewPostgres(db), logger)
	udhaarSvc := udhaarservice.New(udhaarrepo.NewPostgresRepository(db), logger)
	ordersRepo := ordersrepo.NewPostgresRepository(db)
	ordersSvc := ordersservice.New(ordersRepo, cartSvc, customerSvc, onboardingSvc, inventorySvc, udhaarSvc, logger)
	paymentsSvc := paymentsservice.New(paymentsrepo.NewPostgresRepository(db), ordersRepo, ordersSvc, &cfg, logger)
	reviewsSvc := reviewsservice.New(reviewsrepo.NewPostgres(db), logger)
	dispatchSvc := &dispatch.Service{DB: db, Audit: logger}

	var weatherClient *weather.Client
	if cfg.OpenWeatherAPIKey != "" {
		weatherClient = &weather.Client{Key: cfg.OpenWeatherAPIKey, BaseURL: cfg.OpenWeatherBaseURL, TTL: cfg.OpenWeatherCacheTTL}
	}

	return &Runner{
		DB:        db,
		Cfg:       cfg,
		SeedCfg:   seedCfg,
		Audit:     logger,
		Tokens:    tokens,
		Identity:  svc,
		Onboard:   onboardingSvc,
		Customer:  customerSvc,
		Catalogue: catalogueSvc,
		Inventory: inventorySvc,
		Orders:    ordersSvc,
		Payments:  paymentsSvc,
		Udhaar:    udhaarSvc,
		Dispatch:  dispatchSvc,
		Reviews:   reviewsSvc,
		Weather:   weatherClient,
		Routing:   roadRouter,
	}, nil
}

func (r *Runner) Run(ctx context.Context) error {
	if r.SeedCfg.DemoEnvOnly && r.Cfg.AppEnv != "demo" {
		return errors.New("seed only allowed in demo environment")
	}

	if r.SeedCfg.ForceReset {
		if err := r.Reset(ctx); err != nil {
			return fmt.Errorf("reset failed: %w", err)
		}
	}

	stages := []struct {
		name string
		fn   func(context.Context) error
	}{
		{"users", r.seedUsers},
		{"config", r.seedConfig},
		{"service_areas", r.seedServiceAreas},
		{"categories", r.seedCategories},
		{"vendors", r.seedVendors},
		{"agents", r.seedAgents},
		{"products", r.seedProducts},
		{"orders", r.seedOrders},
		{"inventory", r.seedInventory},
		{"payments", r.seedPayments},
		{"delivery", r.seedDelivery},
		{"udhaar", r.seedUdhaar},
		{"finance", r.seedFinance},
		{"reviews", r.seedReviews},
		{"audit", r.seedAudit},
		{"assistant", r.seedAssistant},
	}

	for _, stage := range stages {
		fmt.Printf("[seed] %s... ", stage.name)
		start := time.Now()
		if err := stage.fn(ctx); err != nil {
			fmt.Printf("FAILED (%v): %v\n", time.Since(start), err)
			return fmt.Errorf("stage %s: %w", stage.name, err)
		}
		fmt.Printf("OK (%v)\n", time.Since(start))
	}

	batchID := fmt.Sprintf("seed-%d", time.Now().UnixNano())
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO seed_registry (dataset_key, dataset_version, seed_batch_id, applied_by, status, notes)
		VALUES ($1, $2, $3, $4, 'applied', $5)`,
		r.SeedCfg.DatasetKey, r.SeedCfg.DatasetVersion, batchID,
		getEnv("SEED_APPLIED_BY", "seed-cli"), "demo dataset applied")
	if err != nil {
		return fmt.Errorf("record seed registry: %w", err)
	}
	fmt.Printf("[seed] registered %s v%d (%s)\n", r.SeedCfg.DatasetKey, r.SeedCfg.DatasetVersion, batchID)

	return nil
}

func (r *Runner) Verify(ctx context.Context) error {
	fmt.Println("[verify] Running seed verification...")
	checks := []struct {
		name string
		fn   func(context.Context) error
	}{
		{"environment", r.verifyEnvironment},
		{"identity", r.verifyIdentity},
		{"catalogue", r.verifyCatalogue},
		{"orders", r.verifyOrders},
		{"inventory", r.verifyInventory},
		{"payments", r.verifyPayments},
		{"delivery", r.verifyDelivery},
		{"udhaar", r.verifyUdhaar},
		{"finance", r.verifyFinance},
		{"reviews", r.verifyReviews},
		{"privacy", r.verifyPrivacy},
	}

	failed := 0
	for _, c := range checks {
		if err := c.fn(ctx); err != nil {
			fmt.Printf("  FAIL %s: %v\n", c.name, err)
			failed++
		} else {
			fmt.Printf("  PASS %s\n", c.name)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d verification checks failed", failed)
	}
	fmt.Println("[verify] All checks passed")
	return nil
}

func (r *Runner) Reset(ctx context.Context) error {
	fmt.Println("[reset] Performing demo data reset...")
	if r.Cfg.AppEnv != "demo" {
		return errors.New("reset only allowed in demo environment")
	}

	truncateOrder := []string{
		"assistant_tool_logs",
		"assistant_pending_actions",
		"assistant_messages",
		"assistant_summaries",
		"assistant_sessions",
		"reviews",
		"agent_earnings",
		"payout_batches",
		"cash_handovers",
		"delivery_requests",
		"credit_transactions",
		"vendor_customer_credit",
		"order_items",
		"order_status_events",
		"orders",
		"payments",
		"payment_webhook_events",
		"refunds",
		"inventory_events",
		"products",
		"categories",
		"vendors",
		"delivery_agents",
		"users",
		"service_pincodes",
		"agent_capacity_settings",
		"agent_earning_rates",
		"commission_settings",
		"seed_registry",
	}

	var err error
	for _, table := range truncateOrder {
		if _, err = r.DB.ExecContext(ctx, fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", table)); err != nil {
			return fmt.Errorf("truncate %s: %w", table, err)
		}
	}

	return nil
}

func (r *Runner) seedConfig(ctx context.Context) error {
	var err error
	const adminID = "11111111-1111-1111-1111-111111111111"
	if _, err = r.DB.ExecContext(ctx, `INSERT INTO commission_settings(id,basis,rate_basis_points,updated_by) VALUES(TRUE,'order_subtotal',500,$1) ON CONFLICT(id) DO NOTHING`, adminID); err != nil {
		return err
	}
	if _, err = r.DB.ExecContext(ctx, `INSERT INTO agent_capacity_settings(id,max_active_deliveries,updated_by) VALUES(TRUE,3,$1) ON CONFLICT(id) DO NOTHING`, adminID); err != nil {
		return err
	}
	if _, err = r.DB.ExecContext(ctx, `INSERT INTO agent_earning_rates(id,minimum_pay_paise,per_km_rate_paise,updated_by) VALUES(TRUE,2000,1500,$1) ON CONFLICT(id) DO NOTHING`, adminID); err != nil {
		return err
	}
	return nil
}

func (r *Runner) seedServiceAreas(ctx context.Context) error {
	var err error
	pincodes := []struct {
		Pincode string
		Active  bool
		Lat     float64
		Lon     float64
	}{
		{"560001", true, 12.9716, 77.5946},
		{"560002", true, 12.9716, 77.5946},
		{"560003", true, 12.9716, 77.5946},
		{"560004", false, 12.9716, 77.5946},
		{"560005", true, 12.9716, 77.5946},
	}

	for _, p := range pincodes {
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO service_pincodes (pincode, active, latitude, longitude, created_by)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (pincode) DO UPDATE SET active = EXCLUDED.active, latitude = EXCLUDED.latitude, longitude = EXCLUDED.longitude`,
			p.Pincode, p.Active, p.Lat, p.Lon, "11111111-1111-1111-1111-111111111111")
		if err != nil {
			return err
		}
	}

	var exists bool
	if err = r.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM delivery_pricing_configs)`).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO delivery_pricing_configs (customer_delivery_rate_paise_per_km, created_by)
			VALUES (500, '11111111-1111-1111-1111-111111111111')`)
	}
	return err
}

// demoCredential returns the password shared by every seeded persona. When
// SEED_DEMO_PASSWORD is set it is used as-is; otherwise a random password is
// generated and written to a protected local file so the demo dataset can
// still be signed into without committing plaintext credentials to source.
func demoCredential() (string, error) {
	if pw := strings.TrimSpace(os.Getenv("SEED_DEMO_PASSWORD")); pw != "" {
		return pw, nil
	}
	buf := make([]byte, 18)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	pw := base64.RawURLEncoding.EncodeToString(buf)
	path := getEnv("SEED_DEMO_CREDENTIALS_FILE", "demo_credentials.local")
	if err := os.WriteFile(path, []byte("demo password: "+pw+"\n"), 0o600); err != nil {
		return "", fmt.Errorf("write demo credentials file: %w", err)
	}
	fmt.Printf("[seed] generated demo password written to %s\n", path)
	return pw, nil
}

func (r *Runner) seedUsers(ctx context.Context) error {
	var err error
	password, err := demoCredential()
	if err != nil {
		return err
	}
	demoHash, err := identityservice.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash demo password: %w", err)
	}
	superAdmin := struct {
		ID       string
		Name     string
		Email    string
		Phone    string
		Password string
	}{
		ID:       "11111111-1111-1111-1111-111111111111",
		Name:     "Super Admin",
		Email:    "admin@vendorsaathi.demo",
		Phone:    "9999999999",
		Password: demoHash,
	}

	_, err = r.DB.ExecContext(ctx, `
		INSERT INTO users (id, name, email, phone, password_hash, email_verified_at, status, preferred_language)
		VALUES ($1, $2, $3, $4, $5, NOW(), 'active', 'en')
		ON CONFLICT (id) DO UPDATE SET password_hash = EXCLUDED.password_hash, email_verified_at = EXCLUDED.email_verified_at`,
		superAdmin.ID, superAdmin.Name, superAdmin.Email, superAdmin.Phone, superAdmin.Password)
	if err != nil {
		return err
	}

	_, err = r.DB.ExecContext(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE code = 'super_admin'
		ON CONFLICT DO NOTHING`, superAdmin.ID)
	if err != nil {
		return err
	}

	customers := []struct {
		ID       string
		Name     string
		Email    string
		Phone    string
		Password string
	}{
		{"22222222-2222-2222-2222-222222222222", "Priya Sharma", "priya@vendorsaathi.demo", "9876543210", demoHash},
		{"33333333-3333-3333-3333-333333333333", "Rajesh Kumar", "rajesh@vendorsaathi.demo", "9876543211", demoHash},
		{"44444444-4444-4444-4444-444444444444", "Anita Singh", "anita@vendorsaathi.demo", "9876543212", demoHash},
		{"55555555-5555-5555-5555-555555555555", "Vikram Patel", "vikram@vendorsaathi.demo", "9876543213", demoHash},
	}

	for _, c := range customers {
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO users (id, name, email, phone, password_hash, email_verified_at, status, preferred_language)
			VALUES ($1, $2, $3, $4, $5, NOW(), 'active', 'en')
			ON CONFLICT (id) DO UPDATE SET password_hash = EXCLUDED.password_hash, email_verified_at = EXCLUDED.email_verified_at`,
			c.ID, c.Name, c.Email, c.Phone, c.Password)
		if err != nil {
			return err
		}
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id FROM roles WHERE code = 'customer'
			ON CONFLICT DO NOTHING`, c.ID)
		if err != nil {
			return err
		}
	}

	vendors := []struct {
		ID       string
		Name     string
		Email    string
		Phone    string
		Password string
	}{
		{"66666666-6666-6666-6666-666666666666", "Krishna Murthy", "krishna@vendorsaathi.demo", "9876543214", demoHash},
		{"77777777-7777-7777-7777-777777777777", "Lakshmi Devi", "lakshmi@vendorsaathi.demo", "9876543215", demoHash},
	}

	for _, v := range vendors {
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO users (id, name, email, phone, password_hash, email_verified_at, status, preferred_language)
			VALUES ($1, $2, $3, $4, $5, NOW(), 'active', 'en')
			ON CONFLICT (id) DO UPDATE SET password_hash = EXCLUDED.password_hash, email_verified_at = EXCLUDED.email_verified_at`,
			v.ID, v.Name, v.Email, v.Phone, v.Password)
		if err != nil {
			return err
		}
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id FROM roles WHERE code = 'vendor'
			ON CONFLICT DO NOTHING`, v.ID)
		if err != nil {
			return err
		}
	}

	agents := []struct {
		ID       string
		Name     string
		Email    string
		Phone    string
		Password string
	}{
		{"88888888-8888-8888-8888-888888888888", "Arjun Reddy", "arjun@vendorsaathi.demo", "9876543216", demoHash},
		{"99999999-9999-9999-9999-999999999999", "Meera Nair", "meera@vendorsaathi.demo", "9876543217", demoHash},
	}

	for _, a := range agents {
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO users (id, name, email, phone, password_hash, email_verified_at, status, preferred_language)
			VALUES ($1, $2, $3, $4, $5, NOW(), 'active', 'en')
			ON CONFLICT (id) DO UPDATE SET password_hash = EXCLUDED.password_hash, email_verified_at = EXCLUDED.email_verified_at`,
			a.ID, a.Name, a.Email, a.Phone, a.Password)
		if err != nil {
			return err
		}
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id FROM roles WHERE code = 'delivery_agent'
			ON CONFLICT DO NOTHING`, a.ID)
		if err != nil {
			return err
		}
	}

	pending := []struct {
		ID   string
		Name string
		Mail string
		Ph   string
		Role string
	}{
		{"11111111-1111-1111-1111-111111111112", "Pending Vendor", "pending-vendor@vendorsaathi.demo", "9876543218", "vendor"},
		{"11111111-1111-1111-1111-111111111113", "Pending Agent", "pending-agent@vendorsaathi.demo", "9876543219", "delivery_agent"},
	}
	for _, u := range pending {
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO users (id, name, email, phone, password_hash, email_verified_at, status, preferred_language)
			VALUES ($1, $2, $3, $4, $5, NOW(), 'active', 'en')
			ON CONFLICT (id) DO UPDATE SET password_hash = EXCLUDED.password_hash, email_verified_at = EXCLUDED.email_verified_at`,
			u.ID, u.Name, u.Mail, u.Ph, demoHash)
		if err != nil {
			return err
		}
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id FROM roles WHERE code = $2
			ON CONFLICT DO NOTHING`, u.ID, u.Role)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *Runner) seedCategories(ctx context.Context) error {
	var err error
	categories := []struct {
		Name        string
		Slug        string
		Description string
		SortOrder   int
	}{
		{"Vegetables", "vegetables", "Fresh vegetables and greens", 10},
		{"Fruits", "fruits", "Seasonal fruits", 20},
		{"Dairy", "dairy", "Milk, curd, paneer and dairy products", 30},
		{"Groceries", "groceries", "Rice, dal, oil, spices and staples", 40},
		{"Bakery", "bakery", "Bread, biscuits and baked goods", 50},
		{"Household Essentials", "household-essentials", "Cleaning, personal care and household items", 60},
		{"Beverages", "beverages", "Water, juices, soft drinks", 70},
		{"Snacks", "snacks", "Chips, namkeen, sweets", 80},
	}

	for _, c := range categories {
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO categories (name, slug, description, sort_order, active, created_by)
			VALUES ($1, $2, $3, $4, TRUE, '11111111-1111-1111-1111-111111111111')
			ON CONFLICT (slug) DO NOTHING`,
			c.Name, c.Slug, c.Description, c.SortOrder)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) seedVendors(ctx context.Context) error {
	var err error
	vendor1 := struct {
		ID              string
		OwnerUserID     string
		BusinessName    string
		OwnerName       string
		Phone           string
		Email           string
		BusinessAddress string
		Latitude        float64
		Longitude       float64
	}{
		ID:              "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		OwnerUserID:     "66666666-6666-6666-6666-666666666666",
		BusinessName:    "Krishna's Fresh Mart",
		OwnerName:       "Krishna Murthy",
		Phone:           "9876543214",
		Email:           "krishna@vendorsaathi.demo",
		BusinessAddress: "123 MG Road, Bangalore",
		Latitude:        12.9716,
		Longitude:       77.5946,
	}

	vendor2 := struct {
		ID              string
		OwnerUserID     string
		BusinessName    string
		OwnerName       string
		Phone           string
		Email           string
		BusinessAddress string
		Latitude        float64
		Longitude       float64
	}{
		ID:              "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
		OwnerUserID:     "77777777-7777-7777-7777-777777777777",
		BusinessName:    "Lakshmi's Daily Needs",
		OwnerName:       "Lakshmi Devi",
		Phone:           "9876543215",
		Email:           "lakshmi@vendorsaathi.demo",
		BusinessAddress: "456 Brigade Road, Bangalore",
		Latitude:        12.9719,
		Longitude:       77.6101,
	}

	for _, v := range []interface{}{vendor1, vendor2} {
		vv := v.(struct {
			ID              string
			OwnerUserID     string
			BusinessName    string
			OwnerName       string
			Phone           string
			Email           string
			BusinessAddress string
			Latitude        float64
			Longitude       float64
		})
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO vendors (id, owner_user_id, business_name, owner_name, phone, email, business_address, latitude, longitude, approval_status, online_status, delivery_enabled, pickup_enabled)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'approved', 'online', TRUE, TRUE)
			ON CONFLICT (id) DO NOTHING`,
			vv.ID, vv.OwnerUserID, vv.BusinessName, vv.OwnerName, vv.Phone, vv.Email, vv.BusinessAddress, vv.Latitude, vv.Longitude)
		if err != nil {
			return err
		}
	}

	_, err = r.DB.ExecContext(ctx, `
		INSERT INTO vendors (id, owner_user_id, business_name, owner_name, phone, email, business_address, latitude, longitude, approval_status, online_status, delivery_enabled, pickup_enabled)
		VALUES ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaab', '11111111-1111-1111-1111-111111111112', 'Pending Vendor Store', 'Test Owner', '9876543218', 'pending-vendor@vendorsaathi.demo', '789 Test Street', 12.97, 77.59, 'pending_review', 'offline', FALSE, FALSE)
		ON CONFLICT (id) DO NOTHING`)
	return err
}

func (r *Runner) seedAgents(ctx context.Context) error {
	var err error
	agent1 := struct {
		ID               string
		UserID           string
		Name             string
		Phone            string
		Address          string
		LicenceNumber    string
		LicenceDocument  string
		ApprovalStatus   string
		Availability     string
		ActiveDeliveries int
	}{
		ID:               "cccccccc-cccc-cccc-cccc-cccccccccccc",
		UserID:           "88888888-8888-8888-8888-888888888888",
		Name:             "Arjun Reddy",
		Phone:            "9876543216",
		Address:          "789 Koramangala, Bangalore",
		LicenceNumber:    "KA0120240001234",
		LicenceDocument:  "agent-licences/cccccccc-cccc-cccc-cccc-cccccccccccc.pdf",
		ApprovalStatus:   "approved",
		Availability:     "available",
		ActiveDeliveries: 0,
	}

	agent2 := struct {
		ID               string
		UserID           string
		Name             string
		Phone            string
		Address          string
		LicenceNumber    string
		LicenceDocument  string
		ApprovalStatus   string
		Availability     string
		ActiveDeliveries int
	}{
		ID:               "dddddddd-dddd-dddd-dddd-dddddddddddd",
		UserID:           "99999999-9999-9999-9999-999999999999",
		Name:             "Meera Nair",
		Phone:            "9876543217",
		Address:          "321 Indiranagar, Bangalore",
		LicenceNumber:    "KA0120240001235",
		LicenceDocument:  "agent-licences/dddddddd-dddd-dddd-dddd-dddddddddddd.pdf",
		ApprovalStatus:   "approved",
		Availability:     "available",
		ActiveDeliveries: 0,
	}

	for _, a := range []interface{}{agent1, agent2} {
		aa := a.(struct {
			ID               string
			UserID           string
			Name             string
			Phone            string
			Address          string
			LicenceNumber    string
			LicenceDocument  string
			ApprovalStatus   string
			Availability     string
			ActiveDeliveries int
		})
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO delivery_agents (id, user_id, phone, address, licence_number, licence_document_key, approval_status, availability_status, active_delivery_count)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (id) DO NOTHING`,
			aa.ID, aa.UserID, aa.Phone, aa.Address, aa.LicenceNumber, aa.LicenceDocument, aa.ApprovalStatus, aa.Availability, aa.ActiveDeliveries)
		if err != nil {
			return err
		}
	}

	_, err = r.DB.ExecContext(ctx, `
		INSERT INTO delivery_agents (id, user_id, phone, address, licence_number, licence_document_key, approval_status, availability_status, active_delivery_count)
		VALUES ('dddddddd-dddd-dddd-dddd-ddddddddddde', '11111111-1111-1111-1111-111111111113', '9876543219', 'Pending Address', 'KA0120240001236', 'agent-licences/pending.pdf', 'pending_review', 'unavailable', 0)
		ON CONFLICT (id) DO NOTHING`)
	return err
}

func (r *Runner) seedProducts(ctx context.Context) error {
	var err error
	vendors := []string{"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"}
	categories := []string{"vegetables", "fruits", "dairy", "groceries", "bakery", "household-essentials", "beverages", "snacks"}

	catIDs := make(map[string]string)
	for _, slug := range categories {
		var id string
		err := r.DB.QueryRowContext(ctx, `SELECT id FROM categories WHERE slug = $1`, slug).Scan(&id)
		if err != nil {
			return err
		}
		catIDs[slug] = id
	}

	type product struct {
		VendorIdx   int
		Category    string
		Name        string
		Description string
		BasePrice   int64
		Stock       int
		Available   bool
		ImageKey    string
	}

	products := []product{
		{0, "vegetables", "Tomato", "Fresh red tomatoes", 4000, 50, true, "product_images/tomato.jpg"},
		{0, "vegetables", "Onion", "Medium onions", 3000, 100, true, "product_images/onion.jpg"},
		{0, "vegetables", "Potato", "Fresh potatoes", 2500, 80, true, "product_images/potato.jpg"},
		{0, "vegetables", "Carrot", "Fresh carrots", 3500, 40, true, "product_images/carrot.jpg"},
		{0, "fruits", "Banana", "Ripe bananas (per dozen)", 6000, 30, true, "product_images/banana.jpg"},
		{0, "fruits", "Apple", "Fresh red apples (per kg)", 18000, 20, true, "product_images/apple.jpg"},
		{0, "dairy", "Full Cream Milk", "1L fresh milk", 5500, 100, true, "product_images/milk.jpg"},
		{0, "dairy", "Curd", "Fresh curd 500g", 4000, 50, true, "product_images/curd.jpg"},
		{0, "dairy", "Paneer", "Fresh paneer 200g", 8000, 30, true, "product_images/paneer.jpg"},
		{0, "groceries", "Basmati Rice", "Premium basmati rice 5kg", 45000, 40, true, "product_images/rice.jpg"},
		{0, "groceries", "Toor Dal", "Split pigeon peas 1kg", 12000, 60, true, "product_images/dal.jpg"},
		{0, "groceries", "Sunflower Oil", "Refined sunflower oil 1L", 13000, 40, true, "product_images/oil.jpg"},
		{0, "bakery", "White Bread", "Fresh white bread 400g", 3500, 25, true, "product_images/bread.jpg"},
		{0, "bakery", "Butter Cookies", "Butter cookies 200g", 6000, 30, true, "product_images/cookies.jpg"},
		{0, "household-essentials", "Dish Wash Liquid", "500ml dish wash", 8500, 40, true, "product_images/dishwash.jpg"},
		{0, "beverages", "Mineral Water", "1L mineral water", 2000, 100, true, "product_images/water.jpg"},
		{0, "snacks", "Potato Chips", "Salted potato chips 50g", 2000, 50, true, "product_images/chips.jpg"},

		{1, "vegetables", "Spinach", "Fresh spinach bunch", 2500, 30, true, "product_images/spinach.jpg"},
		{1, "vegetables", "Cauliflower", "Fresh cauliflower", 4000, 20, true, "product_images/cauliflower.jpg"},
		{1, "fruits", "Mango", "Alphonso mangoes (per kg)", 25000, 15, true, "product_images/mango.jpg"},
		{1, "fruits", "Orange", "Fresh oranges (per kg)", 8000, 25, true, "product_images/orange.jpg"},
		{1, "dairy", "Ghee", "Pure cow ghee 500ml", 25000, 20, true, "product_images/ghee.jpg"},
		{1, "groceries", "Wheat Flour", "Whole wheat flour 5kg", 22000, 50, true, "product_images/flour.jpg"},
		{1, "groceries", "Sugar", "White sugar 1kg", 4500, 80, true, "product_images/sugar.jpg"},
		{1, "bakery", "Brown Bread", "Whole wheat bread 400g", 4000, 20, true, "product_images/brown_bread.jpg"},
		{1, "household-essentials", "Laundry Detergent", "1kg detergent powder", 18000, 30, true, "product_images/detergent.jpg"},
		{1, "beverages", "Orange Juice", "1L orange juice", 9000, 25, true, "product_images/orange_juice.jpg"},
		{1, "snacks", "Namkeen Mix", "Mixed namkeen 200g", 5000, 40, true, "product_images/namkeen.jpg"},
	}

	for i, p := range products {
		prodID := sid(fmt.Sprintf("prod-%03d", i+1))
		vendorID := vendors[p.VendorIdx]
		catID := catIDs[p.Category]

		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO products (id, vendor_id, category_id, name, description, base_price, stock_quantity, reserved_quantity, manual_availability, image_key, soft_deleted_at)
			VALUES ($1, $2, $3, $4, $5, $6::numeric/100, $7, $8, $9, $10, NULL)
			ON CONFLICT (id) DO NOTHING`,
			prodID, vendorID, catID, p.Name, p.Description, p.BasePrice, p.Stock, 0, p.Available, p.ImageKey)
		if err != nil {
			return err
		}

		if p.Name == "Full Cream Milk" {
			_, _ = r.DB.ExecContext(ctx, `
				INSERT INTO product_variants (id, product_id, label, base_price_adjustment, stock_quantity, available)
				VALUES ($1, $2, $3, $4::numeric/100, $5, $6)
				ON CONFLICT (id) DO NOTHING`,
				sid("var-"+prodID+"-1"), prodID, "500ml", 2500, 50, true)
			_, _ = r.DB.ExecContext(ctx, `
				INSERT INTO product_variants (id, product_id, label, base_price_adjustment, stock_quantity, available)
				VALUES ($1, $2, $3, $4::numeric/100, $5, $6)
				ON CONFLICT (id) DO NOTHING`,
				sid("var-"+prodID+"-2"), prodID, "2L", 9000, 20, true)
		}
		if p.Name == "White Bread" || p.Name == "Brown Bread" {
			_, _ = r.DB.ExecContext(ctx, `
				INSERT INTO product_variants (id, product_id, label, base_price_adjustment, stock_quantity, available)
				VALUES ($1, $2, $3, $4::numeric/100, $5, $6)
				ON CONFLICT (id) DO NOTHING`,
				sid("var-"+prodID+"-1"), prodID, "Small (200g)", 1500, 20, true)
		}
	}

	return nil
}

func (r *Runner) seedInventory(ctx context.Context) error {
	var err error
	_, err = r.DB.ExecContext(ctx, `
		UPDATE products SET reserved_quantity = 0`)
	if err != nil {
		return err
	}
	_, err = r.DB.ExecContext(ctx, `
		UPDATE products p SET reserved_quantity = COALESCE((
			SELECT SUM(oi.quantity)::int
			FROM order_items oi
			JOIN orders o ON o.id = oi.order_id
			WHERE oi.product_id = p.id
			  AND o.order_status IN ('accepted', 'preparing', 'ready', 'out_for_delivery')
		), 0)`)
	if err != nil {
		return err
	}
	_, err = r.DB.ExecContext(ctx, `
		INSERT INTO inventory_events (id, product_id, event_type, quantity_delta, actor_user_id, idempotency_key, metadata, created_at)
		SELECT gen_random_uuid(), p.id, 'reservation', p.reserved_quantity,
		       '11111111-1111-1111-1111-111111111111', 'seed-res-' || p.id::text, '{"source":"seed"}', NOW()
		FROM products p WHERE p.reserved_quantity > 0
		ON CONFLICT DO NOTHING`)
	return err
}

func (r *Runner) seedOrders(ctx context.Context) error {
	var err error
	customers := []string{
		"22222222-2222-2222-2222-222222222222",
		"33333333-3333-3333-3333-333333333333",
		"44444444-4444-4444-4444-444444444444",
		"55555555-5555-5555-5555-555555555555",
	}

	vendors := []string{
		"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		"bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
	}

	type Prod struct {
		ID       string
		VendorID string
		Name     string
		Price    int64
		Stock    int
	}
	var products []Prod
	for idx := 1; idx <= 26; idx++ {
		var p Prod
		err = r.DB.QueryRowContext(ctx, `
			SELECT id, vendor_id, name, (base_price*100)::bigint, stock_quantity
			FROM products WHERE id = $1 AND soft_deleted_at IS NULL`,
			sid(fmt.Sprintf("prod-%03d", idx))).Scan(&p.ID, &p.VendorID, &p.Name, &p.Price, &p.Stock)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return err
		}
		products = append(products, p)
	}

	if len(products) == 0 {
		return errors.New("no products available for seeding orders")
	}

	type orderScenario struct {
		CustomerIdx int
		VendorIdx   int
		Items       []struct {
			ProdIdx int
			Qty     int
		}
		Fulfilment    string
		Payment       string
		Status        string
		CreatedOffset time.Duration
	}

	orderScenarios := []struct {
		CustomerIdx int
		VendorIdx   int
		Items       []struct {
			ProdIdx int
			Qty     int
		}
		Fulfilment    string
		Payment       string
		Status        string
		CreatedOffset time.Duration
	}{
		{0, 0, []struct {
			ProdIdx int
			Qty     int
		}{{0, 2}, {1, 1}}, "pickup", "cash", "delivered", -7 * 24 * time.Hour},
		{1, 0, []struct {
			ProdIdx int
			Qty     int
		}{{2, 1}, {6, 2}}, "delivery", "upi", "delivered", -6 * 24 * time.Hour},
		{2, 0, []struct {
			ProdIdx int
			Qty     int
		}{{3, 3}, {4, 1}}, "pickup", "cash", "delivered", -5 * 24 * time.Hour},
		{3, 1, []struct {
			ProdIdx int
			Qty     int
		}{{16, 2}, {17, 1}}, "delivery", "upi", "delivered", -4 * 24 * time.Hour},
		{0, 1, []struct {
			ProdIdx int
			Qty     int
		}{{18, 2}, {19, 1}}, "pickup", "cash", "delivered", -3 * 24 * time.Hour},
		{1, 0, []struct {
			ProdIdx int
			Qty     int
		}{{5, 2}, {7, 1}}, "delivery", "upi", "delivered", -2 * 24 * time.Hour},
		{2, 0, []struct {
			ProdIdx int
			Qty     int
		}{{8, 1}, {9, 2}}, "pickup", "cash", "delivered", -1 * 24 * time.Hour},
		{3, 1, []struct {
			ProdIdx int
			Qty     int
		}{{20, 2}, {21, 1}}, "delivery", "upi", "delivered", -12 * time.Hour},
		{0, 0, []struct {
			ProdIdx int
			Qty     int
		}{{0, 1}, {1, 1}}, "pickup", "cash", "ready", -2 * time.Hour},
		{1, 1, []struct {
			ProdIdx int
			Qty     int
		}{{16, 1}, {17, 1}}, "delivery", "upi", "accepted", -1 * time.Hour},
		{2, 0, []struct {
			ProdIdx int
			Qty     int
		}{{2, 2}}, "pickup", "cash", "preparing", -30 * time.Minute},
		{3, 0, []struct {
			ProdIdx int
			Qty     int
		}{{6, 1}}, "delivery", "upi", "placed", -5 * time.Minute},
		{0, 1, []struct {
			ProdIdx int
			Qty     int
		}{{18, 2}}, "pickup", "cash", "rejected", -24 * time.Hour},
		{1, 0, []struct {
			ProdIdx int
			Qty     int
		}{{3, 1}}, "delivery", "upi", "timed_out", -25 * time.Hour},
		{2, 1, []struct {
			ProdIdx int
			Qty     int
		}{{19, 1}}, "pickup", "cash", "cancelled", -48 * time.Hour},
		{3, 0, []struct {
			ProdIdx int
			Qty     int
		}{{5, 2}, {7, 1}}, "delivery", "udhaar", "delivered", -72 * time.Hour},
		{0, 0, []struct {
			ProdIdx int
			Qty     int
		}{{0, 3}}, "pickup", "cash", "delivered", -96 * time.Hour},
		{1, 1, []struct {
			ProdIdx int
			Qty     int
		}{{16, 2}, {20, 1}}, "delivery", "upi", "delivered", -120 * time.Hour},
	}

	now := time.Now().UTC()
	for i, s := range orderScenarios {
		if len(s.Items) == 0 || s.Items[0].ProdIdx >= len(products) {
			continue
		}

		customerID := customers[s.CustomerIdx%len(customers)]
		vendorID := vendors[s.VendorIdx%len(vendors)]

		var subtotal int64
		items := make([]struct {
			ProdID  string
			VarID   *string
			Name    string
			Price   int64
			Qty     int
			LineTot int64
		}, len(s.Items))

		resolvedVendor := ""
		for j, item := range s.Items {
			if item.ProdIdx >= len(products) {
				continue
			}
			p := products[item.ProdIdx]
			if resolvedVendor == "" {
				resolvedVendor = p.VendorID
			}
			if p.VendorID != resolvedVendor {
				continue
			}
			lineTotal := p.Price * int64(item.Qty)
			subtotal += lineTotal
			items[j] = struct {
				ProdID  string
				VarID   *string
				Name    string
				Price   int64
				Qty     int
				LineTot int64
			}{p.ID, nil, p.Name, p.Price, item.Qty, lineTotal}
		}
		if resolvedVendor != "" {
			vendorID = resolvedVendor
		}

		if subtotal == 0 {
			continue
		}

		deliveryFee := int64(0)
		if s.Fulfilment == "delivery" {
			deliveryFee = 2000
		}
		pickupFee := int64(0)
		commissionRate := 0.05
		commissionBasis := "subtotal"
		commissionAmount := int64(float64(subtotal) * commissionRate)
		total := subtotal + deliveryFee + pickupFee

		orderID := sid(fmt.Sprintf("order-%03d", i+1))
		orderNumber := fmt.Sprintf("ORD-%06d", 1000+i+1)
		createdAt := now.Add(-s.CreatedOffset)
		var acceptedAt, readyAt, completedAt, rejectedAt, cancelledAt *time.Time

		createdAtStr := createdAt.Format(time.RFC3339)
		vendorRespExpires := createdAt.Add(10 * time.Minute).Format(time.RFC3339)
		var paymentExpires *string
		if s.Payment == "upi" {
			pe := createdAt.Add(10 * time.Minute).Format(time.RFC3339)
			paymentExpires = &pe
		}

		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO orders (id, order_number, customer_user_id, vendor_id, fulfilment_type, order_status, payment_method, payment_status,
				subtotal, delivery_fee, pickup_fee, commission_basis_snapshot, commission_rate_snapshot, commission_amount, total, currency,
				vendor_response_expires_at, payment_expires_at, accepted_at, rejected_at, ready_at, completed_at, cancelled_at,
				cancellation_reason, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
				$9::numeric/100, $10::numeric/100, $11::numeric/100, $12, $13, $14::numeric/100, $15::numeric/100, $16,
				$17, $18, $19, $20, $21, $22, $23,
				$24, $25, $26)
			ON CONFLICT (id) DO NOTHING`,
			orderID, orderNumber, customerID, vendorID, s.Fulfilment, s.Status, s.Payment, r.paymentStatusForOrder(s.Status, s.Payment),
			subtotal, deliveryFee, pickupFee, commissionBasis, commissionRate, commissionAmount, total, "INR",
			vendorRespExpires, paymentExpires, r.timePtr(acceptedAt), r.timePtr(rejectedAt), r.timePtr(readyAt),
			r.timePtr(completedAt), r.timePtr(cancelledAt),
			r.rejectionReason(s.Status), createdAtStr, now.Format(time.RFC3339))
		if err != nil {
			return err
		}

		for _, item := range items {
			if item.ProdID == "" {
				continue
			}
			_, err = r.DB.ExecContext(ctx, `
				INSERT INTO order_items (id, order_id, vendor_id, product_id, variant_id, product_name_snapshot, variant_label_snapshot, unit_price_snapshot, quantity, line_total, currency, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8::numeric/100, $9, $10::numeric/100, $11, $12)
				ON CONFLICT (id) DO NOTHING`,
				sid(fmt.Sprintf("oi-%s-%s", orderID, item.ProdID)), orderID, vendorID, item.ProdID, item.VarID,
				item.Name, nil, item.Price, item.Qty, item.LineTot, "INR", createdAtStr)
			if err != nil {
				return err
			}
		}

		fromStatus := ""
		if s.Status != "placed" {
			fromStatus = "placed"
		}
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO order_status_events (id, order_id, from_status, to_status, actor_user_id, actor_type, reason, created_at)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, 'system', $5, $6)
			ON CONFLICT DO NOTHING`,
			orderID, fromStatus, s.Status, nil, "Order placed", createdAtStr)
		if err != nil {
			return err
		}

		if s.Status == "accepted" || s.Status == "preparing" || s.Status == "ready" || s.Status == "out_for_delivery" || s.Status == "delivered" {
			at := createdAt.Add(2 * time.Minute)
			acceptedAt = &at
		}
		if s.Status == "preparing" || s.Status == "ready" || s.Status == "out_for_delivery" || s.Status == "delivered" {
			at := createdAt.Add(5 * time.Minute)
			readyAt = &at
		}
		if s.Status == "delivered" {
			at := createdAt.Add(30 * time.Minute)
			completedAt = &at
		}
		if s.Status == "rejected" {
			at := createdAt.Add(3 * time.Minute)
			rejectedAt = &at
		}
		if s.Status == "timed_out" {
			at := createdAt.Add(11 * time.Minute)
			cancelledAt = &at
		}
		if s.Status == "cancelled" {
			at := createdAt.Add(1 * time.Minute)
			cancelledAt = &at
		}

		_, err = r.DB.ExecContext(ctx, `
			UPDATE orders SET
				accepted_at = $2, rejected_at = $3, ready_at = $4, completed_at = $5,
				cancelled_at = $6, updated_at = NOW()
			WHERE id = $1`,
			orderID, r.timePtr(acceptedAt), r.timePtr(rejectedAt), r.timePtr(readyAt),
			r.timePtr(completedAt), r.timePtr(cancelledAt))
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *Runner) paymentStatusForOrder(status, method string) string {
	switch status {
	case "delivered":
		if method == "cash" || method == "udhaar" {
			return "paid"
		}
		return "paid"
	case "accepted", "preparing", "ready":
		if method == "upi" {
			return "pending"
		}
		return "not_needed"
	case "rejected", "timed_out", "cancelled":
		return "expired"
	default:
		if method == "upi" {
			return "pending"
		}
		return "not_needed"
	}
}

func (r *Runner) timePtr(t *time.Time) interface{} {
	if t == nil {
		return nil
	}
	return t.Format(time.RFC3339)
}

func (r *Runner) rejectionReason(status string) interface{} {
	if status == "rejected" {
		reason := "Vendor rejected"
		return &reason
	}
	if status == "timed_out" {
		reason := "Vendor response window expired"
		return &reason
	}
	return nil
}

func (r *Runner) seedPayments(ctx context.Context) error {
	var err error
	type payment struct {
		ID        string
		Method    string
		Status    string
		Amount    int64
		Provider  *string
		ProvOrder *string
		ProvPay   *string
	}

	orders := []struct {
		ID        string
		Method    string
		Status    string
		Amount    int64
		Provider  *string
		ProvOrder *string
		ProvPay   *string
	}{
		{sid("order-002"), "upi", "paid", 12500, strPtr("razorpay"), strPtr("order_test_002"), strPtr("pay_test_002")},
		{sid("order-004"), "upi", "paid", 18200, strPtr("razorpay"), strPtr("order_test_004"), strPtr("pay_test_004")},
		{sid("order-006"), "upi", "paid", 9500, strPtr("razorpay"), strPtr("order_test_006"), strPtr("pay_test_006")},
		{sid("order-008"), "upi", "paid", 15800, strPtr("razorpay"), strPtr("order_test_008"), strPtr("pay_test_008")},
		{sid("order-016"), "upi", "paid", 22000, strPtr("razorpay"), strPtr("order_test_016"), strPtr("pay_test_016")},
		{sid("order-018"), "upi", "paid", 14500, strPtr("razorpay"), strPtr("order_test_018"), strPtr("pay_test_018")},
	}

	for _, p := range orders {
		var provOrder, provPay, provider sql.NullString
		if p.Provider != nil {
			provider.String = *p.Provider
			provider.Valid = true
		}
		if p.ProvOrder != nil {
			provOrder.String = *p.ProvOrder
			provOrder.Valid = true
		}
		if p.ProvPay != nil {
			provPay.String = *p.ProvPay
			provPay.Valid = true
		}

		verified := false
		var verifiedAt sql.NullTime
		if p.Status == "paid" {
			verified = true
			verifiedAt.Time = time.Now().Add(-1 * time.Hour)
			verifiedAt.Valid = true
		}

		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO payments (id, order_id, method, provider, provider_order_reference, provider_payment_reference, provider_signature_verified, amount, currency, status, verified_at, expires_at, created_at, updated_at)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7::numeric/100, 'INR', $8, $9, $10, NOW(), NOW())
			ON CONFLICT DO NOTHING`,
			p.ID, p.Method, provider, provOrder, provPay, verified, p.Amount, p.Status, verifiedAt, nil)
		if err != nil {
			return err
		}

		_, _ = r.DB.ExecContext(ctx, `
			INSERT INTO payment_webhook_events (id, provider, provider_event_id, event_type, signature_valid, processing_status, payment_id, received_at, processed_at, payload_redacted)
			VALUES (gen_random_uuid(), 'razorpay', $1, 'payment.captured', TRUE, 'processed', (SELECT id FROM payments WHERE order_id = $2), NOW(), NOW(), '{}')
			ON CONFLICT DO NOTHING`,
			fmt.Sprintf("evt_test_%s", p.ID), p.ID)
	}

	return nil
}

func (r *Runner) seedDelivery(ctx context.Context) error {
	var err error
	type deliveryOrder struct {
		OrderID       string
		Fulfilment    string
		Status        string
		AgentID       *string
		Earning       int64
		AssignedAt    *time.Time
		PickedUpAt    *time.Time
		DeliveredAt   *time.Time
		FailedAt      *time.Time
		FailureReason *string
	}

	orders := []struct {
		OrderID       string
		Fulfilment    string
		Status        string
		AgentID       *string
		Earning       int64
		AssignedAt    *time.Time
		PickedUpAt    *time.Time
		DeliveredAt   *time.Time
		FailedAt      *time.Time
		FailureReason *string
	}{
		{sid("order-002"), "delivery", "delivered", strPtr("cccccccc-cccc-cccc-cccc-cccccccccccc"), 1500, timePtrDur(-6*24*time.Hour + 15*time.Minute), timePtrDur(-6*24*time.Hour + 20*time.Minute), timePtrDur(-6*24*time.Hour + 30*time.Minute), nil, nil},
		{sid("order-004"), "delivery", "delivered", strPtr("dddddddd-dddd-dddd-dddd-dddddddddddd"), 1500, timePtrDur(-6*24*time.Hour + 15*time.Minute), timePtrDur(-6*24*time.Hour + 20*time.Minute), timePtrDur(-6*24*time.Hour + 30*time.Minute), nil, nil},
		{sid("order-006"), "delivery", "delivered", strPtr("cccccccc-cccc-cccc-cccc-cccccccccccc"), 1500, timePtrDur(-5*24*time.Hour + 15*time.Minute), timePtrDur(-5*24*time.Hour + 20*time.Minute), timePtrDur(-5*24*time.Hour + 30*time.Minute), nil, nil},
		{sid("order-008"), "delivery", "delivered", strPtr("dddddddd-dddd-dddd-dddd-dddddddddddd"), 1500, timePtrDur(-4*24*time.Hour + 15*time.Minute), timePtrDur(-4*24*time.Hour + 20*time.Minute), timePtrDur(-4*24*time.Hour + 30*time.Minute), nil, nil},
		{sid("order-016"), "delivery", "delivered", strPtr("cccccccc-cccc-cccc-cccc-cccccccccccc"), 1500, timePtrDur(-3*24*time.Hour + 15*time.Minute), timePtrDur(-3*24*time.Hour + 20*time.Minute), timePtrDur(-3*24*time.Hour + 30*time.Minute), nil, nil},
		{sid("order-018"), "delivery", "delivered", strPtr("dddddddd-dddd-dddd-dddd-dddddddddddd"), 1500, timePtrDur(-2*24*time.Hour + 15*time.Minute), timePtrDur(-2*24*time.Hour + 20*time.Minute), timePtrDur(-2*24*time.Hour + 30*time.Minute), nil, nil},
		{sid("order-010"), "delivery", "assigned", strPtr("cccccccc-cccc-cccc-cccc-cccccccccccc"), 0, timePtrDur(-1 * time.Hour), nil, nil, nil, nil},
		{sid("order-011"), "delivery", "assigned", strPtr("dddddddd-dddd-dddd-dddd-dddddddddddd"), 0, timePtrDur(-30 * time.Minute), nil, nil, nil, nil},
	}

	for _, d := range orders {
		var agentID sql.NullString
		var earning sql.NullInt64
		if d.AgentID != nil {
			agentID.String = *d.AgentID
			agentID.Valid = true
		}
		if d.Earning > 0 {
			earning.Int64 = d.Earning
			earning.Valid = true
		}

		reqID := sid(fmt.Sprintf("dr-%s", d.OrderID))
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO delivery_requests (id, order_id, vendor_id, customer_user_id, distance_metres, destination_snapshot, assigned_agent_id, status, estimated_earning_paise, accept_expires_at, assigned_at, picked_up_at, delivered_at, failed_at, failure_reason, created_at, updated_at)
			SELECT $1, o.id, o.vendor_id, o.customer_user_id, 5000, '{"source":"seed"}', $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW()
			FROM orders o WHERE o.id = $2
			ON CONFLICT (id) DO NOTHING`,
			reqID, d.OrderID, agentID, d.Status, d.Earning,
			timePtr(time.Now().Add(10*time.Minute)),
			d.AssignedAt, d.PickedUpAt, d.DeliveredAt, d.FailedAt, d.FailureReason)
		if err != nil {
			return err
		}

		if d.AgentID != nil && d.Status == "delivered" {
			_, _ = r.DB.ExecContext(ctx, `
				INSERT INTO agent_earnings (request_id, agent_id, amount_paise, earned_at)
				VALUES ($1, $2, $3, NOW())
				ON CONFLICT (request_id) DO NOTHING`,
				reqID, *d.AgentID, d.Earning)

			_, _ = r.DB.ExecContext(ctx, `
				INSERT INTO cash_handovers (request_id, agent_id, vendor_id, amount, status, recorded_at, confirmed_at, confirmed_by)
				SELECT dr.id, dr.assigned_agent_id, o.vendor_id, o.total, 'confirmed', NOW(), NOW(), '11111111-1111-1111-1111-111111111111'
				FROM delivery_requests dr JOIN orders o ON o.id = dr.order_id
				WHERE dr.id = $1 AND o.payment_method = 'cash'
				ON CONFLICT (request_id) DO NOTHING`,
				reqID)
		}
	}

	return nil
}

func (r *Runner) seedUdhaar(ctx context.Context) error {
	var err error
	accounts := []struct {
		VendorIdx   int
		CustomerIdx int
		Limit       int64
		Outstanding int64
		Approved    bool
	}{
		{0, 0, 500000, 120000, true},
		{0, 1, 300000, 50000, true},
		{1, 2, 200000, 80000, true},
		{1, 3, 100000, 0, false},
	}

	for _, a := range accounts {
		vendorID := []string{"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"}[a.VendorIdx]
		customerID := []string{
			"22222222-2222-2222-2222-222222222222",
			"33333333-3333-3333-3333-333333333333",
			"44444444-4444-4444-4444-444444444444",
			"55555555-5555-5555-5555-555555555555",
		}[a.CustomerIdx]

		accID := sid(fmt.Sprintf("acc-%s-%s", vendorID, customerID))
		acctBalance := a.Outstanding
		if a.Outstanding > 0 && a.CustomerIdx == 0 {
			acctBalance -= 30000
		}
		var approvedAt sql.NullTime
		if a.Approved {
			approvedAt.Time = time.Now().Add(-7 * 24 * time.Hour)
			approvedAt.Valid = true
		}

		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO vendor_customer_credit (id, vendor_id, customer_user_id, credit_limit, outstanding_balance, approved, approved_at, approved_by, created_at, updated_at)
			VALUES ($1, $2, $3, $4::numeric/100, $5::numeric/100, $6, $7, $8, NOW(), NOW())
			ON CONFLICT (id) DO NOTHING`,
			accID, vendorID, customerID, a.Limit, acctBalance, a.Approved, approvedAt, "11111111-1111-1111-1111-111111111111")
		if err != nil {
			return err
		}

		if a.Outstanding > 0 {
			_, _ = r.DB.ExecContext(ctx, `
				INSERT INTO credit_transactions (id, credit_account_id, order_id, transaction_type, amount, balance_after, actor_user_id, reference_type, reference_id, idempotency_key, note, created_at)
				VALUES (gen_random_uuid(), $1, NULL, 'credit', $2::numeric/100, $3::numeric/100, $4, 'manual', NULL, $5, 'initial credit', NOW())
				ON CONFLICT DO NOTHING`,
				accID, a.Outstanding, a.Outstanding, "11111111-1111-1111-1111-111111111111", fmt.Sprintf("init-%s", accID))
		}

		if a.Outstanding > 0 && a.CustomerIdx == 0 {
			_, _ = r.DB.ExecContext(ctx, `
				INSERT INTO credit_transactions (id, credit_account_id, order_id, transaction_type, amount, balance_after, actor_user_id, reference_type, reference_id, idempotency_key, note, created_at)
				VALUES (gen_random_uuid(), $1, NULL, 'repayment', $2::numeric/100, $3::numeric/100, $4, 'manual', NULL, $5, 'cash repayment', NOW())
				ON CONFLICT DO NOTHING`,
				accID, 30000, a.Outstanding-30000, "11111111-1111-1111-1111-111111111111", fmt.Sprintf("repay-%s", accID))
		}
	}

	return nil
}

func (r *Runner) seedFinance(ctx context.Context) error {
	var err error
	adminID := "11111111-1111-1111-1111-111111111111"
	statuses := []string{"recorded", "approved", "draft"}

	for i, status := range statuses {
		weekStart := time.Now().AddDate(0, 0, -7*(i+1)).Truncate(24 * time.Hour)
		batchID := sid(fmt.Sprintf("batch-%d", i+1))
		weekStartStr := weekStart.Format("2006-01-02")

		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO payout_batches (id, week_start, week_end, status, total_paise, created_by, created_at, updated_at)
			VALUES ($1, $2, $2::date + 6, $3, 0, $4, NOW(), NOW())
			ON CONFLICT (id) DO NOTHING`,
			batchID, weekStartStr, status, adminID)
		if err != nil {
			return err
		}

		_, _ = r.DB.ExecContext(ctx, `
			UPDATE agent_earnings SET payout_batch_id = $1
			WHERE payout_batch_id IS NULL
			  AND earned_at >= $2::date AND earned_at < ($2::date + 7)`,
			batchID, weekStartStr)

		_, _ = r.DB.ExecContext(ctx, `
			UPDATE payout_batches SET total_paise = (
				SELECT COALESCE(SUM(amount_paise), 0) FROM agent_earnings WHERE payout_batch_id = $1
			) WHERE id = $1`, batchID)

		if status == "recorded" {
			_, _ = r.DB.ExecContext(ctx, `
				UPDATE payout_batches SET payment_reference = 'NEFT123456', updated_at = NOW() WHERE id = $1`, batchID)
		}
	}

	_, _ = r.DB.ExecContext(ctx, `
		INSERT INTO refunds (id, payment_id, order_id, amount, status, reason, provider_refund_reference, admin_actor_user_id, created_at, updated_at, completed_at)
		VALUES (gen_random_uuid(),
			(SELECT id FROM payments WHERE order_id = $1 LIMIT 1),
			$1, 20000::numeric/100, 'requested', 'Customer requested partial refund', NULL,
			$2, NOW(), NOW(), NULL)
		ON CONFLICT DO NOTHING`, sid("order-002"), adminID)

	return nil
}

func (r *Runner) seedReviews(ctx context.Context) error {
	var err error
	type review struct {
		OrderID    string
		CustomerID string
		VendorID   string
		ProductID  *string
		Rating     int
		Text       string
		Status     string
	}

	reviews := []struct {
		OrderID    string
		CustomerID string
		VendorID   string
		ProductID  *string
		Rating     int
		Text       string
		Status     string
	}{
		{sid("order-001"), "22222222-2222-2222-2222-222222222222", "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", strPtr(sid("prod-001")), 5, "Excellent quality tomatoes!", "published"},
		{sid("order-002"), "33333333-3333-3333-3333-333333333333", "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", nil, 4, "Good service, fast delivery", "published"},
		{sid("order-003"), "44444444-4444-4444-4444-444444444444", "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", strPtr(sid("prod-006")), 5, "Fresh milk and curd", "published"},
		{sid("order-004"), "55555555-5555-5555-5555-555555555555", "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", nil, 4, "Fast delivery, good packaging", "published"},
		{sid("order-005"), "22222222-2222-2222-2222-222222222222", "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", strPtr(sid("prod-018")), 5, "Fresh spinach", "published"},
		{sid("order-006"), "33333333-3333-3333-3333-333333333333", "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", nil, 3, "Average", "published"},
		{sid("order-008"), "55555555-5555-5555-5555-555555555555", "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", strPtr(sid("prod-021")), 4, "Good ghee", "published"},
		{sid("order-007"), "44444444-4444-4444-4444-444444444444", "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", strPtr(sid("prod-020")), 2, "Stale bread", "removed"},
	}

	for _, rv := range reviews {
		var prodID sql.NullString
		if rv.ProductID != nil {
			prodID.String = *rv.ProductID
			prodID.Valid = true
		}

		var moderatedBy sql.NullString
		var moderatedAt sql.NullTime
		if rv.Status == "removed" {
			moderatedBy.String = "11111111-1111-1111-1111-111111111111"
			moderatedBy.Valid = true
			moderatedAt.Time = time.Now().Add(-1 * time.Hour)
			moderatedAt.Valid = true
		}

		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO reviews (id, customer_user_id, vendor_id, product_id, order_id, rating, review_text, status, created_at, moderated_by, moderated_at)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, NOW(), $8, $9)
			ON CONFLICT DO NOTHING`,
			rv.CustomerID, rv.VendorID, prodID, rv.OrderID, rv.Rating, rv.Text, rv.Status, moderatedBy, moderatedAt)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) seedAudit(ctx context.Context) error {
	var err error
	type auditEvent struct {
		ActorID   string
		ActorType string
		Action    string
		Entity    string
		EntityID  string
		Reason    string
		Before    string
		After     string
	}

	events := []struct {
		ActorID   string
		ActorType string
		Action    string
		Entity    string
		EntityID  string
		Reason    string
		Before    string
		After     string
	}{
		{"11111111-1111-1111-1111-111111111111", "admin", "vendor.approve", "vendor", "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", "Approved by super admin", `{"status":"pending_review"}`, `{"status":"approved"}`},
		{"11111111-1111-1111-1111-111111111111", "admin", "agent.approve", "delivery_agent", "cccccccc-cccc-cccc-cccc-cccccccccccc", "Approved by super admin", `{"status":"pending_review"}`, `{"status":"approved"}`},
		{"66666666-6666-6666-6666-666666666666", "vendor", "order.accept", "order", "order-002", "", `{}`, `{"status":"accepted"}`},
		{"66666666-6666-6666-6666-666666666666", "vendor", "order.ready", "order", "order-002", "", `{}`, `{"status":"ready"}`},
		{"88888888-8888-8888-8888-888888888888", "agent", "delivery.pickup", "delivery_request", "dr-order-002", "", `{}`, `{"status":"picked_up"}`},
		{"88888888-8888-8888-8888-888888888888", "agent", "delivery.deliver", "delivery_request", "dr-order-002", "", `{}`, `{"status":"delivered"}`},
		{"11111111-1111-1111-1111-111111111111", "admin", "commission.settings.updated", "commission_settings", "", "Updated commission rate", `{"basis":"order_subtotal","rate_basis_points":500}`, `{"basis":"order_subtotal","rate_basis_points":500}`},
		{"11111111-1111-1111-1111-111111111111", "admin", "review.remove", "review", "review-removed-1", "Inappropriate content", `{"status":"published"}`, `{"status":"removed"}`},
		{"11111111-1111-1111-1111-111111111111", "admin", "customer.status.updated", "user", "55555555-5555-5555-5555-555555555555", "Suspended for policy violation", `{"status":"active"}`, `{"status":"suspended"}`},
	}

	for _, e := range events {
		var before, after sql.NullString
		if e.Before != "" {
			before.String = e.Before
			before.Valid = true
		}
		if e.After != "" {
			after.String = e.After
			after.Valid = true
		}

		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO audit_logs (actor_user_id, actor_type, action, entity_type, entity_id, reason, before_data, after_data, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
			ON CONFLICT DO NOTHING`,
			e.ActorID, e.ActorType, e.Action, e.Entity, refID(e.EntityID), e.Reason, before, after)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) seedAssistant(ctx context.Context) error {
	var err error
	sessions := []struct {
		ID           string
		UserID       string
		Role         string
		LanguageHint string
		Status       string
	}{
		{"as-001", "66666666-6666-6666-6666-666666666666", "vendor", "kn", "active"},
		{"as-002", "77777777-7777-7777-7777-777777777777", "vendor", "en", "active"},
		{"as-003", "66666666-6666-6666-6666-666666666666", "vendor", "kn-en", "closed"},
	}

	for _, s := range sessions {
		_, err = r.DB.ExecContext(ctx, `
			INSERT INTO assistant_sessions (id, user_id, role_snapshot, language_hint, status, created_at, updated_at, last_activity_at)
			VALUES ($1, $2, $3, $4, $5, NOW(), NOW(), NOW())
			ON CONFLICT (id) DO NOTHING`,
			s.ID, s.UserID, s.Role, s.LanguageHint, s.Status)
		if err != nil {
			return err
		}

		if s.ID == "as-001" {
			msgs := []struct {
				Role      string
				Content   string
				Lang      string
				InputType string
			}{
				{"user", "ಇವತ್ತು.tomato ಎಷ್ಟು stock ಇದೆ?", "kn", "speech"},
				{"assistant", "Tomato stock: 50 units", "kn", "text"},
				{"user", "stock update ಮಾಡಿ 30ಕ್ಕೆ", "kn", "speech"},
				{"assistant", "Stock updated to 30 units", "kn", "text"},
			}
			for i, m := range msgs {
				_, _ = r.DB.ExecContext(ctx, `
					INSERT INTO assistant_messages (id, session_id, user_id, message_role, input_type, content, language, created_at)
					VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
					ON CONFLICT DO NOTHING`,
					fmt.Sprintf("am-%s-%d", s.ID, i+1), s.ID, s.UserID, m.Role, m.InputType, m.Content, m.Lang)
			}
		}
	}

	_, _ = r.DB.ExecContext(ctx, `
		INSERT INTO assistant_tool_logs (id, session_id, message_id, user_id, tool_name, argument_digest, execution_status, idempotency_key, started_at, completed_at)
		VALUES (gen_random_uuid(), 'as-001', 'am-as-001-3', '66666666-6666-6666-6666-666666666666', 'update_stock', '{"product_id":"prod-001","stock_quantity":30}', 'success', 'confirm-as-001-tc1', NOW(), NOW())
		ON CONFLICT DO NOTHING`)

	_, _ = r.DB.ExecContext(ctx, `
		INSERT INTO assistant_pending_actions (id, session_id, user_id, tool_name, validated_arguments, human_summary, status, idempotency_key, expires_at, created_at)
		VALUES ('pa-001', 'as-002', '77777777-7777-7777-7777-777777777777', 'update_stock', '{"product_id":"prod-016","stock_quantity":25}', 'Update Spinach stock to 25', 'pending', 'confirm-as-002-tc1', NOW() + INTERVAL '5 minutes', NOW())
		ON CONFLICT DO NOTHING`)

	return nil
}

func strPtr(s string) *string               { return &s }
func timePtr(t time.Time) *time.Time        { return &t }
func timePtrDur(d time.Duration) *time.Time { t := time.Now().Add(d); return &t }

func sid(key string) string {
	sum := md5.Sum([]byte(key))
	b := sum[:]
	b[6] = (b[6] & 0x0f) | 0x30
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func refID(s string) interface{} {
	if s == "" {
		return nil
	}
	if len(s) == 36 {
		return s
	}
	return sid(s)
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func parseInt(s string) int {
	var n int
	fmt.Sscanf(s, "%d", &n)
	return n
}

func (r *Runner) verifyEnvironment(ctx context.Context) error {
	var appEnv string
	appEnv = os.Getenv("APP_ENV")
	if appEnv != "demo" {
		return fmt.Errorf("APP_ENV is %s, expected demo", appEnv)
	}
	return nil
}

func (r *Runner) verifyIdentity(ctx context.Context) error {
	var err error
	var count int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM users u
		JOIN user_roles ur ON ur.user_id = u.id
		JOIN roles r ON r.id = ur.role_id
		WHERE r.code = 'super_admin' AND u.id = '11111111-1111-1111-1111-111111111111'`).Scan(&count)
	if err != nil || count != 1 {
		return errors.New("super admin not found")
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM users u
		JOIN user_roles ur ON ur.user_id = u.id
		JOIN roles r ON r.id = ur.role_id
		WHERE r.code = 'customer'`).Scan(&count)
	if err != nil || count < 3 {
		return fmt.Errorf("expected at least 3 customers, got %d", count)
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM users u
		JOIN user_roles ur ON ur.user_id = u.id
		JOIN roles r ON r.id = ur.role_id
		WHERE r.code = 'vendor'`).Scan(&count)
	if err != nil || count < 2 {
		return fmt.Errorf("expected at least 2 vendors, got %d", count)
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM users u
		JOIN user_roles ur ON ur.user_id = u.id
		JOIN roles r ON r.id = ur.role_id
		WHERE r.code = 'delivery_agent'`).Scan(&count)
	if err != nil || count < 2 {
		return fmt.Errorf("expected at least 2 agents, got %d", count)
	}

	// Demo personas must be able to sign in with the real authentication flow,
	// so every seeded account needs a valid argon2id hash rather than a
	// placeholder string.
	var badHashes int
	if err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM users
		WHERE email LIKE '%@vendorsaathi.demo' AND password_hash NOT LIKE '$argon2id$%'`).Scan(&badHashes); err != nil {
		return err
	}
	if badHashes > 0 {
		return fmt.Errorf("%d demo accounts have non-login password hashes", badHashes)
	}

	return nil
}

func (r *Runner) verifyCatalogue(ctx context.Context) error {
	var err error
	var count int

	err = r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM categories WHERE active = TRUE`).Scan(&count)
	if err != nil || count < 5 {
		return fmt.Errorf("expected at least 5 active categories, got %d", count)
	}

	err = r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM products WHERE soft_deleted_at IS NULL`).Scan(&count)
	if err != nil || count < 16 {
		return fmt.Errorf("expected at least 16 active products, got %d", count)
	}

	var invalid int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM products p
		LEFT JOIN vendors v ON v.id = p.vendor_id
		LEFT JOIN categories c ON c.id = p.category_id
		WHERE p.soft_deleted_at IS NULL AND (v.id IS NULL OR c.id IS NULL)`).Scan(&invalid)
	if err != nil || invalid > 0 {
		return fmt.Errorf("found %d products with invalid vendor or category", invalid)
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM products WHERE image_key LIKE '/%' OR image_key LIKE 'C:\\%' OR image_key LIKE '~/%'`).Scan(&invalid)
	if err != nil || invalid > 0 {
		return fmt.Errorf("found %d products with local filesystem image paths", invalid)
	}

	return nil
}

func (r *Runner) verifyOrders(ctx context.Context) error {
	var err error
	var count int

	err = r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM orders`).Scan(&count)
	if err != nil || count < 15 {
		return fmt.Errorf("expected at least 15 orders, got %d", count)
	}

	var invalid int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM orders o
		LEFT JOIN users cu ON cu.id = o.customer_user_id
		LEFT JOIN vendors v ON v.id = o.vendor_id
		WHERE cu.id IS NULL OR v.id IS NULL`).Scan(&invalid)
	if err != nil || invalid > 0 {
		return fmt.Errorf("found %d orders with invalid customer or vendor", invalid)
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM order_items oi
		LEFT JOIN orders o ON o.id = oi.order_id
		LEFT JOIN products p ON p.id = oi.product_id
		WHERE o.id IS NULL OR p.id IS NULL`).Scan(&invalid)
	if err != nil || invalid > 0 {
		return fmt.Errorf("found %d order items with invalid order or product", invalid)
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM orders o
		LEFT JOIN order_status_events ose ON ose.order_id = o.id
		WHERE ose.id IS NULL`).Scan(&invalid)
	if err != nil || invalid > 0 {
		return fmt.Errorf("found %d orders without status events", invalid)
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM orders
		WHERE (order_status = 'delivered' AND payment_method = 'upi' AND payment_status NOT IN ('paid', 'refunded'))
		   OR (order_status = 'delivered' AND payment_method = 'cash' AND payment_status != 'paid')
		   OR (order_status = 'accepted' AND payment_method = 'upi' AND payment_status NOT IN ('pending', 'paid'))
		   OR (order_status IN ('rejected', 'timed_out', 'cancelled') AND payment_method = 'upi' AND payment_status != 'expired')`).Scan(&invalid)
	if err != nil || invalid > 0 {
		return fmt.Errorf("found %d orders with invalid status/payment combinations", invalid)
	}

	return nil
}

func (r *Runner) verifyInventory(ctx context.Context) error {
	var err error
	var invalid int

	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM products
		WHERE reserved_quantity > stock_quantity
		   OR stock_quantity < 0
		   OR reserved_quantity < 0`).Scan(&invalid)
	if err != nil || invalid > 0 {
		return fmt.Errorf("found %d products with invalid stock/reserved quantities", invalid)
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM products p
		WHERE p.reserved_quantity != (
			SELECT COALESCE(SUM(oi.quantity), 0)
			FROM order_items oi
			JOIN orders o ON o.id = oi.order_id
			WHERE oi.product_id = p.id
			  AND o.order_status IN ('accepted', 'preparing', 'ready', 'out_for_delivery')
			  AND o.vendor_id = p.vendor_id
		)`).Scan(&invalid)
	if err != nil || invalid > 0 {
		return fmt.Errorf("found %d products with mismatched reserved quantities", invalid)
	}

	var eventCount int
	err = r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM inventory_events`).Scan(&eventCount)
	if err != nil || eventCount == 0 {
		return errors.New("no inventory events found")
	}

	return nil
}

func (r *Runner) verifyPayments(ctx context.Context) error {
	var err error
	var count int

	err = r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM payments WHERE method = 'upi' AND status = 'paid'`).Scan(&count)
	if err != nil || count == 0 {
		return errors.New("no paid UPI payments found")
	}

	var fake int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM payments
		WHERE provider = 'razorpay' AND provider_order_reference = 'fake' AND status = 'paid'`).Scan(&fake)
	if err != nil || fake > 0 {
		return fmt.Errorf("found %d payments with fake provider references", fake)
	}

	var missing int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM payments p
		LEFT JOIN payment_webhook_events pwe ON pwe.payment_id = p.id AND pwe.signature_valid = TRUE
		WHERE p.method = 'upi' AND p.status = 'paid' AND pwe.id IS NULL`).Scan(&missing)
	if err != nil || missing > 0 {
		return fmt.Errorf("found %d paid UPI payments without valid webhook events", missing)
	}

	return nil
}

func (r *Runner) verifyDelivery(ctx context.Context) error {
	var err error
	var count int

	err = r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM delivery_requests`).Scan(&count)
	if err != nil || count == 0 {
		return errors.New("no delivery requests found")
	}

	var duplicate int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM (
			SELECT assigned_agent_id FROM delivery_requests
			WHERE assigned_agent_id IS NOT NULL AND status IN ('assigned', 'picked_up')
			GROUP BY assigned_agent_id HAVING COUNT(*) > 1
		) t`).Scan(&duplicate)
	if err != nil || duplicate > 0 {
		return fmt.Errorf("found %d agents with duplicate active delivery assignments", duplicate)
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM delivery_agents da
		WHERE da.availability_status = 'available'
		  AND da.active_delivery_count >= (SELECT max_active_deliveries FROM agent_capacity_settings WHERE id = TRUE)`).Scan(&count)
	if err != nil || count > 0 {
		return fmt.Errorf("found %d agents exceeding active delivery cap", count)
	}

	var oldLocations int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM delivery_agents
		WHERE latest_location_at IS NOT NULL AND latest_location_at < NOW() - INTERVAL '1 hour'`).Scan(&oldLocations)
	if err != nil || oldLocations > 0 {
		return fmt.Errorf("found %d old GPS locations (should be purged)", oldLocations)
	}

	var mismatch int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM agent_earnings ae
		LEFT JOIN delivery_requests dr ON dr.id = ae.request_id
		WHERE dr.status != 'delivered'`).Scan(&mismatch)
	if err != nil || mismatch > 0 {
		return fmt.Errorf("found %d earnings for non-delivered requests", mismatch)
	}

	return nil
}

func (r *Runner) verifyUdhaar(ctx context.Context) error {
	var err error
	var mismatch int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM vendor_customer_credit vcc
		WHERE vcc.outstanding_balance != (
			SELECT COALESCE(SUM(
				CASE ct.transaction_type
					WHEN 'credit' THEN ct.amount::bigint
					WHEN 'repayment' THEN -ct.amount::bigint
					WHEN 'reversal' THEN -ct.amount::bigint
					ELSE 0
				END
			), 0)
			FROM credit_transactions ct
			WHERE ct.credit_account_id = vcc.id
		)`).Scan(&mismatch)
	if err != nil || mismatch > 0 {
		return fmt.Errorf("found %d credit accounts with mismatched balances", mismatch)
	}

	var exceeded int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM vendor_customer_credit
		WHERE approved = TRUE AND outstanding_balance > credit_limit`).Scan(&exceeded)
	if err != nil || exceeded > 0 {
		return fmt.Errorf("found %d credit accounts exceeding limit", exceeded)
	}

	var noLedger int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM vendor_customer_credit vcc
		WHERE vcc.outstanding_balance > 0
		  AND NOT EXISTS (SELECT 1 FROM credit_transactions ct WHERE ct.credit_account_id = vcc.id)`).Scan(&noLedger)
	if err != nil || noLedger > 0 {
		return fmt.Errorf("found %d credit accounts without ledger entries", noLedger)
	}

	return nil
}

func (r *Runner) verifyFinance(ctx context.Context) error {
	var err error
	var mismatch int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM orders
		WHERE order_status = 'delivered'
		  AND (commission_amount*100)::bigint != ROUND(
			  (CASE commission_basis_snapshot
				WHEN 'total_order_amount' THEN total
				ELSE subtotal
			   END)*100*commission_rate_snapshot)::bigint`).Scan(&mismatch)
	if err != nil || mismatch > 0 {
		return fmt.Errorf("found %d orders with mismatched commission", mismatch)
	}

	var invalid int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM cash_handovers ch
		JOIN delivery_requests dr ON dr.id = ch.request_id
		JOIN orders o ON o.id = dr.order_id
		WHERE o.payment_method != 'cash'
		   OR ch.amount != o.total
		   OR (ch.status = 'confirmed' AND o.payment_status != 'paid')`).Scan(&invalid)
	if err != nil || invalid > 0 {
		return fmt.Errorf("found %d invalid cash handovers", invalid)
	}

	var payoutMismatch int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM payout_batches b
		WHERE b.status <> 'cancelled'
		  AND b.total_paise <> COALESCE((
			SELECT SUM(e.amount_paise) FROM agent_earnings e WHERE e.payout_batch_id = b.id
		), 0)`).Scan(&payoutMismatch)
	if err != nil || payoutMismatch > 0 {
		return fmt.Errorf("found %d payout batches with mismatched totals", payoutMismatch)
	}

	return nil
}

func (r *Runner) verifyReviews(ctx context.Context) error {
	var err error
	var invalid int

	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM reviews r
		JOIN orders o ON o.id = r.order_id
		WHERE o.order_status != 'delivered'`).Scan(&invalid)
	if err != nil || invalid > 0 {
		return fmt.Errorf("found %d reviews on non-delivered orders", invalid)
	}

	var dup int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM (
			SELECT order_id FROM reviews WHERE product_id IS NULL
			GROUP BY order_id HAVING COUNT(*) > 1
		) t`).Scan(&dup)
	if err != nil || dup > 0 {
		return fmt.Errorf("found %d orders with duplicate vendor reviews", dup)
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM (
			SELECT order_id, product_id FROM reviews WHERE product_id IS NOT NULL
			GROUP BY order_id, product_id HAVING COUNT(*) > 1
		) t`).Scan(&dup)
	if err != nil || dup > 0 {
		return fmt.Errorf("found %d orders with duplicate product reviews", dup)
	}

	return nil
}

func (r *Runner) verifyPrivacy(ctx context.Context) error {
	var err error
	var sensitive int
	err = r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM assistant_messages
		WHERE content ~* '(password|otp|secret|token|api[_-]?key|credit[_-]?card|pan|aadhaar)'`).Scan(&sensitive)
	if err != nil || sensitive > 0 {
		return fmt.Errorf("found %d assistant messages with potential sensitive data", sensitive)
	}

	return nil
}

func (r *Runner) Status(ctx context.Context) error {
	fmt.Println("[status] Checking dataset status...")

	var dsKey, dsVer string
	err := r.DB.QueryRowContext(ctx, `
		SELECT dataset_key, dataset_version FROM seed_registry
		ORDER BY applied_at DESC LIMIT 1`).Scan(&dsKey, &dsVer)
	if err == sql.ErrNoRows {
		fmt.Println("No seed registry found")
	} else if err != nil {
		return err
	} else {
		fmt.Printf("Dataset: %s v%s\n", dsKey, dsVer)
	}

	tables := []string{
		"users", "categories", "products", "orders", "order_items",
		"payments", "delivery_requests", "vendor_customer_credit",
		"reviews", "audit_logs", "assistant_sessions",
	}
	for _, t := range tables {
		var c int
		r.DB.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s", t)).Scan(&c)
		fmt.Printf("  %s: %d\n", t, c)
	}

	return nil
}
