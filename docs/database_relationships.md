# Northstar Commerce: relationship diagrams

Generated from the corrected schema (34 tables, 46 foreign keys).

Reading the lines: `||` exactly one, `|o` zero or one, `o{` zero or many, `o|` zero or one. The label is the foreign key column(s).

## Overview

```mermaid
flowchart TD
    identity["Identity: users"] --> merchant["Merchant and roles"]
    merchant --> catalogue["Catalogue: offers, SKUs"]
    catalogue --> inventory["Inventory"]
    identity --> cart["Cart and orders"]
    merchant --> cart
    catalogue --> cart
    cart --> pay["Payments and fulfilment"]
    cart --> inventory
    merchant --> pay
    identity --> audit["Audit events"]
    merchant --> audit
```

Arrows point from the referenced area to the area that depends on it.

## Identity and merchant

```mermaid
erDiagram
    users ||--o| user_credentials : "user_id"
    users ||--o{ user_sessions : "user_id"
    users ||--o{ email_verification_tokens : "user_id"
    users ||--o{ password_reset_tokens : "user_id"
    merchants ||--o{ merchant_memberships : "merchant_id"
    users |o--o{ merchant_memberships : "invited_by"
    users ||--o{ merchant_memberships : "user_id"
    merchants ||--o{ merchant_roles : "merchant_id"
    merchant_memberships ||--o{ merchant_membership_roles : "membership_id, merchant_id"
    merchant_roles ||--o{ merchant_membership_roles : "role_id, merchant_id"
    users {
        uuid id PK
        text email
        text email_normalized UK
        text display_name
        text phone_e164
        text avatar_url
        varchar status
        timestamptz email_verified_at
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }
    user_credentials {
        uuid user_id PK, FK
        text password_hash
        timestamptz password_changed_at
        int4 failed_attempts
        timestamptz locked_until
        timestamptz created_at
        timestamptz updated_at
    }
    user_sessions {
        uuid id PK
        uuid user_id FK
        bytea token_hash UK
        timestamptz last_seen_at
        timestamptz expires_at
        timestamptz revoked_at
        text user_agent
        inet ip_address
        timestamptz created_at
    }
    email_verification_tokens {
        uuid id PK
        uuid user_id FK
        bytea token_hash UK
        timestamptz expires_at
        timestamptz consumed_at
        timestamptz created_at
    }
    password_reset_tokens {
        uuid id PK
        uuid user_id FK
        bytea token_hash UK
        timestamptz expires_at
        timestamptz consumed_at
        timestamptz created_at
    }
    merchants {
        uuid id PK
        varchar legal_name
        varchar display_name
        varchar slug UK
        varchar status
        bpchar default_currency
        text timezone
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }
    merchant_memberships {
        uuid id PK
        uuid merchant_id FK
        uuid user_id FK
        varchar status
        uuid invited_by FK
        timestamptz joined_at
        timestamptz created_at
        timestamptz updated_at
    }
    merchant_roles {
        uuid id PK
        uuid merchant_id FK
        text code
        text name
        text description
        timestamptz created_at
    }
    merchant_membership_roles {
        uuid id PK
        uuid membership_id FK
        uuid merchant_id FK
        uuid role_id FK
        timestamptz created_at
    }
```

## Catalogue

```mermaid
erDiagram
    categories |o--o{ categories : "parent_id"
    categories |o--o{ products : "category_id"
    products ||--o{ product_media : "product_id"
    merchants ||--o{ offers : "merchant_id"
    products ||--o{ offers : "product_id"
    offers ||--o{ skus : "offer_id, merchant_id"
    categories {
        uuid id PK
        uuid parent_id FK
        text name
        text slug UK
        text description
        int4 position
        bool is_active
        timestamptz created_at
        timestamptz updated_at
    }
    products {
        uuid id PK
        uuid category_id FK
        text title
        text slug UK
        text description
        text brand
        jsonb attributes
        varchar status
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }
    product_media {
        uuid id PK
        uuid product_id FK
        text object_key
        text media_type
        text alt_text
        int4 position
        timestamptz created_at
    }
    offers {
        uuid id PK
        uuid merchant_id FK
        uuid product_id FK
        text title
        text description
        varchar status
        timestamptz start_at
        timestamptz end_at
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }
    skus {
        uuid id PK
        uuid merchant_id FK
        uuid offer_id FK
        text sku_code
        text title
        int8 price_minor
        bpchar currency
        jsonb attributes
        text status
        timestamptz created_at
        timestamptz updated_at
    }
```

