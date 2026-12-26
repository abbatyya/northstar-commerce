-- Requires PostgreSQL 15+.
BEGIN;

-- 1. A shipment item must belong to the same order as its shipment
ALTER TABLE shipment_items ADD COLUMN order_id UUID;
UPDATE shipment_items si SET order_id = s.order_id FROM shipments s WHERE s.id = si.shipment_id;
ALTER TABLE shipment_items ALTER COLUMN order_id SET NOT NULL;
ALTER TABLE shipments   ADD CONSTRAINT shipments_id_order_key   UNIQUE (id, order_id);
ALTER TABLE order_items ADD CONSTRAINT order_items_id_order_key UNIQUE (id, order_id);
ALTER TABLE shipment_items
    DROP CONSTRAINT shipment_items_shipment_id_fkey,
    DROP CONSTRAINT shipment_items_order_item_id_fkey,
    ADD CONSTRAINT shipment_items_shipment_order_fk
        FOREIGN KEY (shipment_id, order_id) REFERENCES shipments(id, order_id) ON DELETE RESTRICT,
    ADD CONSTRAINT shipment_items_item_order_fk
        FOREIGN KEY (order_item_id, order_id) REFERENCES order_items(id, order_id) ON DELETE RESTRICT;

-- 2. Soft-deleted rows release their email or slug
ALTER TABLE users     DROP CONSTRAINT users_email_normalized_key;
ALTER TABLE merchants DROP CONSTRAINT merchants_slug_key;
ALTER TABLE products  DROP CONSTRAINT products_slug_key;
CREATE UNIQUE INDEX users_email_normalized_active ON users(email_normalized) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX merchants_slug_active ON merchants(slug) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX products_slug_active  ON products(slug)  WHERE deleted_at IS NULL;

-- 3. Currencies must match the parent
ALTER TABLE orders   ADD CONSTRAINT orders_id_merchant_currency_key UNIQUE (id, merchant_id, currency);
ALTER TABLE payments ADD CONSTRAINT payments_id_currency_key UNIQUE (id, currency);
ALTER TABLE order_items
    DROP CONSTRAINT order_items_order_merchant_fk,
    ADD CONSTRAINT order_items_order_merchant_currency_fk
        FOREIGN KEY (order_id, merchant_id, currency)
        REFERENCES orders(id, merchant_id, currency) ON DELETE RESTRICT;
ALTER TABLE refunds
    DROP CONSTRAINT refunds_payment_id_fkey,
    ADD CONSTRAINT refunds_payment_currency_fk
        FOREIGN KEY (payment_id, currency) REFERENCES payments(id, currency) ON DELETE RESTRICT;

-- 4. Pending plus succeeded refunds cannot exceed the payment
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM payments p JOIN refunds r ON r.payment_id = p.id
        WHERE r.status IN ('pending','succeeded')
        GROUP BY p.id HAVING SUM(r.amount_minor) > p.amount_minor
    ) THEN
        RAISE EXCEPTION 'existing refunds exceed their payment amount';
    END IF;
END $$;

CREATE FUNCTION check_refund_total() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    paid BIGINT;
    refunded NUMERIC;
BEGIN
    -- Writing the payment row serialises concurrent refunds at every isolation level
    UPDATE payments SET amount_minor = amount_minor
    WHERE id = NEW.payment_id RETURNING amount_minor INTO paid;

    SELECT COALESCE(SUM(amount_minor), 0) INTO refunded FROM refunds
    WHERE payment_id = NEW.payment_id AND status IN ('pending','succeeded');

    IF refunded > paid THEN
        RAISE EXCEPTION 'refunds (%) exceed payment amount (%)', refunded, paid
            USING ERRCODE = 'check_violation', CONSTRAINT = 'refunds_total_within_payment';
    END IF;
    RETURN NULL;
END $$;

CREATE TRIGGER refunds_total_within_payment
    AFTER INSERT OR UPDATE ON refunds
    FOR EACH ROW EXECUTE FUNCTION check_refund_total();

CREATE FUNCTION check_payment_covers_refunds() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.amount_minor < (SELECT COALESCE(SUM(amount_minor), 0) FROM refunds
                           WHERE payment_id = NEW.id AND status IN ('pending','succeeded')) THEN
        RAISE EXCEPTION 'payment amount is below its refunds'
            USING ERRCODE = 'check_violation', CONSTRAINT = 'payments_cover_refunds';
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER payments_cover_refunds
    BEFORE UPDATE OF amount_minor ON payments
    FOR EACH ROW WHEN (NEW.amount_minor < OLD.amount_minor)
    EXECUTE FUNCTION check_payment_covers_refunds();

COMMIT;
