CREATE TABLE inventory_locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE RESTRICT,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(160) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT inventory_locations_status_ck CHECK (status IN ('active','inactive')),
    CONSTRAINT inventory_locations_merchant_code_uq UNIQUE (merchant_id,code),
    CONSTRAINT inventory_locations_id_merchant_uq UNIQUE (id,merchant_id)
);

CREATE TABLE inventory_balances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL,
    sku_id UUID NOT NULL REFERENCES skus(id) ON DELETE RESTRICT,
    location_id UUID NOT NULL,
    on_hand BIGINT NOT NULL DEFAULT 0,
    reserved BIGINT NOT NULL DEFAULT 0,
    version BIGINT NOT NULL DEFAULT 1,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT inventory_balances_location_fk FOREIGN KEY (location_id,merchant_id) REFERENCES inventory_locations(id,merchant_id) ON DELETE RESTRICT,
    CONSTRAINT inventory_balances_sku_location_uq UNIQUE(sku_id,location_id),
    CONSTRAINT inventory_balances_quantities_ck CHECK (on_hand >= 0 AND reserved >= 0 AND reserved <= on_hand)
);

CREATE TABLE inventory_movements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    balance_id UUID NOT NULL REFERENCES inventory_balances(id) ON DELETE RESTRICT,
    movement_type VARCHAR(32) NOT NULL,
    quantity_delta BIGINT NOT NULL,
    reference_type VARCHAR(80),
    reference_id UUID,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT inventory_movements_type_ck
    CHECK (movement_type IN ('receipt','adjustment','reservation','release','sale','return','transfer'))
);

CREATE TABLE inventory_reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID,
    status VARCHAR(24) NOT NULL DEFAULT 'active',
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    released_at TIMESTAMPTZ,
    CONSTRAINT inventory_reservations_status_ck
    CHECK (status IN ('active','committed','released','expired'))
);

CREATE TABLE inventory_reservation_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reservation_id UUID NOT NULL REFERENCES inventory_reservations(id) ON DELETE RESTRICT,
    sku_id UUID NOT NULL REFERENCES skus(id) ON DELETE RESTRICT,
    location_id UUID NOT NULL REFERENCES inventory_locations(id) ON DELETE RESTRICT,
    quantity BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT inventory_reservation_items_quantity_ck CHECK (quantity > 0),
    CONSTRAINT inventory_reservation_items_uq UNIQUE (reservation_id,sku_id,location_id)
);

ALTER TABLE inventory_reservations
ADD CONSTRAINT inventory_reservations_order_fk
FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT;
