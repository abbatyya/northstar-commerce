-- Requires PostgreSQL 15+. Fails and rolls back if existing rows break a new rule.
BEGIN;

-- Payment currency must match the order
ALTER TABLE orders ADD CONSTRAINT orders_id_currency_key UNIQUE (id, currency);
ALTER TABLE payments
    DROP CONSTRAINT payments_order_id_fkey,
    ADD CONSTRAINT payments_order_currency_fk
        FOREIGN KEY (order_id, currency) REFERENCES orders(id, currency) ON DELETE RESTRICT;

-- Shipped quantity (excluding cancelled shipments) cannot exceed ordered quantity
CREATE FUNCTION assert_not_overshipped(item UUID) RETURNS void LANGUAGE plpgsql AS $$
DECLARE
    ordered BIGINT;
    shipped BIGINT;
BEGIN
    -- Writing the order item serialises concurrent shipments at every isolation level
    UPDATE order_items SET quantity = quantity WHERE id = item RETURNING quantity INTO ordered;

    SELECT COALESCE(SUM(si.quantity), 0) INTO shipped
    FROM shipment_items si JOIN shipments s ON s.id = si.shipment_id
    WHERE si.order_item_id = item AND s.status <> 'cancelled';

    IF shipped > ordered THEN
        RAISE EXCEPTION 'shipped quantity (%) exceeds ordered quantity (%)', shipped, ordered
            USING ERRCODE = 'check_violation', CONSTRAINT = 'shipped_within_ordered';
    END IF;
END $$;

CREATE FUNCTION check_shipment_item_quantity() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    -- Stops the shipment changing status while this item is added
    PERFORM 1 FROM shipments WHERE id = NEW.shipment_id FOR SHARE;
    PERFORM assert_not_overshipped(NEW.order_item_id);
    RETURN NULL;
END $$;

CREATE TRIGGER shipment_items_within_ordered
    AFTER INSERT OR UPDATE ON shipment_items
    FOR EACH ROW EXECUTE FUNCTION check_shipment_item_quantity();

CREATE FUNCTION check_shipment_reactivated() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    PERFORM assert_not_overshipped(order_item_id) FROM shipment_items
    WHERE shipment_id = NEW.id ORDER BY order_item_id;
    RETURN NULL;
END $$;

CREATE TRIGGER shipments_reactivation_within_ordered
    AFTER UPDATE OF status ON shipments
    FOR EACH ROW WHEN (OLD.status = 'cancelled' AND NEW.status <> 'cancelled')
    EXECUTE FUNCTION check_shipment_reactivated();

CREATE FUNCTION check_order_item_reduced() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    PERFORM assert_not_overshipped(NEW.id);
    RETURN NULL;
END $$;

CREATE TRIGGER order_items_cover_shipped
    AFTER UPDATE OF quantity ON order_items
    FOR EACH ROW WHEN (NEW.quantity < OLD.quantity)
    EXECUTE FUNCTION check_order_item_reduced();

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM order_items oi
        JOIN shipment_items si ON si.order_item_id = oi.id
        JOIN shipments s ON s.id = si.shipment_id AND s.status <> 'cancelled'
        GROUP BY oi.id HAVING SUM(si.quantity) > oi.quantity
    ) THEN
        RAISE EXCEPTION 'existing shipments exceed ordered quantities';
    END IF;
END $$;

-- Data rules
CREATE UNIQUE INDEX carts_one_active_idx ON carts(user_id, merchant_id) WHERE status = 'active' AND user_id IS NOT NULL;
ALTER TABLE inventory_reservation_items ADD CONSTRAINT reservation_items_line_key UNIQUE (reservation_id, sku_id, location_id);
ALTER TABLE orders ADD CONSTRAINT orders_discount_within_subtotal CHECK (discount_minor <= subtotal_minor);
UPDATE users SET email_normalized = lower(btrim(email)) WHERE email_normalized <> lower(btrim(email));
ALTER TABLE users ADD CONSTRAINT users_email_normalized_matches CHECK (email_normalized = lower(btrim(email)));
ALTER TABLE merchants ADD CONSTRAINT merchants_default_currency_format CHECK (default_currency ~ '^[A-Z]{3}$');
ALTER TABLE skus ADD CONSTRAINT skus_currency_format CHECK (currency ~ '^[A-Z]{3}$');
ALTER TABLE carts ADD CONSTRAINT carts_currency_format CHECK (currency ~ '^[A-Z]{3}$');
ALTER TABLE orders ADD CONSTRAINT orders_currency_format CHECK (currency ~ '^[A-Z]{3}$');
ALTER TABLE order_items ADD CONSTRAINT order_items_currency_format CHECK (currency ~ '^[A-Z]{3}$');
ALTER TABLE payments ADD CONSTRAINT payments_currency_format CHECK (currency ~ '^[A-Z]{3}$');
ALTER TABLE refunds ADD CONSTRAINT refunds_currency_format CHECK (currency ~ '^[A-Z]{3}$');
ALTER TABLE customer_addresses ADD CONSTRAINT customer_addresses_country_code_format CHECK (country_code ~ '^[A-Z]{2}$');
ALTER TABLE order_address_snapshots ADD CONSTRAINT order_address_snapshots_country_code_format CHECK (country_code ~ '^[A-Z]{2}$');

