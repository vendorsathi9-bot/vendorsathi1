package main

import (
	"bytes"
	"context"
	"crypto/sha1"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/config"
	identityservice "github.com/vendorsaathi/vendorsaathi/backend/internal/identity/service"
	onboardingstorage "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/storage"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/platform/postgres"
)

type account struct {
	Name, Role, Email, Password, App, Scenario, Status, UserID string
}

func main() {
	dryRun := flag.Bool("dry-run", false, "print planned actions only")
	flag.Parse()
	cfg := minimalConfig()
	if cfg.DatabaseURL == "" || cfg.SupabaseURL == "" || cfg.SupabaseServiceKey == "" {
		fmt.Fprintln(os.Stderr, "config: DATABASE_URL, SUPABASE_URL and SUPABASE_SERVICE_ROLE_KEY are required")
		os.Exit(1)
	}
	db, err := postgres.OpenWithSettings(cfg.DatabaseURL, 5, 30*time.Minute)
	if err != nil {
		fmt.Fprintln(os.Stderr, "db:", err)
		os.Exit(1)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	r := &runner{db: db, cfg: cfg, dryRun: *dryRun, now: time.Now()}
	if err := r.run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
	fmt.Println("SUPABASE_DEMO_SEED_OK")
}

func minimalConfig() config.Config {
	return config.Config{
		DatabaseURL:           strings.TrimSpace(strings.Trim(os.Getenv("DATABASE_URL"), "\"")),
		SupabaseURL:           strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/"),
		SupabaseServiceKey:    strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY")),
		SupabaseProductBucket: strings.TrimSpace(getenv("SUPABASE_STORAGE_PRODUCT_BUCKET", "product-images")),
		SupabaseAgentBucket:   strings.TrimSpace(getenv("SUPABASE_STORAGE_AGENT_BUCKET", "agent-licences-private")),
	}
}
func getenv(k, def string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	return v
}

type runner struct {
	db     *sql.DB
	cfg    config.Config
	dryRun bool
	now    time.Time
	store  *onboardingstorage.Supabase
	creds  []account
}

func (r *runner) run(ctx context.Context) error {
	r.store = onboardingstorage.NewSupabase(r.cfg.SupabaseURL, r.cfg.SupabaseServiceKey, r.cfg.SupabaseProductBucket)
	// ensure storage bucket exists (idempotent; best-effort). Buckets may already exist.
	if !r.dryRun {
		if err := r.ensureBucket(ctx, r.cfg.SupabaseProductBucket, true); err != nil {
			fmt.Println("[seed] bucket ensure warning:", err)
		}
	}
	password := "Demo@12345" // deterministic test password; documented in local credentials file
	// USERS
	fmt.Println("[seed] users:admin")
	adminID, err := r.ensureUser(ctx, "VS Demo Super Admin", "admin.demo@vendorsaathi.test", "9000000001", "super_admin", password, "active")
	if err != nil {
		return fmt.Errorf("admin: %w", err)
	}
	r.creds = append(r.creds, account{Name: "VS Demo Super Admin", Role: "super_admin", Email: "admin.demo@vendorsaathi.test", Password: password, App: "Admin Dashboard", Scenario: "All admin modules/platform oversight", Status: "active", UserID: adminID})

	fmt.Println("[seed] users:customers")
	// Customers (12)
	customers := []struct {
		name, email, phone, scenario, status string
		withAddress                          bool
	}{
		{"Aarav Nair", "customer.new@vendorsaathi.test", "9100000001", "New customer, no orders", "active", false},
		{"Diya Sharma", "customer.emptycart@vendorsaathi.test", "9100000002", "Customer with empty cart context/no orders", "active", true},
		{"Kabir Singh", "customer.cart@vendorsaathi.test", "9100000003", "Customer with active cart-like browsing history and address", "active", true},
		{"Meera Iyer", "customer.active@vendorsaathi.test", "9100000004", "Customer with active/placed orders", "active", true},
		{"Rohan Patil", "customer.completed@vendorsaathi.test", "9100000005", "Customer with completed delivered orders and reviews", "active", true},
		{"Sana Khan", "customer.cancelled@vendorsaathi.test", "9100000006", "Customer with cancelled/rejected orders", "active", true},
		{"Ishaan Verma", "customer.pendingpayment@vendorsaathi.test", "9100000007", "Customer with pending payment order", "active", true},
		{"Ananya Rao", "customer.paid@vendorsaathi.test", "9100000008", "Customer with successful test payment record", "active", true},
		{"Vivaan Joshi", "customer.failedpayment@vendorsaathi.test", "9100000009", "Customer with failed/expired payment record", "active", true},
		{"Pooja Kulkarni", "customer.udhaar@vendorsaathi.test", "9100000010", "Customer with Udhaar balance and ledger entries", "active", true},
		{"Nikhil Das", "customer.udhaarzero@vendorsaathi.test", "9100000011", "Customer with zero Udhaar balance", "active", true},
		{"Ritika Menon", "customer.multiaddress@vendorsaathi.test", "9100000012", "Customer with multiple address scenarios represented by primary address + profile usage", "active", true},
	}
	customerIDs := map[string]string{}
	for _, c := range customers {
		id, err := r.ensureUser(ctx, c.name, c.email, c.phone, "customer", password, c.status)
		if err != nil {
			return err
		}
		customerIDs[c.email] = id
		if c.withAddress {
			if err := r.ensureAddress(ctx, id, c.name); err != nil {
				return err
			}
		}
		r.creds = append(r.creds, account{Name: c.name, Role: "customer", Email: c.email, Password: password, App: "Customer Android App", Scenario: c.scenario, Status: c.status, UserID: id})
	}
	fmt.Println("[seed] users:vendors")
	// Vendors (8)
	vendors := []struct {
		name, email, phone, biz, status, online string
		delivery, pickup                        bool
		scenario                                string
	}{
		{"Lakshmi Gowda", "vendor.online@vendorsaathi.test", "9200000001", "Lakshmi Fresh Mart", "approved", "online", true, true, "Online vendor, delivery+pickup, active catalogue"},
		{"Manoj Shetty", "vendor.offline@vendorsaathi.test", "9200000002", "Shetty Daily Needs", "approved", "offline", true, true, "Offline vendor"},
		{"Farah Begum", "vendor.delivery@vendorsaathi.test", "9200000003", "Begum Fruit Corner", "approved", "online", true, false, "Delivery-only vendor"},
		{"Harish Reddy", "vendor.pickup@vendorsaathi.test", "9200000004", "Reddy Kirana Store", "approved", "online", false, true, "Pickup-only vendor"},
		{"Sunita Desai", "vendor.both@vendorsaathi.test", "9200000005", "Desai Grocery Hub", "approved", "online", true, true, "Delivery and pickup vendor with orders"},
		{"Prakash Jain", "vendor.lowstock@vendorsaathi.test", "9200000006", "Jain Veg Basket", "approved", "online", true, true, "Low-stock products"},
		{"Kiran More", "vendor.unavailable@vendorsaathi.test", "9200000007", "More Snack Centre", "approved", "online", true, true, "Unavailable/out-of-stock products"},
		{"Imran Qureshi", "vendor.orders@vendorsaathi.test", "9200000008", "Qureshi Provision Store", "approved", "online", true, true, "Incoming/active/completed orders and Udhaar activity"},
	}
	vendorIDs := map[string]string{} // email -> vendors.id
	vendorOwnerIDs := map[string]string{}
	for i, v := range vendors {
		uid, err := r.ensureUser(ctx, v.name, v.email, v.phone, "vendor", password, "active")
		if err != nil {
			return err
		}
		vendorOwnerIDs[v.email] = uid
		vid, err := r.ensureVendor(ctx, uid, v)
		if err != nil {
			return err
		}
		vendorIDs[v.email] = vid
		_ = i
		r.creds = append(r.creds, account{Name: v.name, Role: "vendor", Email: v.email, Password: password, App: "Vendor/Agent Android App (vendor role)", Scenario: v.scenario, Status: v.status + "/" + v.online, UserID: uid})
	}
	fmt.Println("[seed] users:agents")
	// Agents (6)
	agents := []struct{ name, email, phone, status, avail, scenario string }{
		{"Suresh Naik", "agent.pending@vendorsaathi.test", "9300000001", "pending_review", "unavailable", "Pending approval agent"},
		{"Neha Patil", "agent.available@vendorsaathi.test", "9300000002", "approved", "available", "Approved and available"},
		{"Arjun Bhat", "agent.unavailable@vendorsaathi.test", "9300000003", "approved", "unavailable", "Approved but unavailable"},
		{"Deepa Hegde", "agent.tasks@vendorsaathi.test", "9300000004", "approved", "available", "Agent with available/accepted tasks"},
		{"Ravi Kumar", "agent.active@vendorsaathi.test", "9300000005", "approved", "available", "Agent with active delivery and earnings"},
		{"Salma Shaikh", "agent.completed@vendorsaathi.test", "9300000006", "approved", "available", "Agent with completed deliveries, earnings, pending cash handover"},
	}
	agentIDs := map[string]string{} // email -> delivery_agents.id
	agentUserIDs := map[string]string{}
	for _, a := range agents {
		uid, err := r.ensureUser(ctx, a.name, a.email, a.phone, "delivery_agent", password, "active")
		if err != nil {
			return err
		}
		agentUserIDs[a.email] = uid
		aid, err := r.ensureAgent(ctx, uid, a)
		if err != nil {
			return err
		}
		agentIDs[a.email] = aid
		r.creds = append(r.creds, account{Name: a.name, Role: "delivery_agent", Email: a.email, Password: password, App: "Vendor/Agent Android App (agent role)", Scenario: a.scenario, Status: a.status + "/" + a.avail, UserID: uid})
	}

	fmt.Println("[seed] config")
	if err := r.ensureConfig(ctx, adminID); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	fmt.Println("[seed] service-area")
	if err := r.ensureServiceArea(ctx, adminID); err != nil {
		return fmt.Errorf("service-area: %w", err)
	}

	fmt.Println("[seed] categories")
	// Categories + images
	catIDs, catImageKeys, err := r.ensureCategories(ctx, adminID)
	if err != nil {
		return fmt.Errorf("categories: %w", err)
	}
	fmt.Println("[seed] products")
	// Products for vendors
	productIDs, err := r.ensureProducts(ctx, vendorIDs, catIDs, catImageKeys)
	if err != nil {
		return fmt.Errorf("products: %w", err)
	}
	fmt.Println("[seed] orders")
	// Orders / payments / delivery / udhaar / reviews / status events
	if err := r.ensureOrdersAndFlows(ctx, adminID, customerIDs, vendorIDs, agentIDs, productIDs); err != nil {
		return fmt.Errorf("orders: %w", err)
	}

	// write credentials file
	if !r.dryRun {
		if err := os.MkdirAll("local_backups", 0o755); err != nil {
			return err
		}
		var b strings.Builder
		b.WriteString("VendorSaathi Test Credentials\n")
		b.WriteString("Generated: " + r.now.Format(time.RFC3339) + "\n")
		b.WriteString("Project: qvvbtcilchxatrppssoo (Supabase)\n")
		b.WriteString("NOTE: Contains test account passwords only. No DB/Supabase/JWT/Razorpay secrets.\n\n")
		for _, c := range r.creds {
			fmt.Fprintf(&b, "Name: %s\nRole: %s\nEmail: %s\nPassword: %s\nApp: %s\nScenario: %s\nStatus: %s\nUserID: %s\n---\n", c.Name, c.Role, c.Email, c.Password, c.App, c.Scenario, c.Status, c.UserID)
		}
		if err := os.WriteFile("local_backups/VendorSaathi_TEST_CREDENTIALS.txt", []byte(b.String()), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func (r *runner) ensureBucket(ctx context.Context, bucket string, public bool) error {
	// list buckets
	body, status, err := r.sbRequest(ctx, http.MethodGet, "/storage/v1/bucket", nil, "")
	if err != nil {
		return err
	}
	if status == 200 {
		var buckets []map[string]any
		if json.Unmarshal(body, &buckets) == nil {
			for _, b := range buckets {
				if fmt.Sprint(b["id"]) == bucket {
					return nil
				}
			}
		}
	}
	payload := map[string]any{"id": bucket, "name": bucket, "public": public}
	b, _ := json.Marshal(payload)
	_, status, err = r.sbRequest(ctx, http.MethodPost, "/storage/v1/bucket", bytes.NewReader(b), "application/json")
	if err != nil {
		return err
	}
	if status == 200 || status == 201 || status == 409 {
		return nil
	}
	// try update
	_, status2, err2 := r.sbRequest(ctx, http.MethodPut, "/storage/v1/bucket/"+bucket, bytes.NewReader(b), "application/json")
	if err2 != nil {
		return err2
	}
	if status2 >= 200 && status2 < 300 {
		return nil
	}
	return fmt.Errorf("bucket create failed: %d", status)
}

func normalizeProjectBase(baseURL string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	for _, suffix := range []string{"/rest/v1", "/storage/v1", "/auth/v1"} {
		if strings.HasSuffix(base, suffix) {
			base = strings.TrimRight(strings.TrimSuffix(base, suffix), "/")
		}
	}
	return base
}
func storageBase(projectURL string) string {
	base := normalizeProjectBase(projectURL)
	if strings.Contains(base, ".supabase.co") && !strings.Contains(base, ".storage.supabase.co") {
		base = strings.Replace(base, ".supabase.co", ".storage.supabase.co", 1)
	}
	return base
}

func (r *runner) sbRequest(ctx context.Context, method, path string, body io.Reader, contentType string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, method, storageBase(r.cfg.SupabaseURL)+path, body)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+r.cfg.SupabaseServiceKey)
	req.Header.Set("apikey", r.cfg.SupabaseServiceKey)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	return b, resp.StatusCode, nil
}

func (r *runner) ensureUser(ctx context.Context, name, email, phone, role, password, status string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var id string
	lookupErr := r.db.QueryRowContext(ctx, `SELECT id FROM users WHERE lower(email)=lower($1)`, email).Scan(&id)
	if lookupErr != nil && lookupErr != sql.ErrNoRows {
		return "", lookupErr
	}
	hash, err := identityservice.HashPassword(password)
	if err != nil {
		return "", err
	}
	if lookupErr == sql.ErrNoRows {
		if r.dryRun {
			return "dry-run-" + email, nil
		}
		err = r.db.QueryRowContext(ctx, `INSERT INTO users(name,email,phone,password_hash,email_verified_at,status,preferred_language) VALUES($1,$2,$3,$4,NOW(),$5,'en') RETURNING id`, name, email, phone, hash, status).Scan(&id)
		if err != nil {
			return "", fmt.Errorf("insert user %s: %w", email, err)
		}
	} else {
		if r.dryRun {
			return id, nil
		}
		if _, err := r.db.ExecContext(ctx, `UPDATE users SET name=$2, phone=$3, password_hash=$4, status=$5, email_verified_at=COALESCE(email_verified_at,NOW()), updated_at=NOW() WHERE id=$1`, id, name, phone, hash, status); err != nil {
			return "", fmt.Errorf("update user %s: %w", email, err)
		}
	}
	// role
	if id == "" {
		return "", fmt.Errorf("empty user id for %s", email)
	}
	fmt.Println("[seed] user", email, "id", id)
	_, err = r.db.ExecContext(ctx, `INSERT INTO user_roles(user_id,role_id) SELECT $1,r.id FROM roles r WHERE r.code=$2 AND NOT EXISTS (SELECT 1 FROM user_roles ur WHERE ur.user_id=$1 AND ur.role_id=r.id AND ur.revoked_at IS NULL)`, id, role)
	if err != nil {
		return "", fmt.Errorf("role %s for %s: %w", role, email, err)
	}
	_, err = r.db.ExecContext(ctx, `INSERT INTO auth_identities(user_id,provider,provider_subject,provider_email)
		SELECT $1,'password',NULL,$2
		WHERE NOT EXISTS (SELECT 1 FROM auth_identities ai WHERE ai.user_id=$1 AND ai.provider='password')`, id, email)
	if err != nil {
		return "", fmt.Errorf("auth_identity %s: %w", email, err)
	}
	if role == "customer" {
		_, err = r.db.ExecContext(ctx, `INSERT INTO customer_profiles(user_id) VALUES($1) ON CONFLICT (user_id) DO NOTHING`, id)
		if err != nil {
			return "", fmt.Errorf("customer_profile %s: %w", email, err)
		}
	}
	return id, nil
}

func (r *runner) ensureAddress(ctx context.Context, userID, name string) error {
	if r.dryRun {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO customer_addresses (customer_user_id, house_building, street, locality, city, state, pincode)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (customer_user_id) DO UPDATE SET house_building=EXCLUDED.house_building, street=EXCLUDED.street, locality=EXCLUDED.locality, city=EXCLUDED.city, state=EXCLUDED.state, pincode=EXCLUDED.pincode, updated_at=NOW()`,
		userID, "12, "+name+" Residency", "MG Road", "Indiranagar", "Bengaluru", "Karnataka", "560001")
	return err
}

func (r *runner) ensureVendor(ctx context.Context, ownerID string, v struct {
	name, email, phone, biz, status, online string
	delivery, pickup                        bool
	scenario                                string
}) (string, error) {
	var id string
	err := r.db.QueryRowContext(ctx, `SELECT id FROM vendors WHERE owner_user_id=$1`, ownerID).Scan(&id)
	if err != nil && err != sql.ErrNoRows {
		return "", err
	}
	lat := 12.9716 + float64(len(v.email)%10)*0.001
	lon := 77.5946 + float64(len(v.phone)%10)*0.001
	if err == sql.ErrNoRows {
		if r.dryRun {
			return "dry-vendor-" + ownerID, nil
		}
		err = r.db.QueryRowContext(ctx, `INSERT INTO vendors(owner_user_id,business_name,owner_name,phone,email,business_address,latitude,longitude,approval_status,online_status,delivery_enabled,pickup_enabled) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id`,
			ownerID, v.biz, v.name, v.phone, v.email, "Shop 1, 100 Feet Road, Indiranagar, Bengaluru 560038", lat, lon, v.status, v.online, v.delivery, v.pickup).Scan(&id)
		if err != nil {
			return "", err
		}
	} else if !r.dryRun {
		_, err = r.db.ExecContext(ctx, `UPDATE vendors SET business_name=$2,owner_name=$3,phone=$4,email=$5,business_address=$6,latitude=$7,longitude=$8,approval_status=$9,online_status=$10,delivery_enabled=$11,pickup_enabled=$12,updated_at=NOW() WHERE id=$1`, id, v.biz, v.name, v.phone, v.email, "Shop 1, 100 Feet Road, Indiranagar, Bengaluru 560038", lat, lon, v.status, v.online, v.delivery, v.pickup)
		if err != nil {
			return "", err
		}
	}
	return id, nil
}

func (r *runner) ensureAgent(ctx context.Context, userID string, a struct{ name, email, phone, status, avail, scenario string }) (string, error) {
	var id string
	err := r.db.QueryRowContext(ctx, `SELECT id FROM delivery_agents WHERE user_id=$1`, userID).Scan(&id)
	if err != nil && err != sql.ErrNoRows {
		return "", err
	}
	licence := "KA-DEMO-" + strings.ToUpper(a.phone[len(a.phone)-4:])
	docKey := "seed/agent-licences/" + licence + ".txt"
	lat := 12.9750
	lon := 77.5900
	if err == sql.ErrNoRows {
		if r.dryRun {
			return "dry-agent-" + userID, nil
		}
		err = r.db.QueryRowContext(ctx, `INSERT INTO delivery_agents(user_id,phone,address,licence_number,licence_document_key,approval_status,availability_status,active_delivery_count,latest_latitude,latest_longitude,latest_location_at,latest_location_recorded_at) VALUES($1,$2,$3,$4,$5,$6,$7,0,$8,$9,NOW(),NOW()) RETURNING id`,
			userID, a.phone, "Bengaluru, Karnataka", licence, docKey, a.status, a.avail, lat, lon).Scan(&id)
		if err != nil {
			return "", err
		}
	} else if !r.dryRun {
		_, err = r.db.ExecContext(ctx, `UPDATE delivery_agents SET phone=$2,address=$3,licence_number=$4,licence_document_key=$5,approval_status=$6,availability_status=$7,latest_latitude=$8,latest_longitude=$9,updated_at=NOW() WHERE id=$1`, id, a.phone, "Bengaluru, Karnataka", licence, docKey, a.status, a.avail, lat, lon)
		if err != nil {
			return "", err
		}
	}
	// ensure storage doc exists as placeholder private-ish object (not exposed as public product key)
	return id, nil
}

func (r *runner) ensureConfig(ctx context.Context, adminID string) error {
	if r.dryRun {
		return nil
	}
	if _, err := r.db.ExecContext(ctx, `INSERT INTO commission_settings(id,basis,rate_basis_points,updated_by) VALUES(TRUE,'order_subtotal',500,$1) ON CONFLICT(id) DO NOTHING`, adminID); err != nil {
		return err
	}
	if _, err := r.db.ExecContext(ctx, `INSERT INTO agent_capacity_settings(id,max_active_deliveries,updated_by) VALUES(TRUE,3,$1) ON CONFLICT(id) DO NOTHING`, adminID); err != nil {
		return err
	}
	if _, err := r.db.ExecContext(ctx, `INSERT INTO agent_earning_rates(id,minimum_pay_paise,per_km_rate_paise,updated_by) VALUES(TRUE,2000,1500,$1) ON CONFLICT(id) DO NOTHING`, adminID); err != nil {
		return err
	}
	return nil
}

func (r *runner) ensureServiceArea(ctx context.Context, adminID string) error {
	if r.dryRun {
		return nil
	}
	for _, p := range []struct {
		p        string
		lat, lon float64
	}{{"560001", 12.9716, 77.5946}, {"560038", 12.9784, 77.6408}, {"560034", 12.9352, 77.6245}} {
		if _, err := r.db.ExecContext(ctx, `INSERT INTO service_pincodes(pincode,active,created_by,latitude,longitude) VALUES($1,true,$2,$3,$4) ON CONFLICT(pincode) DO UPDATE SET active=true, latitude=EXCLUDED.latitude, longitude=EXCLUDED.longitude, updated_by=EXCLUDED.created_by, updated_at=NOW()`, p.p, adminID, p.lat, p.lon); err != nil {
			return err
		}
	}
	var exists bool
	if err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM delivery_pricing_configs)`).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		_, err := r.db.ExecContext(ctx, `INSERT INTO delivery_pricing_configs(customer_delivery_rate_paise_per_km,created_by) VALUES(500,$1)`, adminID)
		return err
	}
	return nil
}

func (r *runner) ensureCategories(ctx context.Context, adminID string) (map[string]string, map[string]string, error) {
	cats := []struct {
		slug, name string
		order      int
		image      string
	}{
		{"fruits", "Fruits", 10, "category-fruits.webp"},
		{"vegetables", "Vegetables", 20, "category-vegetables.webp"},
		{"grains", "Grains & Staples", 30, "category-grains.webp"},
		{"dairy", "Dairy", 40, "category-dairy.webp"},
		{"snacks", "Snacks", 50, "category-snacks.webp"},
		{"essentials", "Household Essentials", 60, "category-essentials.webp"},
	}
	ids := map[string]string{}
	imageKeys := map[string]string{}
	for _, c := range cats {
		var id string
		err := r.db.QueryRowContext(ctx, `SELECT id FROM categories WHERE slug=$1`, c.slug).Scan(&id)
		if err != nil && err != sql.ErrNoRows {
			return nil, nil, err
		}
		if err == sql.ErrNoRows {
			if r.dryRun {
				ids[c.slug] = "dry"
				continue
			}
			err = r.db.QueryRowContext(ctx, `INSERT INTO categories(name,slug,description,active,sort_order,created_by) VALUES($1,$2,$3,true,$4,$5) RETURNING id`, c.name, c.slug, c.name+" for daily needs", c.order, adminID).Scan(&id)
			if err != nil {
				return nil, nil, err
			}
		} else if !r.dryRun {
			if _, err := r.db.ExecContext(ctx, `UPDATE categories SET name=$2,active=true,sort_order=$3,updated_by=$4,updated_at=NOW() WHERE id=$1`, id, c.name, c.order, adminID); err != nil {
				return nil, nil, err
			}
		}
		ids[c.slug] = id
		key := "supplied/category/" + c.image
		imageKeys[c.slug] = key
		if !r.dryRun {
			if err := r.uploadLocalAsset(ctx, filepath.Join("product_images", c.image), key, "image/webp"); err != nil {
				return nil, nil, fmt.Errorf("upload category %s: %w", c.slug, err)
			}
		}
	}
	return ids, imageKeys, nil
}

func resolveLocalPath(localPath string) string {
	candidates := []string{localPath, filepath.Join("..", localPath), filepath.Join("../..", localPath)}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return localPath
}

func (r *runner) uploadLocalAsset(ctx context.Context, localPath, objectKey, contentType string) error {
	localPath = resolveLocalPath(localPath)
	b, err := os.ReadFile(localPath)
	if err != nil {
		return err
	}
	s := onboardingstorage.NewSupabase(r.cfg.SupabaseURL, r.cfg.SupabaseServiceKey, r.cfg.SupabaseProductBucket)
	return s.PutOverwrite(ctx, objectKey, b, contentType)
}

func detUUID(seed string) string {
	// deterministic UUID-like v5-ish format from sha1; not crypto-sensitive.
	h := sha1Sum([]byte("vendorsaathi-demo:" + seed))
	// set version 5 and variant bits
	h[6] = (h[6] & 0x0f) | 0x50
	h[8] = (h[8] & 0x3f) | 0x80
	b := h[:16]
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func sha1Sum(b []byte) []byte {
	// small local sha1 to avoid extra imports? easier use crypto/sha1
	h := sha1.New()
	h.Write(b)
	return h.Sum(nil)
}

type productSeed struct {
	ID, VendorEmail, Category, Name, Desc string
	Price                                 string
	Stock                                 int
	Available                             bool
	ImageFile                             string
}

// demoProductSeeds is the authoritative demo catalogue mapping. A product
// with an owner-supplied photograph in product_images/ must reference that
// asset; only the three demo products with no supplied photograph keep a
// generated placeholder. Keeping this mapping here prevents reseeding from
// silently replacing real photographs with generated graphics again.
func demoProductSeeds() []productSeed {
	return []productSeed{
		{ID: detUUID("p-tomato"), VendorEmail: "vendor.online@vendorsaathi.test", Category: "vegetables", Name: "Fresh Tomatoes", Desc: "Farm fresh tomatoes, 1 kg pack.", Price: "40.00", Stock: 120, Available: true, ImageFile: "product-tomato.webp"},
		{ID: detUUID("p-onion"), VendorEmail: "vendor.online@vendorsaathi.test", Category: "vegetables", Name: "Onions", Desc: "Clean red onions, 1 kg.", Price: "35.00", Stock: 80, Available: true, ImageFile: "product-onion.webp"},
		{ID: detUUID("p-banana"), VendorEmail: "vendor.delivery@vendorsaathi.test", Category: "fruits", Name: "Banana Bunch", Desc: "Ripe bananas, 1 dozen.", Price: "60.00", Stock: 50, Available: true, ImageFile: "product-banana.webp"},
		{ID: detUUID("p-apple"), VendorEmail: "vendor.delivery@vendorsaathi.test", Category: "fruits", Name: "Kashmiri Apples", Desc: "Crisp apples, 1 kg.", Price: "180.00", Stock: 30, Available: true, ImageFile: "product-apple.webp"},
		{ID: detUUID("p-rice"), VendorEmail: "vendor.both@vendorsaathi.test", Category: "grains", Name: "Sona Masoori Rice", Desc: "Premium rice, 5 kg bag.", Price: "320.00", Stock: 40, Available: true, ImageFile: "product-rice.webp"},
		{ID: detUUID("p-atta"), VendorEmail: "vendor.both@vendorsaathi.test", Category: "grains", Name: "Whole Wheat Atta", Desc: "Stone-ground atta, 5 kg.", Price: "260.00", Stock: 25, Available: true, ImageFile: "product-wheat-flour.webp"},
		{ID: detUUID("p-milk"), VendorEmail: "vendor.pickup@vendorsaathi.test", Category: "dairy", Name: "Toned Milk", Desc: "Fresh toned milk, 1 litre.", Price: "54.00", Stock: 60, Available: true, ImageFile: "product-milk.webp"},
		{ID: detUUID("p-curd"), VendorEmail: "vendor.pickup@vendorsaathi.test", Category: "dairy", Name: "Curd Cup", Desc: "Thick curd, 500 g.", Price: "45.00", Stock: 35, Available: true, ImageFile: "product-curd.webp"},
		{ID: detUUID("p-biscuits"), VendorEmail: "vendor.orders@vendorsaathi.test", Category: "snacks", Name: "Butter Biscuits", Desc: "Crunchy family pack biscuits.", Price: "30.00", Stock: 100, Available: true, ImageFile: "product-biscuits.webp"},
		{ID: detUUID("p-chips"), VendorEmail: "vendor.orders@vendorsaathi.test", Category: "snacks", Name: "Masala Chips", Desc: "Spicy potato chips, 200 g.", Price: "20.00", Stock: 90, Available: true, ImageFile: "product-namkeen.webp"},
		{ID: detUUID("p-soap"), VendorEmail: "vendor.orders@vendorsaathi.test", Category: "essentials", Name: "Bath Soap Pack", Desc: "Gentle bath soap, pack of 4.", Price: "120.00", Stock: 70, Available: true, ImageFile: "product-soap.webp"},
		{ID: detUUID("p-detergent"), VendorEmail: "vendor.orders@vendorsaathi.test", Category: "essentials", Name: "Detergent Powder", Desc: "Laundry detergent, 1 kg.", Price: "95.00", Stock: 55, Available: true, ImageFile: "product-detergent.webp"},
		// low stock: no owner-supplied eggs or oil photograph exists
		{ID: detUUID("p-eggs"), VendorEmail: "vendor.lowstock@vendorsaathi.test", Category: "dairy", Name: "Farm Eggs", Desc: "Egg tray, 12 pcs.", Price: "78.00", Stock: 3, Available: true, ImageFile: "generated/eggs.webp"},
		{ID: detUUID("p-oil"), VendorEmail: "vendor.lowstock@vendorsaathi.test", Category: "grains", Name: "Sunflower Oil", Desc: "Cooking oil, 1 litre.", Price: "145.00", Stock: 2, Available: true, ImageFile: "generated/oil.webp"},
		// unavailable: no owner-supplied bread photograph exists
		{ID: detUUID("p-mango"), VendorEmail: "vendor.unavailable@vendorsaathi.test", Category: "fruits", Name: "Alphonso Mango", Desc: "Seasonal mangoes, 1 kg.", Price: "250.00", Stock: 0, Available: false, ImageFile: "product-mango.webp"},
		{ID: detUUID("p-bread"), VendorEmail: "vendor.unavailable@vendorsaathi.test", Category: "snacks", Name: "Brown Bread", Desc: "Whole wheat bread loaf.", Price: "50.00", Stock: 0, Available: false, ImageFile: "generated/bread.webp"},
		// extra for more coverage
		{ID: detUUID("p-carrot"), VendorEmail: "vendor.online@vendorsaathi.test", Category: "vegetables", Name: "Carrots", Desc: "Fresh carrots, 500 g.", Price: "28.00", Stock: 45, Available: true, ImageFile: "product-carrot.webp"},
		{ID: detUUID("p-dal"), VendorEmail: "vendor.both@vendorsaathi.test", Category: "grains", Name: "Toor Dal", Desc: "Protein-rich dal, 1 kg.", Price: "160.00", Stock: 35, Available: true, ImageFile: "product-toor-dal.webp"},
	}
}

func (r *runner) ensureProducts(ctx context.Context, vendorIDs map[string]string, catIDs map[string]string, catImageKeys map[string]string) (map[string]string, error) {
	// ensure local generated images exist
	genDir := filepath.Join("product_images", "generated")
	if err := os.MkdirAll(genDir, 0o755); err != nil {
		return nil, err
	}
	seeds := demoProductSeeds()
	ids := map[string]string{}
	for _, p := range seeds {
		vendorID := vendorIDs[p.VendorEmail]
		catID := catIDs[p.Category]
		if vendorID == "" || catID == "" {
			return nil, fmt.Errorf("missing vendor/category for %s", p.Name)
		}
		// generate image file if missing
		local := resolveLocalPath(filepath.Join("product_images", p.ImageFile))
		if err := ensureGeneratedImage(local, p.Name, p.Category); err != nil {
			return nil, err
		}
		key := "supplied/product/" + filepath.Base(local)
		if !r.dryRun {
			if err := r.uploadLocalAsset(ctx, local, key, "image/webp"); err != nil {
				return nil, fmt.Errorf("upload product %s: %w", p.Name, err)
			}
			// upsert by deterministic id
			_, err := r.db.ExecContext(ctx, `
				INSERT INTO products(id,vendor_id,category_id,name,description,base_price,stock_quantity,reserved_quantity,manual_availability,image_key)
				VALUES($1,$2,$3,$4,$5,$6,$7,0,$8,$9)
				ON CONFLICT (id) DO UPDATE SET vendor_id=EXCLUDED.vendor_id,category_id=EXCLUDED.category_id,name=EXCLUDED.name,description=EXCLUDED.description,base_price=EXCLUDED.base_price,stock_quantity=EXCLUDED.stock_quantity,manual_availability=EXCLUDED.manual_availability,image_key=EXCLUDED.image_key,updated_at=NOW()`,
				p.ID, vendorID, catID, p.Name, p.Desc, p.Price, p.Stock, p.Available, key)
			if err != nil {
				return nil, fmt.Errorf("upsert product %s: %w", p.Name, err)
			}
		}
		ids[p.ID] = p.ID
	}
	return ids, nil
}

func ensureGeneratedImage(path, name, category string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// generate via python PIL for simplicity
	script := `from PIL import Image,ImageDraw,ImageFont
import sys
path,name,cat=sys.argv[1],sys.argv[2],sys.argv[3]
colors={'fruits':(255,244,225),'vegetables':(232,248,232),'grains':(250,244,228),'dairy':(235,244,255),'snacks':(255,240,236),'essentials':(240,240,245)}
bg=colors.get(cat,(245,245,245))
img=Image.new('RGB',(800,800),bg)
d=ImageDraw.Draw(img)
# simple shapes
for i in range(0,800,80):
    d.line((i,0,i,800),fill=(0,0,0,15))
    d.line((0,i,800,i),fill=(0,0,0,15))
d.rectangle((80,180,720,620),outline=(80,80,80),width=4,fill=(255,255,255))
try:
    font=ImageFont.truetype('/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf',44)
    font2=ImageFont.truetype('/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf',28)
except:
    font=ImageFont.load_default(); font2=font
d.text((400,340),name,fill=(30,30,30),anchor='mm',font=font)
d.text((400,400),cat.title(),fill=(90,90,90),anchor='mm',font=font2)
d.text((400,700),'VendorSaathi Demo Product',fill=(120,120,120),anchor='mm',font=font2)
img.save(path,'WEBP',quality=85,method=6)
`
	cmd := exec.Command("python3", "-c", script, path, name, category)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("generate image %s: %v: %s", path, err, string(out))
	}
	return nil
}

func (r *runner) ensureOrdersAndFlows(ctx context.Context, adminID string, customerIDs, vendorIDs, agentIDs, productIDs map[string]string) error {
	if r.dryRun {
		return nil
	}
	// helper IDs
	cust := func(email string) string { return customerIDs[email] }
	vendor := func(email string) string { return vendorIDs[email] }
	agent := func(email string) string { return agentIDs[email] }
	prod := func(key string) string { return detUUID(key) }

	// Product price lookup by deterministic IDs used above
	type pinfo struct {
		vendorID, name string
		price          string
	}
	products := map[string]pinfo{
		prod("p-tomato"):    {vendor("vendor.online@vendorsaathi.test"), "Fresh Tomatoes", "40.00"},
		prod("p-onion"):     {vendor("vendor.online@vendorsaathi.test"), "Onions", "35.00"},
		prod("p-banana"):    {vendor("vendor.delivery@vendorsaathi.test"), "Banana Bunch", "60.00"},
		prod("p-apple"):     {vendor("vendor.delivery@vendorsaathi.test"), "Kashmiri Apples", "180.00"},
		prod("p-rice"):      {vendor("vendor.both@vendorsaathi.test"), "Sona Masoori Rice", "320.00"},
		prod("p-atta"):      {vendor("vendor.both@vendorsaathi.test"), "Whole Wheat Atta", "260.00"},
		prod("p-milk"):      {vendor("vendor.pickup@vendorsaathi.test"), "Toned Milk", "54.00"},
		prod("p-curd"):      {vendor("vendor.pickup@vendorsaathi.test"), "Curd Cup", "45.00"},
		prod("p-biscuits"):  {vendor("vendor.orders@vendorsaathi.test"), "Butter Biscuits", "30.00"},
		prod("p-chips"):     {vendor("vendor.orders@vendorsaathi.test"), "Masala Chips", "20.00"},
		prod("p-soap"):      {vendor("vendor.orders@vendorsaathi.test"), "Bath Soap Pack", "120.00"},
		prod("p-detergent"): {vendor("vendor.orders@vendorsaathi.test"), "Detergent Powder", "95.00"},
		prod("p-eggs"):      {vendor("vendor.lowstock@vendorsaathi.test"), "Farm Eggs", "78.00"},
		prod("p-oil"):       {vendor("vendor.lowstock@vendorsaathi.test"), "Sunflower Oil", "145.00"},
		prod("p-carrot"):    {vendor("vendor.online@vendorsaathi.test"), "Carrots", "28.00"},
		prod("p-dal"):       {vendor("vendor.both@vendorsaathi.test"), "Toor Dal", "160.00"},
	}

	createOrder := func(key, customerEmail, vendorEmail, fulfilment, status, payMethod, payStatus string, items []struct {
		pid string
		qty int
	}, deliveryFee, pickupFee string, expiresVendor, expiresPay *time.Time, accepted, ready, completed, cancelled, failed *time.Time, cancelReason *string) error {
		oid := detUUID("order-" + key)
		vid := vendor(vendorEmail)
		cid := cust(customerEmail)
		if vid == "" || cid == "" {
			return fmt.Errorf("missing customer/vendor for order %s", key)
		}
		// subtotal
		subtotalPaise := 0
		for _, it := range items {
			pi := products[it.pid]
			subtotalPaise += paise(pi.price) * it.qty
		}
		delPaise := paise(deliveryFee)
		pickPaise := paise(pickupFee)
		total := subtotalPaise + delPaise + pickPaise
		commissionBasis := "order_subtotal"
		commissionRate := "5.00"
		commissionPaise := (subtotalPaise * 5) / 100
		orderNo := "VS-DEMO-" + strings.ToUpper(key)
		dsnap := sql.NullString{}
		dist := sql.NullInt64{}
		if fulfilment == "delivery" {
			dsnap = sql.NullString{String: `{"house_building":"12","street":"MG Road","locality":"Indiranagar","city":"Bengaluru","state":"Karnataka","pincode":"560001"}`, Valid: true}
			dist = sql.NullInt64{Int64: 3200, Valid: true}
		}
		_, err := r.db.ExecContext(ctx, `
			INSERT INTO orders(id,order_number,customer_user_id,vendor_id,fulfilment_type,order_status,payment_method,payment_status,subtotal,delivery_fee,pickup_fee,commission_basis_snapshot,commission_rate_snapshot,commission_amount,total,currency,vendor_response_expires_at,payment_expires_at,accepted_at,rejected_at,ready_at,completed_at,cancelled_at,failed_at,cancellation_reason,delivery_distance_metres,delivery_address_snapshot,created_at,updated_at)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,($9::numeric/100),($10::numeric/100),($11::numeric/100),$12,$13,($14::numeric/100),($15::numeric/100),'INR',$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26::jsonb,NOW(),NOW())
			ON CONFLICT (id) DO UPDATE SET order_status=EXCLUDED.order_status,payment_status=EXCLUDED.payment_status,payment_method=EXCLUDED.payment_method,accepted_at=EXCLUDED.accepted_at,rejected_at=EXCLUDED.rejected_at,ready_at=EXCLUDED.ready_at,completed_at=EXCLUDED.completed_at,cancelled_at=EXCLUDED.cancelled_at,failed_at=EXCLUDED.failed_at,cancellation_reason=EXCLUDED.cancellation_reason,payment_expires_at=EXCLUDED.payment_expires_at,vendor_response_expires_at=EXCLUDED.vendor_response_expires_at,updated_at=NOW()`,
			oid, orderNo, cid, vid, fulfilment, status, payMethod, payStatus, subtotalPaise, delPaise, pickPaise, commissionBasis, commissionRate, commissionPaise, total, expiresVendor, expiresPay, accepted, nilTime(ready == nil && cancelled != nil), ready, completed, cancelled, failed, cancelReason, dist, dsnap)
		if err != nil {
			return fmt.Errorf("order %s: %w", key, err)
		}
		// replace items/status events/payments idempotently for deterministic demo orders
		if _, err := r.db.ExecContext(ctx, `DELETE FROM order_items WHERE order_id=$1`, oid); err != nil {
			return err
		}
		for idx, it := range items {
			pi := products[it.pid]
			line := paise(pi.price) * it.qty
			itemID := detUUID("orderitem-" + key + "-" + fmt.Sprint(idx))
			_, err := r.db.ExecContext(ctx, `INSERT INTO order_items(id,order_id,vendor_id,product_id,product_name_snapshot,unit_price_snapshot,quantity,line_total,currency) VALUES($1,$2,$3,$4,$5,($6::numeric/100),$7,($8::numeric/100),'INR')`,
				itemID, oid, vid, it.pid, pi.name, paise(pi.price), it.qty, line)
			if err != nil {
				return err
			}
		}
		// status event
		evID := detUUID("orderevt-" + key + "-" + status)
		_, err = r.db.ExecContext(ctx, `INSERT INTO order_status_events(id,order_id,from_status,to_status,actor_user_id,actor_type,reason) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (id) DO NOTHING`,
			evID, oid, nil, status, adminID, "system", "Demo seeded status")
		if err != nil {
			return err
		}
		// also ensure placed event exists
		_, err = r.db.ExecContext(ctx, `INSERT INTO order_status_events(id,order_id,from_status,to_status,actor_user_id,actor_type,reason) VALUES($1,$2,NULL,'placed',$3,'customer','Order placed') ON CONFLICT (id) DO NOTHING`, detUUID("orderevt-"+key+"-placed"), oid, cid)
		if err != nil {
			return err
		}
		return nil
	}

	now := time.Now()
	past := func(min int) *time.Time { t := now.Add(-time.Duration(min) * time.Minute); return &t }
	future := func(min int) *time.Time { t := now.Add(time.Duration(min) * time.Minute); return &t }

	// A. Active placed (vendor must respond) - vendor.orders incoming
	if err := createOrder("active-placed", "customer.active@vendorsaathi.test", "vendor.orders@vendorsaathi.test", "delivery", "placed", "upi", "not_required", []struct {
		pid string
		qty int
	}{{prod("p-biscuits"), 2}, {prod("p-chips"), 3}}, "16.00", "0.00", future(10), nil, nil, nil, nil, nil, nil, nil); err != nil {
		return err
	}
	// B. Accepted awaiting payment
	if err := createOrder("accepted-awaitpay", "customer.pendingpayment@vendorsaathi.test", "vendor.online@vendorsaathi.test", "delivery", "accepted", "upi", "pending", []struct {
		pid string
		qty int
	}{{prod("p-tomato"), 2}}, "16.00", "0.00", past(20), future(10), past(10), nil, nil, nil, nil, nil); err != nil {
		return err
	}
	// C. Paid preparing
	if err := createOrder("paid-preparing", "customer.paid@vendorsaathi.test", "vendor.online@vendorsaathi.test", "pickup", "accepted", "upi", "paid", []struct {
		pid string
		qty int
	}{{prod("p-onion"), 2}, {prod("p-carrot"), 1}}, "0.00", "0.00", past(30), nil, past(20), nil, nil, nil, nil, nil); err != nil {
		return err
	}
	// D. Ready pickup
	if err := createOrder("ready-pickup", "customer.active@vendorsaathi.test", "vendor.pickup@vendorsaathi.test", "pickup", "ready_for_pickup", "cash", "pending", []struct {
		pid string
		qty int
	}{{prod("p-milk"), 2}}, "0.00", "0.00", past(40), nil, past(30), past(10), nil, nil, nil, nil); err != nil {
		return err
	}
	// E. Completed delivery paid
	if err := createOrder("completed-delivery", "customer.completed@vendorsaathi.test", "vendor.both@vendorsaathi.test", "delivery", "completed", "upi", "paid", []struct {
		pid string
		qty int
	}{{prod("p-rice"), 1}, {prod("p-dal"), 1}}, "20.00", "0.00", past(120), past(90), past(100), past(80), past(30), nil, nil, nil); err != nil {
		return err
	}
	// F. Cancelled by customer
	reason := "Changed mind"
	if err := createOrder("cancelled", "customer.cancelled@vendorsaathi.test", "vendor.delivery@vendorsaathi.test", "delivery", "cancelled", "upi", "not_required", []struct {
		pid string
		qty int
	}{{prod("p-banana"), 1}}, "16.00", "0.00", past(60), nil, nil, nil, nil, past(50), nil, &reason); err != nil {
		return err
	}
	// G. Rejected by vendor
	reason2 := "Item unavailable"
	if err := createOrder("rejected", "customer.cancelled@vendorsaathi.test", "vendor.offline@vendorsaathi.test", "pickup", "rejected", "cash", "not_required", []struct {
		pid string
		qty int
	}{{prod("p-eggs"), 1}}, "0.00", "0.00", past(60), nil, nil, nil, nil, past(55), nil, &reason2); err != nil {
		return err
	}
	// H. Failed payment
	if err := createOrder("failed-payment", "customer.failedpayment@vendorsaathi.test", "vendor.orders@vendorsaathi.test", "delivery", "accepted", "upi", "failed", []struct {
		pid string
		qty int
	}{{prod("p-soap"), 1}}, "16.00", "0.00", past(60), past(5), past(50), nil, nil, nil, nil, nil); err != nil {
		return err
	}
	// I. Expired payment
	if err := createOrder("expired-payment", "customer.failedpayment@vendorsaathi.test", "vendor.orders@vendorsaathi.test", "pickup", "expired", "upi", "expired", []struct {
		pid string
		qty int
	}{{prod("p-detergent"), 1}}, "0.00", "0.00", past(90), past(70), past(80), nil, nil, nil, past(70), nil); err != nil {
		return err
	}
	// J. Pending cash handover / agent completed delivery
	if err := createOrder("cash-delivery-completed", "customer.completed@vendorsaathi.test", "vendor.orders@vendorsaathi.test", "delivery", "completed", "cash", "pending", []struct {
		pid string
		qty int
	}{{prod("p-chips"), 2}}, "16.00", "0.00", past(90), nil, past(80), past(70), past(40), nil, nil, nil); err != nil {
		return err
	}
	// K. Agent active delivery
	if err := createOrder("active-delivery", "customer.active@vendorsaathi.test", "vendor.both@vendorsaathi.test", "delivery", "out_for_delivery", "upi", "paid", []struct {
		pid string
		qty int
	}{{prod("p-atta"), 1}}, "20.00", "0.00", past(60), past(30), past(50), past(40), nil, nil, nil, nil); err != nil {
		return err
	}
	// L. Udhaar pending order
	if err := createOrder("udhaar-pending", "customer.udhaar@vendorsaathi.test", "vendor.orders@vendorsaathi.test", "pickup", "ready_for_pickup", "udhaar", "pending", []struct {
		pid string
		qty int
	}{{prod("p-biscuits"), 1}}, "0.00", "0.00", past(60), nil, past(50), past(30), nil, nil, nil, nil); err != nil {
		return err
	}

	// Payments (only for orders that actually have payment records)
	// active-placed is COD/not_required in order row; no payment row needed.
	if err := r.ensurePayment(ctx, "accepted-awaitpay", "pending", "razorpay", "rzp_test_demo_pending", future(10)); err != nil {
		return err
	}
	if err := r.ensurePayment(ctx, "paid-preparing", "paid", "razorpay", "rzp_test_demo_paid", past(5)); err != nil {
		return err
	}
	if err := r.ensurePayment(ctx, "failed-payment", "failed", "razorpay", "rzp_test_demo_failed", past(10)); err != nil {
		return err
	}
	if err := r.ensurePayment(ctx, "expired-payment", "expired", "razorpay", "rzp_test_demo_expired", past(70)); err != nil {
		return err
	}
	if err := r.ensurePayment(ctx, "completed-delivery", "paid", "razorpay", "rzp_test_demo_completed", past(20)); err != nil {
		return err
	}
	if err := r.ensurePayment(ctx, "cash-delivery-completed", "pending", "cash", "", nil); err != nil {
		return err
	}
	if err := r.ensurePayment(ctx, "active-delivery", "paid", "razorpay", "rzp_test_demo_active", past(20)); err != nil {
		return err
	}
	if err := r.ensurePayment(ctx, "udhaar-pending", "pending", "udhaar", "", nil); err != nil {
		return err
	}

	// Delivery requests / agent assignments
	if err := r.ensureDelivery(ctx, "completed-delivery", vendor("vendor.both@vendorsaathi.test"), cust("customer.completed@vendorsaathi.test"), agent("agent.completed@vendorsaathi.test"), "delivered", past(50), past(45), past(35), nil, ""); err != nil {
		return err
	}
	if err := r.ensureDelivery(ctx, "cash-delivery-completed", vendor("vendor.orders@vendorsaathi.test"), cust("customer.completed@vendorsaathi.test"), agent("agent.completed@vendorsaathi.test"), "delivered", past(70), past(65), past(45), nil, ""); err != nil {
		return err
	}
	if err := r.ensureDelivery(ctx, "active-delivery", vendor("vendor.both@vendorsaathi.test"), cust("customer.active@vendorsaathi.test"), agent("agent.active@vendorsaathi.test"), "picked_up", past(35), past(25), nil, nil, ""); err != nil {
		return err
	}
	// available task (open)
	if err := r.ensureDelivery(ctx, "accepted-awaitpay", vendor("vendor.online@vendorsaathi.test"), cust("customer.pendingpayment@vendorsaathi.test"), "", "open", nil, nil, nil, nil, ""); err != nil {
		return err
	}

	// Agent earnings for completed deliveries
	if err := r.ensureEarning(ctx, "completed-delivery", agent("agent.completed@vendorsaathi.test"), 6800); err != nil {
		return err
	}
	if err := r.ensureEarning(ctx, "cash-delivery-completed", agent("agent.completed@vendorsaathi.test"), 6800); err != nil {
		return err
	}

	// Cash handover pending for completed cash delivery
	if err := r.ensureCashHandover(ctx, "cash-delivery-completed", agent("agent.completed@vendorsaathi.test"), vendor("vendor.orders@vendorsaathi.test"), "56.00", "recorded"); err != nil {
		return err
	}

	// Udhaar accounts and ledger
	if err := r.ensureUdhaar(ctx, cust("customer.udhaar@vendorsaathi.test"), vendor("vendor.orders@vendorsaathi.test"), adminID, "30.00", "500.00", "udhaar-pending"); err != nil {
		return err
	}
	if err := r.ensureUdhaar(ctx, cust("customer.udhaarzero@vendorsaathi.test"), vendor("vendor.orders@vendorsaathi.test"), adminID, "0.00", "300.00", ""); err != nil {
		return err
	}

	// Review for completed delivered order
	if err := r.ensureReview(ctx, "completed-delivery", cust("customer.completed@vendorsaathi.test"), vendor("vendor.both@vendorsaathi.test"), prod("p-rice"), 5, "Fresh rice and on-time delivery."); err != nil {
		return err
	}
	if err := r.ensureReview(ctx, "cash-delivery-completed", cust("customer.completed@vendorsaathi.test"), vendor("vendor.orders@vendorsaathi.test"), prod("p-chips"), 4, "Good service, packaging could improve."); err != nil {
		return err
	}

	// Audit log samples
	for i, action := range []string{"seed.demo.created", "seed.demo.accounts", "seed.demo.orders", "seed.demo.storage"} {
		id := detUUID("audit-" + action)
		_, err := r.db.ExecContext(ctx, `INSERT INTO audit_logs(id,actor_user_id,actor_type,action,entity_type,entity_id,after_data,request_id) VALUES($1,$2,'admin',$3,'seed',$4,$5::jsonb,$6) ON CONFLICT (id) DO NOTHING`,
			id, adminID, action, id, fmt.Sprintf(`{"step":%d,"source":"seed-supabase-demo"}`, i+1), "seed-supabase-demo")
		if err != nil {
			return err
		}
	}
	return nil
}

func paise(v string) int {
	parts := strings.Split(strings.TrimSpace(v), ".")
	whole := 0
	frac := 0
	fmt.Sscanf(parts[0], "%d", &whole)
	if len(parts) > 1 {
		f := parts[1]
		if len(f) == 1 {
			f += "0"
		}
		if len(f) > 2 {
			f = f[:2]
		}
		fmt.Sscanf(f, "%d", &frac)
	}
	return whole*100 + frac
}

func nilTime(b bool) any {
	if b {
		t := time.Now()
		return t
	}
	return nil
}

func (r *runner) ensurePayment(ctx context.Context, orderKey, status, provider, providerRef string, expires *time.Time) error {
	oid := detUUID("order-" + orderKey)
	pid := detUUID("payment-" + orderKey)
	var amount string
	if err := r.db.QueryRowContext(ctx, `SELECT total::text FROM orders WHERE id=$1`, oid).Scan(&amount); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO payments(id,order_id,method,provider,provider_order_reference,amount,currency,status,expires_at,verified_at)
		SELECT $1,$2,COALESCE(o.payment_method,'upi'),NULLIF($3,''),NULLIF($4,''),o.total,'INR',$5,$6,CASE WHEN $5='paid' THEN NOW() ELSE NULL END
		FROM orders o WHERE o.id=$2
		ON CONFLICT (id) DO UPDATE SET status=EXCLUDED.status,provider=EXCLUDED.provider,provider_order_reference=EXCLUDED.provider_order_reference,expires_at=EXCLUDED.expires_at,verified_at=EXCLUDED.verified_at,updated_at=NOW()`, pid, oid, provider, providerRef, status, expires)
	if err != nil {
		return fmt.Errorf("payment %s: %w", orderKey, err)
	}
	return nil
}

func (r *runner) ensureDelivery(ctx context.Context, orderKey, vendorID, customerID, agentID, status string, accepted, picked, delivered, failed *time.Time, reason string) error {
	oid := detUUID("order-" + orderKey)
	rid := detUUID("delivery-" + orderKey)
	dsnap := `{"house_building":"12","street":"MG Road","locality":"Indiranagar","city":"Bengaluru","state":"Karnataka","pincode":"560001","latitude":12.9716,"longitude":77.5946}`
	var assignedAgent any
	var assignedAt any
	if agentID != "" {
		assignedAgent = agentID
		assignedAt = accepted
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO delivery_requests(id,order_id,vendor_id,customer_user_id,distance_metres,destination_snapshot,status,accept_expires_at,assigned_agent_id,assigned_at,minimum_pay_snapshot_paise,per_km_rate_snapshot_paise,estimated_earning_paise,picked_up_at,delivered_at,failed_at,failure_reason)
		VALUES($1,$2,$3,$4,3200,$5::jsonb,$6,NOW()+interval '30 minutes',$7,$8,2000,1500,6800,$9,$10,$11,NULLIF($12,''))
		ON CONFLICT (id) DO UPDATE SET status=EXCLUDED.status,assigned_agent_id=EXCLUDED.assigned_agent_id,assigned_at=EXCLUDED.assigned_at,picked_up_at=EXCLUDED.picked_up_at,delivered_at=EXCLUDED.delivered_at,failed_at=EXCLUDED.failed_at,failure_reason=EXCLUDED.failure_reason,updated_at=NOW()`,
		rid, oid, vendorID, customerID, dsnap, status, assignedAgent, assignedAt, picked, delivered, failed, reason)
	if err != nil {
		return fmt.Errorf("delivery %s: %w", orderKey, err)
	}
	if agentID != "" {
		_, err = r.db.ExecContext(ctx, `INSERT INTO delivery_assignments(id,request_id,agent_id,accepted_at) VALUES($1,$2,$3,COALESCE($4,NOW())) ON CONFLICT (id) DO NOTHING`, detUUID("assign-"+orderKey), rid, agentID, accepted)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *runner) ensureEarning(ctx context.Context, orderKey, agentID string, amountPaise int) error {
	rid := detUUID("delivery-" + orderKey)
	_, err := r.db.ExecContext(ctx, `INSERT INTO agent_earnings(request_id,agent_id,amount_paise,earned_at) VALUES($1,$2,$3,NOW()) ON CONFLICT (request_id) DO UPDATE SET amount_paise=EXCLUDED.amount_paise,agent_id=EXCLUDED.agent_id`, rid, agentID, amountPaise)
	return err
}

func (r *runner) ensureCashHandover(ctx context.Context, orderKey, agentID, vendorID, amount, status string) error {
	rid := detUUID("delivery-" + orderKey)
	_, err := r.db.ExecContext(ctx, `INSERT INTO cash_handovers(id,request_id,agent_id,vendor_id,amount,status,recorded_at) VALUES($1,$2,$3,$4,$5::numeric,$6,NOW()) ON CONFLICT (request_id) DO UPDATE SET status=EXCLUDED.status,amount=EXCLUDED.amount,agent_id=EXCLUDED.agent_id,vendor_id=EXCLUDED.vendor_id`, detUUID("cash-"+orderKey), rid, agentID, vendorID, amount, status)
	return err
}

func (r *runner) ensureUdhaar(ctx context.Context, customerID, vendorID, adminID, outstanding, limit, orderKey string) error {
	// get/create account
	var accountID string
	err := r.db.QueryRowContext(ctx, `SELECT id FROM vendor_customer_credit WHERE vendor_id=$1 AND customer_user_id=$2`, vendorID, customerID).Scan(&accountID)
	if err == sql.ErrNoRows {
		err = r.db.QueryRowContext(ctx, `INSERT INTO vendor_customer_credit(vendor_id,customer_user_id,credit_limit,outstanding_balance,approved,approved_by,approved_at) VALUES($1,$2,$3::numeric,$4::numeric,true,$5,NOW()) RETURNING id`, vendorID, customerID, limit, outstanding, adminID).Scan(&accountID)
	}
	if err != nil {
		return err
	}
	if _, err := r.db.ExecContext(ctx, `UPDATE vendor_customer_credit SET credit_limit=$2::numeric,outstanding_balance=$3::numeric,approved=true,approved_by=$4,approved_at=COALESCE(approved_at,NOW()),updated_at=NOW() WHERE id=$1`, accountID, limit, outstanding, adminID); err != nil {
		return err
	}
	if outstanding != "0.00" && orderKey != "" {
		oid := detUUID("order-" + orderKey)
		txID := detUUID("udhaar-tx-" + orderKey)
		_, err = r.db.ExecContext(ctx, `INSERT INTO credit_transactions(id,credit_account_id,order_id,transaction_type,amount,balance_after,actor_user_id,reference_type,reference_id,idempotency_key,note) VALUES($1,$2,$3,'credit',$4::numeric,$4::numeric,$5,'order',$3,$6,'Demo udhaar order') ON CONFLICT (credit_account_id,idempotency_key) DO NOTHING`,
			txID, accountID, oid, outstanding, customerID, "demo-udhaar-"+orderKey)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *runner) ensureReview(ctx context.Context, orderKey, customerID, vendorID, productID string, rating int, text string) error {
	oid := detUUID("order-" + orderKey)
	rid := detUUID("review-" + orderKey)
	_, err := r.db.ExecContext(ctx, `INSERT INTO reviews(id,customer_user_id,vendor_id,product_id,order_id,rating,review_text,status) VALUES($1,$2,$3,$4,$5,$6,$7,'published') ON CONFLICT (id) DO UPDATE SET rating=EXCLUDED.rating,review_text=EXCLUDED.review_text,status='published',moderation_reason=NULL,moderated_at=NULL,moderated_by=NULL`,
		rid, customerID, vendorID, productID, oid, rating, text)
	return err
}
