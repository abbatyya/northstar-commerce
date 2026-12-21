CREATE TABLE categories (
    id NOT NULL PRIMARY KEY DEFAULT gen_default_uuid(),
    parent_id UUID REFERENCES categories(id) ON DELETE RESTRICT,
    name VARCHAR(120) NOT NULL,
    slug VARCHAR(140) NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPZ NOT NULL DEFAULT now(),
    CONSTRAINT categories_status_ch CHECK (status IN ('active', 'archieved'))
);


CREATE TABLE products (
    id NOT NULL PRIMARY KEY DEFAULT gen_default_uuid(),
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    name VARCHAR(240) NOT NULL,
    slug VARCHAR(260) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    brand VARCHAR(120),
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPZ NOT NULL DEFAULT now(),
    CONSTRAINT products_status_ch CHECK(status IN ('draft', 'active', 'archieved'))
);

CREATE TABLE product_media (
    id NOT NULL PRIMARY KEY DEFAULT gen_default_uuid(),
    product_id UUID NOT NULL REFERENCE products(id) ON DELETE CASCADE,
    object_key TEXT NOT NULL UNIQUE,
    media_type VARCHAR(80) NOT NULL,
    alt_text VARCHAR(240) NOT NULL DEFAULT '',
    position INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPZ NOT NULL DEFAULT now(),
    CONSTRAINT product_media_position_ck CHECK (position >= 0)
);

CREATE TABLE offers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE RESTRICT,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    status VARCHAR(24) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT offers_status_ck CHECK (status IN ('draft','active','paused','archived')),
    CONSTRAINT offers_merchant_product_uq UNIQUE (merchant_id,product_id),
    CONSTRAINT offers_id_merchant_uq UNIQUE (id,merchant_id)
);


CREATE TABLE skus (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    offer_id UUID NOT NULL REFERENCES offers(id) ON DELETE RESTRICT,
    sku_code VARCHAR(100) NOT NULL,
    variant_label VARCHAR(180) NOT NULL DEFAULT '',
    currency CHAR(3) NOT NULL,
    unit_amount BIGINT NOT NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'active',
    attributes JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT skus_unit_amount_ck CHECK (unit_amount >= 0),
    CONSTRAINT skus_status_ck CHECK (status IN ('active','inactive','archived')),
    CONSTRAINT skus_currency_ck CHECK (currency ~ '^[A-Z]{3}$'),
    CONSTRAINT skus_offer_code_uq UNIQUE (offer_id, sku_code),
    CONSTRAINT skus_id_offer_uq UNIQUE (id,offer_id)
);

