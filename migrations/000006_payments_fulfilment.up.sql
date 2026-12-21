CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    status VARCHAR(28) NOT NULL DEFAULT 'pending',
    amount BIGINT NOT NULL,
    currency CHAR(3) NOT NULL,
    provider VARCHAR(60) NOT NULL,
    provider_reference VARCHAR(180),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    succeeded_at TIMESTAMPTZ,
    failed_at TIMESTAMPTZ,
    CONSTRAINT payments_status_ck CHECK (status IN ('pending','requires_action','processing','succeeded','failed','cancelled','partially_refunded','refunded')),
    CONSTRAINT payments_amount_ck CHECK (amount > 0),
    CONSTRAINT payments_currency_ck CHECK (currency ~ '^[A-Z]{3}$'),
    CONSTRAINT payments_provider_reference_uq UNIQUE (provider,provider_reference)
);

CREATE TABLE payment_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_id UUID NOT NULL REFERENCES payments(id) ON DELETE RESTRICT,
    attempt_number INTEGER NOT NULL,
    status VARCHAR(28) NOT NULL,
    provider_reference VARCHAR(180),
    request_reference VARCHAR(180),
    failure_code VARCHAR(100),
    failure_message_safe TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    CONSTRAINT payment_attempts_number_ck CHECK (attempt_number > 0),
    CONSTRAINT payment_attempts_status_ck CHECK (status IN ('created','submitted','requires_action','succeeded','failed','unknown','cancelled')),
    CONSTRAINT payment_attempts_payment_number_uq UNIQUE (payment_id,attempt_number)
);

CREATE TABLE refunds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_id UUID NOT NULL REFERENCES payments(id) ON DELETE RESTRICT,
    provider_reference VARCHAR(180) UNIQUE,
    status VARCHAR(24) NOT NULL DEFAULT 'pending',
    amount BIGINT NOT NULL,
    currency CHAR(3) NOT NULL,
    reason_code VARCHAR(80),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    CONSTRAINT refunds_status_ck CHECK (status IN ('pending','processing','succeeded','failed','cancelled')),
    CONSTRAINT refunds_amount_ck CHECK (amount > 0),
    CONSTRAINT refunds_currency_ck CHECK (currency ~ '^[A-Z]{3}$')
);

CREATE TABLE shipments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE RESTRICT,
    status VARCHAR(24) NOT NULL DEFAULT 'pending',
    carrier VARCHAR(100),
    tracking_reference VARCHAR(180),
    shipped_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT shipments_status_ck CHECK (status IN ('pending','packed','shipped','in_transit','delivered','failed','cancelled'))
);

CREATE TABLE shipment_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shipment_id UUID NOT NULL REFERENCES shipments(id) ON DELETE RESTRICT,order_item_id UUID NOT NULL REFERENCES order_items(id) ON DELETE RESTRICT,
    quantity BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT shipment_items_quantity_ck CHECK (quantity > 0),
    CONSTRAINT shipment_items_uq UNIQUE (shipment_id,order_item_id)
);
