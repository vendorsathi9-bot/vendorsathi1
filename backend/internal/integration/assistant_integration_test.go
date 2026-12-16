package integration_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/confirmation"
	assistantctx "github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/context"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/message"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/model"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/session"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant/tools"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	cataloguerepo "github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/repository"
	catalogueservice "github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/migrations"
	onboardingstorage "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/storage"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/platform/postgres"
)

func TestAssistantConfirmationIsolationExpiryAndIdempotency(t *testing.T) {
	dsn := os.Getenv("PHASE8_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("PHASE8_TEST_DATABASE_URL not configured")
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

	adminID := insertID(t, db, `INSERT INTO users(name,email,status,password_hash) VALUES ('Admin','a8-admin@example.test','active','test-hash') RETURNING id`)
	vendorAUserID := insertID(t, db, `INSERT INTO users(name,email,status,password_hash) VALUES ('Vendor A','a8-vendor-a@example.test','active','test-hash') RETURNING id`)
	vendorBUserID := insertID(t, db, `INSERT INTO users(name,email,status,password_hash) VALUES ('Vendor B','a8-vendor-b@example.test','active','test-hash') RETURNING id`)
	for userID, code := range map[string]string{adminID: "super_admin", vendorAUserID: "vendor", vendorBUserID: "vendor"} {
		if _, err := db.Exec(`INSERT INTO user_roles(user_id, role_id) SELECT $1, id FROM roles WHERE code = $2`, userID, code); err != nil {
			t.Fatal(err)
		}
	}
	vendorAID := insertID(t, db, `INSERT INTO vendors(owner_user_id,business_name,owner_name,phone,email,business_address,latitude,longitude,approval_status,online_status,delivery_enabled,pickup_enabled)
		VALUES ($1,'Shop A','Vendor A','9000000001','shop-a@example.test','Street A',12.1,77.1,'approved','online',true,true) RETURNING id`, vendorAUserID)
	vendorBID := insertID(t, db, `INSERT INTO vendors(owner_user_id,business_name,owner_name,phone,email,business_address,latitude,longitude,approval_status,online_status,delivery_enabled,pickup_enabled)
		VALUES ($1,'Shop B','Vendor B','9000000002','shop-b@example.test','Street B',12.2,77.2,'approved','online',true,true) RETURNING id`, vendorBUserID)
	categoryID := insertID(t, db, `INSERT INTO categories(name,slug,created_by) VALUES ('Grocery','a8-grocery',$1) RETURNING id`, adminID)
	productAID := insertID(t, db, `INSERT INTO products(vendor_id,category_id,name,base_price,stock_quantity,image_key) VALUES ($1,$2,'Rice',10.00,5,'products/rice.webp') RETURNING id`, vendorAID, categoryID)
	productBID := insertID(t, db, `INSERT INTO products(vendor_id,category_id,name,base_price,stock_quantity,image_key) VALUES ($1,$2,'Sugar',12.00,7,'products/sugar.webp') RETURNING id`, vendorBID, categoryID)

	auditLog := audit.Logger{DB: db}
	sessionRepo := session.NewPostgresRepository(db)
	sessionSvc := session.NewSessionService(sessionRepo, auditLog)
	msgRepo := message.NewPostgresRepository(db)
	msgSvc := message.NewMessageService(msgRepo, auditLog)
	confirmRepo := confirmation.NewPostgresRepository(db)
	confirmSvc := confirmation.NewService(confirmRepo, auditLog)

	toolRegistry := tools.NewRegistry()
	catalogueSvc := catalogueservice.New(cataloguerepo.NewPostgres(db), onboardingstorage.Disabled{}, auditLog)
	tools.RegisterVendorTools(toolRegistry, catalogueSvc, auditLog)
	executor := tools.NewDefaultExecutor(toolRegistry)
	assistantSvc := message.NewAssistantService(sessionSvc, msgSvc, confirmSvc, assistantctx.NewContextBuilder(20, 4000), nil, toolRegistry, executor, auditLog, 2000, 20, 10*time.Minute)
	_ = assistantSvc

	sessionA, err := sessionSvc.CreateSession(ctx, vendorAUserID, "vendor", "en", "req-a")
	if err != nil {
		t.Fatal(err)
	}
	sessionB, err := sessionSvc.CreateSession(ctx, vendorBUserID, "vendor", "en", "req-b")
	if err != nil {
		t.Fatal(err)
	}

	// Cross-user session access is forbidden.
	if _, err := sessionSvc.GetSession(ctx, vendorBUserID, sessionA.ID, "req-x"); err == nil {
		t.Fatal("expected cross-user session access to fail")
	}

	// Cross-user pending action access is forbidden.
	actionA, err := confirmSvc.CreatePendingAction(ctx, vendorAUserID, sessionA.ID, "update_stock", json.RawMessage(`{"product_id":"`+productAID+`","stock_quantity":9}`), "Update Rice stock to 9", "idem-a-1", 10*time.Minute, "req-a1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := confirmSvc.GetPendingAction(ctx, vendorBUserID, actionA.ID, "req-x"); err == nil {
		t.Fatal("expected cross-user pending action read to fail")
	}
	if _, err := confirmSvc.ConfirmAction(ctx, vendorBUserID, actionA.ID, "req-x"); err == nil {
		t.Fatal("expected cross-user confirm to fail")
	}
	if _, err := confirmSvc.RejectAction(ctx, vendorBUserID, actionA.ID, "req-x"); err == nil {
		t.Fatal("expected cross-user reject to fail")
	}
	stillPending, err := confirmRepo.GetByID(ctx, actionA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stillPending.Status != model.PendingActionPending {
		t.Fatalf("cross-user attempts mutated action status: %s", stillPending.Status)
	}

	// Expired action cannot be confirmed.
	expired, err := confirmSvc.CreatePendingAction(ctx, vendorAUserID, sessionA.ID, "update_stock", json.RawMessage(`{"product_id":"`+productAID+`","stock_quantity":8}`), "Update Rice stock to 8", "idem-a-expired", -1*time.Minute, "req-a2")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := confirmSvc.ConfirmAction(ctx, vendorAUserID, expired.ID, "req-a2"); err == nil {
		t.Fatal("expected expired action confirmation to fail")
	}
	expiredRow, err := confirmRepo.GetByID(ctx, expired.ID)
	if err != nil {
		t.Fatal(err)
	}
	if expiredRow.Status != model.PendingActionExpired {
		t.Fatalf("expired status=%s want expired", expiredRow.Status)
	}

	// Happy path: confirm executes once and mutates only the owner's product.
	resp, err := assistantSvc.ConfirmAction(ctx, vendorAUserID, vendorAID, actionA.ID, "confirm", "req-a3")
	if err != nil {
		t.Fatalf("confirm action: %v", err)
	}
	if resp.Status != "completed" {
		t.Fatalf("status=%s want completed", resp.Status)
	}
	var stockA int
	if err := db.QueryRow(`SELECT stock_quantity FROM products WHERE id=$1`, productAID).Scan(&stockA); err != nil || stockA != 9 {
		t.Fatalf("vendor A stock=%d err=%v want 9", stockA, err)
	}
	executed, err := confirmRepo.GetByID(ctx, actionA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if executed.Status != model.PendingActionExecuted || executed.CompletedAt == nil {
		t.Fatalf("executed action not marked executed: %+v", executed)
	}

	// Replay/second confirm fails closed and does not execute again.
	if _, err := assistantSvc.ConfirmAction(ctx, vendorAUserID, vendorAID, actionA.ID, "confirm", "req-a4"); err == nil {
		t.Fatal("expected replayed confirmation to fail")
	}
	if err := db.QueryRow(`SELECT stock_quantity FROM products WHERE id=$1`, productAID).Scan(&stockA); err != nil || stockA != 9 {
		t.Fatalf("stock changed after replay: stock=%d err=%v", stockA, err)
	}

	// Cross-vendor tool target is rejected by ownership-scoped catalogue service.
	crossVendorAction, err := confirmSvc.CreatePendingAction(ctx, vendorAUserID, sessionA.ID, "update_stock", json.RawMessage(`{"product_id":"`+productBID+`","stock_quantity":1}`), "Update other vendor stock", "idem-a-cross-vendor", 10*time.Minute, "req-a5")
	if err != nil {
		t.Fatal(err)
	}
	resp, err = assistantSvc.ConfirmAction(ctx, vendorAUserID, vendorAID, crossVendorAction.ID, "confirm", "req-a6")
	if err != nil {
		t.Fatalf("cross-vendor confirm returned unexpected transport error: %v", err)
	}
	if resp.Status != "completed" || resp.Response == nil {
		t.Fatalf("unexpected response: %+v", resp)
	}
	var stockB int
	if err := db.QueryRow(`SELECT stock_quantity FROM products WHERE id=$1`, productBID).Scan(&stockB); err != nil || stockB != 7 {
		t.Fatalf("vendor B stock was mutated across vendors: stock=%d err=%v", stockB, err)
	}
	crossRow, err := confirmRepo.GetByID(ctx, crossVendorAction.ID)
	if err != nil {
		t.Fatal(err)
	}
	if crossRow.Status != model.PendingActionFailed {
		t.Fatalf("cross-vendor action should fail safely, status=%s", crossRow.Status)
	}

	// Vendor B can still confirm their own action; isolation is symmetric.
	actionB, err := confirmSvc.CreatePendingAction(ctx, vendorBUserID, sessionB.ID, "update_stock", json.RawMessage(`{"product_id":"`+productBID+`","stock_quantity":3}`), "Update Sugar stock to 3", "idem-b-1", 10*time.Minute, "req-b1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := assistantSvc.ConfirmAction(ctx, vendorBUserID, vendorBID, actionB.ID, "confirm", "req-b2"); err != nil {
		t.Fatalf("vendor B confirm: %v", err)
	}
	if err := db.QueryRow(`SELECT stock_quantity FROM products WHERE id=$1`, productBID).Scan(&stockB); err != nil || stockB != 3 {
		t.Fatalf("vendor B stock=%d err=%v want 3", stockB, err)
	}
}