## Inventory

```mermaid
erDiagram
    merchants ||--o{ inventory_locations : "merchant_id"
    inventory_locations ||--o{ inventory_balances : "location_id, merchant_id"
    skus ||--o{ inventory_balances : "sku_id, merchant_id"
    inventory_locations ||--o{ inventory_movements : "location_id, merchant_id"
    skus ||--o{ inventory_movements : "sku_id, merchant_id"
    users |o--o{ inventory_movements : "actor_user_id"
    merchants ||--o{ inventory_reservations : "merchant_id"
    orders |o--o{ inventory_reservations : "order_id, merchant_id"
    inventory_locations ||--o{ inventory_reservation_items : "location_id, merchant_id"
    inventory_reservations ||--o{ inventory_reservation_items : "reservation_id, merchant_id"
    skus ||--o{ inventory_reservation_items : "sku_id, merchant_id"
    inventory_locations {
        uuid id PK
        uuid merchant_id FK
        text code
        text name
        jsonb address
        bool is_active
        timestamptz created_at
    }
    inventory_balances {
        uuid id PK
        uuid merchant_id FK
        uuid sku_id FK
        uuid location_id FK
        int8 on_hand
        int8 reserved
        int8 version
        timestamptz updated_at
    }
    inventory_movements {
        uuid id PK
        uuid merchant_id FK
        uuid sku_id FK
        uuid location_id FK
        text movement_type
        int8 quantity_delta
        text reference_type
        uuid reference_id
        text reason
        uuid actor_user_id FK
        timestamptz created_at
    }
    inventory_reservations {
        uuid id PK
        uuid order_id FK
        uuid merchant_id FK
        varchar status
        timestamptz expires_at
        timestamptz created_at
        timestamptz updated_at
    }
    inventory_reservation_items {
        uuid id PK
        uuid reservation_id FK
        uuid merchant_id FK
        uuid sku_id FK
        uuid location_id FK
        int8 quantity
        timestamptz created_at
    }
```

## Cart and orders

```mermaid
erDiagram
    merchants ||--o{ carts : "merchant_id"
    users |o--o{ carts : "user_id"
    carts ||--o{ cart_items : "cart_id, merchant_id"
    skus ||--o{ cart_items : "sku_id, merchant_id"
    merchants ||--o{ orders : "merchant_id"
    users ||--o{ orders : "user_id"
    orders ||--o{ order_items : "order_id, merchant_id, currency"
    skus |o--o{ order_items : "sku_id, merchant_id"
    users ||--o{ customer_addresses : "user_id"
    orders ||--o{ order_address_snapshots : "order_id"
    carts {
        uuid id PK
        uuid user_id FK
        uuid merchant_id FK
        varchar status
        bpchar currency
        timestamptz expires_at
        timestamptz created_at
        timestamptz updated_at
    }
    cart_items {
        uuid id PK
        uuid cart_id FK
        uuid sku_id FK
        int4 quantity
        timestamptz created_at
        timestamptz updated_at
        uuid merchant_id FK
    }
    orders {
        uuid id PK
        text order_number UK
        uuid user_id FK
        uuid merchant_id FK
        text status
        bpchar currency
        int8 subtotal_minor
        int8 discount_minor
        int8 tax_minor
        int8 shipping_minor
        int8 total_minor
        timestamptz placed_at
        timestamptz cancelled_at
        timestamptz created_at
        timestamptz updated_at
    }
    order_items {
        uuid id PK
        uuid order_id FK
        uuid sku_id FK
        text product_title_snapshot
        text sku_code_snapshot
        int4 quantity
        int8 unit_price_minor
        int8 line_total_minor
        bpchar currency FK
        jsonb attributes_snapshot
        timestamptz created_at
        uuid merchant_id FK
    }
    customer_addresses {
        uuid id PK
        uuid user_id FK
        text label
        text recipient_name
        text phone_e164
        text line1
        text line2
        text city
        text region
        text postal_code
        bpchar country_code
        bool is_default
        timestamptz created_at
        timestamptz updated_at
    }
    order_address_snapshots {
        uuid id PK
        uuid order_id FK
        text address_type
        text recipient_name
        text phone_e164
        text line1
        text line2
        text city
        text region
        text postal_code
        bpchar country_code
        timestamptz created_at
        timestamptz updated_at
    }
```

