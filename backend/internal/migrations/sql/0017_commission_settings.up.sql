BEGIN;
CREATE TABLE commission_settings (
 id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
 basis TEXT NOT NULL CHECK (basis IN ('order_subtotal','total_order_amount')),
 rate_basis_points INTEGER NOT NULL CHECK (rate_basis_points BETWEEN 0 AND 10000),
 updated_by UUID REFERENCES users(id),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO commission_settings(id,basis,rate_basis_points) VALUES(TRUE,'order_subtotal',500);
COMMIT;