-- Keep updated_at correct for writes that bypass GORM
CREATE FUNCTION set_updated_at() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END $$;

CREATE TRIGGER users_set_updated_at BEFORE UPDATE ON users
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER user_credentials_set_updated_at BEFORE UPDATE ON user_credentials
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER merchants_set_updated_at BEFORE UPDATE ON merchants
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER merchant_memberships_set_updated_at BEFORE UPDATE ON merchant_memberships
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER categories_set_updated_at BEFORE UPDATE ON categories
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER products_set_updated_at BEFORE UPDATE ON products
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER offers_set_updated_at BEFORE UPDATE ON offers
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER skus_set_updated_at BEFORE UPDATE ON skus
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER inventory_balances_set_updated_at BEFORE UPDATE ON inventory_balances
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER inventory_reservations_set_updated_at BEFORE UPDATE ON inventory_reservations
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER carts_set_updated_at BEFORE UPDATE ON carts
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER cart_items_set_updated_at BEFORE UPDATE ON cart_items
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER orders_set_updated_at BEFORE UPDATE ON orders
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER customer_addresses_set_updated_at BEFORE UPDATE ON customer_addresses
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER order_address_snapshots_set_updated_at BEFORE UPDATE ON order_address_snapshots
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER payments_set_updated_at BEFORE UPDATE ON payments
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER refunds_set_updated_at BEFORE UPDATE ON refunds
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER shipments_set_updated_at BEFORE UPDATE ON shipments
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER idempotency_keys_set_updated_at BEFORE UPDATE ON idempotency_keys
    FOR EACH ROW WHEN (OLD.* IS DISTINCT FROM NEW.*) EXECUTE FUNCTION set_updated_at();

-- Index foreign keys and the idempotency cleanup column
CREATE INDEX email_verification_tokens_user_id_fk_idx ON email_verification_tokens(user_id);
CREATE INDEX password_reset_tokens_user_id_fk_idx ON password_reset_tokens(user_id);
CREATE INDEX merchant_memberships_invited_by_fk_idx ON merchant_memberships(invited_by);
CREATE INDEX merchant_membership_roles_role_id_fk_idx ON merchant_membership_roles(role_id, merchant_id);
CREATE INDEX categories_parent_id_fk_idx ON categories(parent_id);
CREATE INDEX offers_product_id_fk_idx ON offers(product_id);
CREATE INDEX inventory_balances_location_id_fk_idx ON inventory_balances(location_id, merchant_id);
CREATE INDEX inventory_movements_actor_user_id_fk_idx ON inventory_movements(actor_user_id);
CREATE INDEX inventory_reservations_merchant_id_fk_idx ON inventory_reservations(merchant_id);
CREATE INDEX inventory_reservations_order_id_fk_idx ON inventory_reservations(order_id, merchant_id);
CREATE INDEX inventory_reservation_items_sku_id_fk_idx ON inventory_reservation_items(sku_id, merchant_id);
CREATE INDEX inventory_reservation_items_location_id_fk_idx ON inventory_reservation_items(location_id, merchant_id);
CREATE INDEX carts_merchant_id_fk_idx ON carts(merchant_id);
CREATE INDEX cart_items_sku_id_fk_idx ON cart_items(sku_id, merchant_id);
CREATE INDEX order_items_sku_id_fk_idx ON order_items(sku_id, merchant_id);
CREATE INDEX shipment_items_order_item_id_fk_idx ON shipment_items(order_item_id, order_id);
CREATE INDEX audit_events_actor_user_id_fk_idx ON audit_events(actor_user_id);
CREATE INDEX idempotency_keys_expires_idx ON idempotency_keys(expires_at);

-- Already covered by unique constraints
DROP INDEX cart_items_cart_idx;
DROP INDEX inventory_balances_sku_idx;
DROP INDEX shipment_items_shipment_idx;

COMMIT;
