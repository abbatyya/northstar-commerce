CREATE TABLE carts (
    id NOT NULL PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    currency CHAR(3),
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT carts_status_ck CHECK (status IN ('active', 'converted', 'abondaned'))
);

CREATE TABLE cart_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cart_id UUID NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
    sku_id UUID NOT NULL REFERENCES skus(id) ON DELETE RESTRICT,
    quantity BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT cart_items_quantity_ck CHECK (quantity > 0),
    CONSTRAINT cart_items_cart_sku_uq UNIQUE (cart_id,sku_id)
);

CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_number VARCHAR(40) NOT NULL UNIQUE,
    customer_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status VARCHAR(28) NOT NULL DEFAULT 'pending',
    currency CHAR(3) NOT NULL,
    subtotal_amount BIGINT NOT NULL,
    discount_amount BIGINT NOT NULL DEFAULT 0,
    tax_amount BIGINT NOT NULL DEFAULT 0,
    shipping_amount BIGINT NOT NULL DEFAULT 0,
    total_amount BIGINT NOT NULL,
    placed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT orders_status_ck CHECK (status IN
    ('pending','awaiting_payment','confirmed','processing','partially_fulfilled','fulfilled','cancelled','closed')),
    CONSTRAINT orders_amounts_ck CHECK
    (subtotal_amount >= 0 AND discount_amount >= 0 AND tax_amount >= 0
    AND shipping_amount >= 0 AND total_amount >= 0),
    CONSTRAINT orders_currency_ck CHECK (currency ~ '^[A-Z]{3}$')
);


CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    sku_id UUID REFERENCES skus(id) ON DELETE SET NULL,
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE RESTRICT,
    product_name_snapshot VARCHAR(240) NOT NULL,
    sku_code_snapshot VARCHAR(100) NOT NULL,
    variant_snapshot VARCHAR(180) NOT NULL DEFAULT '',
    quantity BIGINT NOT NULL,
    unit_amount BIGINT NOT NULL,
    discount_amount BIGINT NOT NULL DEFAULT 0,
    tax_amount BIGINT NOT NULL DEFAULT 0,
    line_total_amount BIGINT NOT NULL,
    currency CHAR(3) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT order_items_quantity_ck CHECK (quantity > 0),
    CONSTRAINT order_items_amounts_ck CHECK
    (unit_amount >= 0 AND discount_amount >= 0 AND tax_amount >= 0
    AND line_total_amount >= 0),
    CONSTRAINT order_items_currency_ck CHECK (currency ~ '^[A-Z]{3}$')
);


CREATE TABLE customer_addresses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    label VARCHAR(80),
    recipient_name VARCHAR(160) NOT NULL,
    phone VARCHAR(40) NOT NULL,
    address_line_1 VARCHAR(240) NOT NULL,
    address_line_2 VARCHAR(240),
    city VARCHAR(120) NOT NULL,
    region VARCHAR(120),
    postal_code VARCHAR(40),
    country_code CHAR(3) NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE order_address_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    address_type VARCHAR(20) NOT NULL,
    recipient_name VARCHAR(160) NOT NULL,
    phone VARCHAR(40) NOT NULL,
    address_line_1 VARCHAR(240) NOT NULL,
    address_line_2 VARCHAR(240),
    city VARCHAR(120) NOT NULL,
    region VARCHAR(120),
    postal_code VARCHAR(40),
    country_code CHAR(2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT order_address_type_ck CHECK (address_type IN ('billing','shipping')),
    CONSTRAINT order_address_type_uq UNIQUE (order_id,address_type)
);