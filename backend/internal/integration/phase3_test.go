package integration_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	cartdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/cart/domain"
	cartrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/cart/repository"
	customerrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/customer/repository"
	discoverydomain "github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/domain"
	discoveryrepo "github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/repository"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/migrations"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/platform/postgres"
)

type fixedRoute struct{ metres int64 }

func (route fixedRoute) DistanceMetres(context.Context, float64, float64, float64, float64) (int64, error) {
	return route.metres, nil
}

type failedRoute struct{}

func (failedRoute) DistanceMetres(context.Context, float64, float64, float64, float64) (int64, error) {
	return 0, errors.New("no route")
}

func insertID(t *testing.T, db *sql.DB, query string, args ...any) string {
	t.Helper()
	var id string
	if err := db.QueryRowContext(context.Background(), query, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestPhase3DiscoveryAndQuote(t *testing.T) {
	dsn := os.Getenv("PHASE3_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("PHASE3_TEST_DATABASE_URL not configured")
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
	if _, err := migrations.Up(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	adminID := insertID(t, db, `INSERT INTO users(name,email,status) VALUES ('Admin','phase3-admin@example.test','active') RETURNING id`)
	customerID := insertID(t, db, `INSERT INTO users(name,email,status) VALUES ('Customer','phase3-customer@example.test','active') RETURNING id`)
	if err := customerrepo.NewPostgresRepository(db).UpdateCustomerName(context.Background(), customerID, "Updated Customer"); err != nil {
		t.Fatal(err)
	}
	var customerName string
	if err := db.QueryRow(`SELECT name FROM users WHERE id = $1`, customerID).Scan(&customerName); err != nil || customerName != "Updated Customer" {
		t.Fatalf("customer name=%q, err=%v", customerName, err)
	}
	vendorUserID := insertID(t, db, `INSERT INTO users(name,email,status) VALUES ('Vendor','phase3-vendor@example.test','active') RETURNING id`)
	vendorID := insertID(t, db, `INSERT INTO vendors(owner_user_id,business_name,owner_name,phone,email,business_address,latitude,longitude,approval_status,online_status,delivery_enabled,pickup_enabled) VALUES ($1,'Test Shop','Vendor','9876543210','vendor@example.test','Test Street',12.1,77.1,'approved','online',true,true) RETURNING id`, vendorUserID)
	categoryID := insertID(t, db, `INSERT INTO categories(name,slug,created_by) VALUES ('Food','food',$1) RETURNING id`, adminID)
	productID := insertID(t, db, `INSERT INTO products(vendor_id,category_id,name,base_price,stock_quantity,image_key) VALUES ($1,$2,'Rice',10.00,3,'supplied/product/rice.webp') RETURNING id`, vendorID, categoryID)
	variantID := insertID(t, db, `INSERT INTO product_variants(product_id,label,price) VALUES ($1,'Large',20.00) RETURNING id`, productID)
	_, err = db.Exec(`INSERT INTO service_pincodes(pincode,created_by,latitude,longitude) VALUES ('570001',$1,12.2,77.2)`, adminID)
	if err != nil {
		t.Fatal(err)
	}
	pricing := customerrepo.NewPostgresRepository(db)
	if err := pricing.SetDeliveryRate(context.Background(), 600, adminID); err != nil {
		t.Fatal(err)
	}
	var audited int
	if err := db.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE action = 'delivery_rate.update'`).Scan(&audited); err != nil || audited != 1 {
		t.Fatalf("pricing audit rows=%d, err=%v", audited, err)
	}

	route := fixedRoute{metres: 2500}
	discovery := discoveryrepo.NewPostgresRepository(db).WithRouting(route).WithImageURLResolver(func(string) string { return "https://example.test/rice.webp" })
	vendors, _, err := discovery.DiscoverVendors(context.Background(), discoverydomain.DiscoveryVendorParams{CustomerPincode: "570001", Limit: 20})
	if err != nil || len(vendors) != 1 || vendors[0].DistanceKm == nil || *vendors[0].DistanceKm != 2.5 {
		t.Fatalf("vendors=%+v, err=%v", vendors, err)
	}
	products, _, err := discovery.DiscoverProducts(context.Background(), discoverydomain.DiscoveryProductParams{Limit: 20})
	if err != nil || len(products) != 1 || products[0].ImageURL == nil || len(products[0].Variants) != 1 {
		t.Fatalf("products=%+v, err=%v", products, err)
	}
	vendorProducts, _, err := discovery.GetVendorProducts(context.Background(), vendorID, "", 20, "")
	if err != nil || len(vendorProducts) != 1 {
		t.Fatalf("vendor products=%+v, err=%v", vendorProducts, err)
	}

	cart := cartrepo.NewPostgresRepository(db).WithRouting(route)
	items := []cartdomain.CartItem{{ProductID: productID, VariantID: variantID, Quantity: 2}}
	quote, err := cart.GetQuote(context.Background(), items, "delivery", "570001")
	if err != nil || !quote.Valid || quote.Subtotal != "40.00" || quote.DeliveryFee != "15.00" || quote.Total != "55.00" {
		t.Fatalf("delivery quote=%+v, err=%v", quote, err)
	}
	rounded, err := cartrepo.NewPostgresRepository(db).WithRouting(fixedRoute{metres: 2501}).GetQuote(context.Background(), items, "delivery", "570001")
	if err != nil || rounded.DeliveryFee != "15.01" {
		t.Fatalf("rounded fee=%+v, err=%v", rounded, err)
	}
	unrouted, err := cartrepo.NewPostgresRepository(db).WithRouting(failedRoute{}).GetQuote(context.Background(), items, "delivery", "570001")
	if err != nil || unrouted.Valid || unrouted.DeliveryFee != "" {
		t.Fatalf("failed route quote=%+v, err=%v", unrouted, err)
	}
	pickup, err := cart.GetQuote(context.Background(), items, "pickup", "")
	if err != nil || !pickup.Valid || pickup.PickupFee != "0.00" || pickup.Total != "40.00" {
		t.Fatalf("pickup quote=%+v, err=%v", pickup, err)
	}
	if _, err := db.Exec(`UPDATE product_variants SET price = 22.00 WHERE id = $1`, variantID); err != nil {
		t.Fatal(err)
	}
	repriced, err := cart.GetQuote(context.Background(), items, "pickup", "")
	if err != nil || repriced.Subtotal != "44.00" || repriced.Total != "44.00" {
		t.Fatalf("stale price quote=%+v, err=%v", repriced, err)
	}
	oversold, err := cart.ValidateCart(context.Background(), []cartdomain.CartItem{{ProductID: productID, VariantID: variantID, Quantity: 2}, {ProductID: productID, VariantID: variantID, Quantity: 2}})
	if err != nil || oversold.Valid {
		t.Fatalf("combined stock check=%+v, err=%v", oversold, err)
	}
	invalidVariant, err := cart.ValidateCart(context.Background(), []cartdomain.CartItem{{ProductID: productID, VariantID: "00000000-0000-0000-0000-000000000000", Quantity: 1}})
	if err != nil || invalidVariant.Valid {
		t.Fatalf("invalid variant=%+v, err=%v", invalidVariant, err)
	}
	unsupported, err := cart.GetQuote(context.Background(), items, "delivery", "999999")
	if err != nil || unsupported.Valid {
		t.Fatalf("unsupported PIN quote=%+v, err=%v", unsupported, err)
	}
	secondUserID := insertID(t, db, `INSERT INTO users(name,email,status) VALUES ('Other Vendor','phase3-other@example.test','active') RETURNING id`)
	secondVendorID := insertID(t, db, `INSERT INTO vendors(owner_user_id,business_name,owner_name,phone,email,business_address,latitude,longitude,approval_status,online_status,delivery_enabled,pickup_enabled) VALUES ($1,'Other Shop','Other Vendor','9876543211','other@example.test','Other Street',12.3,77.3,'approved','online',true,true) RETURNING id`, secondUserID)
	secondProductID := insertID(t, db, `INSERT INTO products(vendor_id,category_id,name,base_price,stock_quantity) VALUES ($1,$2,'Flour',10.00,3) RETURNING id`, secondVendorID, categoryID)
	mixed, err := cart.ValidateCart(context.Background(), []cartdomain.CartItem{{ProductID: productID, VariantID: variantID, Quantity: 1}, {ProductID: secondProductID, Quantity: 1}})
	if err != nil || mixed.Valid {
		t.Fatalf("mixed vendor cart=%+v, err=%v", mixed, err)
	}
	if _, err := db.Exec(`UPDATE vendors SET online_status = 'offline' WHERE id = $1`, vendorID); err != nil {
		t.Fatal(err)
	}
	offline, err := cart.GetQuote(context.Background(), items, "pickup", "")
	if err != nil || offline.Valid {
		t.Fatalf("offline vendor quote=%+v, err=%v", offline, err)
	}
}
