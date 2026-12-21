CREATE TABLE merchants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    legal_name VARCHAR(200) NOT NULL,
    display_name VARCHAR(160) NOT NULL,
    slug VARCHAR(100) NOT NULL UNIQUE,
    status VARCHAR(24) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT merchants_status_ck CHECK (status IN ('pending','active','suspended','closed'))
);

CREATE TABLE merchant_memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status VARCHAR(24) NOT NULL DEFAULT 'invited',
    invited_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    activated_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT merchant_memberships_status_ck CHECK (status IN ('invited','active','suspended','revoked')),
    CONSTRAINT merchant_memberships_merchant_user_uq UNIQUE (merchant_id,user_id),
    CONSTRAINT merchant_memberships_id_merchant_uq UNIQUE (id,merchant_id)
);

CREATE TABLE merchant_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT merchant_roles_merchant_code_uq UNIQUE (merchant_id,code),
    CONSTRAINT merchant_roles_id_merchant_uq UNIQUE (id,merchant_id)
);

CREATE TABLE merchant_membership_roles (
    merchant_id UUID NOT NULL,
    membership_id UUID NOT NULL,
    role_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (membership_id,role_id),
    CONSTRAINT mmr_membership_tenant_fk
    FOREIGN KEY (membership_id,merchant_id)
    REFERENCES merchant_memberships(id,merchant_id) ON DELETE CASCADE,
    CONSTRAINT mmr_role_tenant_fk
    FOREIGN KEY (role_id,merchant_id)
    REFERENCES merchant_roles(id,merchant_id) ON DELETE CASCADE
);