## Payments and fulfilment

```mermaid
erDiagram
    orders ||--o{ payments : "order_id, currency"
    payments ||--o{ payment_attempts : "payment_id"
    payments ||--o{ refunds : "payment_id, currency"
    merchants ||--o{ shipments : "merchant_id"
    orders ||--o{ shipments : "order_id, merchant_id"
    order_items ||--o{ shipment_items : "order_item_id, order_id"
    shipments ||--o{ shipment_items : "shipment_id, order_id"
    payments {
        uuid id PK
        uuid order_id FK
        text provider
        text provider_reference
        text status
        int8 amount_minor
        bpchar currency FK
        timestamptz created_at
        timestamptz updated_at
    }
    payment_attempts {
        uuid id PK
        uuid payment_id FK
        int4 attempt_number
        text provider_reference
        text status
        text request_id
        text failure_code
        text failure_message
        timestamptz created_at
    }
    refunds {
        uuid id PK
        uuid payment_id FK
        text provider_reference
        varchar status
        int8 amount_minor
        bpchar currency FK
        text reason
        timestamptz created_at
        timestamptz updated_at
    }
    shipments {
        uuid id PK
        uuid order_id FK
        uuid merchant_id FK
        text carrier
        text tracking_number
        varchar status
        timestamptz shipped_at
        timestamptz delivered_at
        timestamptz created_at
        timestamptz updated_at
    }
    shipment_items {
        uuid id PK
        uuid shipment_id FK
        uuid order_item_id FK
        int4 quantity
        timestamptz created_at
        uuid order_id FK
    }
```

## Platform reliability

```mermaid
erDiagram
    merchants |o--o{ audit_events : "merchant_id"
    users |o--o{ audit_events : "actor_user_id"
    idempotency_keys {
        uuid id PK
        text scope
        text idempotency_key
        bytea request_hash
        varchar state
        int4 response_status
        jsonb response_body
        text resource_type
        uuid resource_id
        timestamptz expires_at
        timestamptz created_at
        timestamptz updated_at
    }
    outbox_events {
        uuid id PK
        text aggregate_type
        uuid aggregate_id
        text event_type
        jsonb payload
        timestamptz occurred_at
        timestamptz available_at
        timestamptz published_at
        int4 attempts
        text last_error
    }
    webhook_inbox {
        uuid id PK
        text provider
        text provider_event_id
        text event_type
        jsonb payload
        bool signature_verified
        text status
        timestamptz received_at
        timestamptz processed_at
        text last_error
    }
    audit_events {
        uuid id PK
        uuid actor_user_id FK
        uuid merchant_id FK
        text action
        text resource_type
        uuid resource_id
        inet ip_address
        text user_agent
        jsonb metadata
        timestamptz occurred_at
    }
```

## Logical links with no foreign key

- `outbox_events.aggregate_id`, `audit_events.resource_id` and `idempotency_keys.resource_id` are polymorphic: a type column says which table they point to.
- `inventory_movements.reference_type` and `reference_id` work the same way.
- `inventory_movements` and `inventory_balances` are linked by `(sku_id, location_id)`, not by a foreign key.
