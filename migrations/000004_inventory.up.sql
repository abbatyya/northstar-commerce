CREATE TABLE inventory_locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE RESTRICT,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    address JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(merchant_id, code),
    UNIQUE(id, merchant_id)
);

CREATE TABLE inventory_balances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL,
    sku_id UUID NOT NULL,
    location_id UUID NOT NULL,
    on_hand BIGINT NOT NULL DEFAULT 0 CHECK (on_hand >= 0),
    reserved BIGINT NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    version BIGINT NOT NULL DEFAULT 1,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(sku_id, location_id),
    CHECK(reserved <= on_hand),
    FOREIGN KEY (sku_id, merchant_id) REFERENCES skus(id, merchant_id) ON DELETE RESTRICT,
    FOREIGN KEY (location_id, merchant_id) REFERENCES inventory_locations(id, merchant_id) ON DELETE RESTRICT
);

CREATE TABLE inventory_movements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL,
    sku_id UUID NOT NULL,
    location_id UUID NOT NULL,
    movement_type TEXT NOT NULL CHECK(movement_type IN('receipt', 'adjustment','reservation','release','sale','return','transfer_in','transfer_out')),
    quantity_delta BIGINT NOT NULL CHECK (quantity_delta <> 0),
    reference_type TEXT,
    reference_id UUID,
    reason TEXT,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (sku_id, merchant_id) REFERENCES skus(id, merchant_id) ON DELETE RESTRICT,
    FOREIGN KEY (location_id, merchant_id) REFERENCES inventory_locations(id, merchant_id) ON DELETE RESTRICT
);
CREATE INDEX idx_inventory_movements_sku_time ON inventory_movements(sku_id, created_at DESC);

CREATE TABLE inventory_reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID,
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE RESTRICT,
    status VARCHAR(24) NOT NULL DEFAULT 'active' CHECK (status IN ('active','committed','released','expired')),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(id, merchant_id)
);

CREATE TABLE inventory_reservation_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reservation_id UUID NOT NULL,
    merchant_id UUID NOT NULL,
    sku_id UUID NOT NULL,
    location_id UUID NOT NULL,
    quantity BIGINT NOT NULL CHECK (quantity > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (reservation_id, merchant_id) REFERENCES inventory_reservations(id, merchant_id) ON DELETE CASCADE,
    FOREIGN KEY (sku_id, merchant_id) REFERENCES skus(id, merchant_id) ON DELETE RESTRICT,
    FOREIGN KEY (location_id, merchant_id) REFERENCES inventory_locations(id, merchant_id) ON DELETE RESTRICT
);
