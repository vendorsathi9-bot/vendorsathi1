BEGIN;

ALTER TABLE service_pincodes
    ADD COLUMN latitude NUMERIC(10,7),
    ADD COLUMN longitude NUMERIC(10,7),
    ADD CONSTRAINT ck_service_pincodes_coordinates CHECK (
        (latitude IS NULL AND longitude IS NULL) OR
        (latitude BETWEEN -90 AND 90 AND longitude BETWEEN -180 AND 180)
    );

CREATE TABLE delivery_pricing_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_delivery_rate_paise_per_km BIGINT NOT NULL CHECK (customer_delivery_rate_paise_per_km >= 0),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMIT;
