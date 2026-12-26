-- Restoring the unique constraints fails if deleted and live rows now share an email or slug.
BEGIN;

DROP TRIGGER payments_cover_refunds ON payments;
DROP TRIGGER refunds_total_within_payment ON refunds;
DROP FUNCTION check_payment_covers_refunds();
DROP FUNCTION check_refund_total();

ALTER TABLE refunds
    DROP CONSTRAINT refunds_payment_currency_fk,
    ADD CONSTRAINT refunds_payment_id_fkey
        FOREIGN KEY (payment_id) REFERENCES payments(id) ON DELETE RESTRICT;
ALTER TABLE order_items
    DROP CONSTRAINT order_items_order_merchant_currency_fk,
    ADD CONSTRAINT order_items_order_merchant_fk
        FOREIGN KEY (order_id, merchant_id) REFERENCES orders(id, merchant_id) ON DELETE RESTRICT;
ALTER TABLE payments DROP CONSTRAINT payments_id_currency_key;
ALTER TABLE orders   DROP CONSTRAINT orders_id_merchant_currency_key;

DROP INDEX users_email_normalized_active, merchants_slug_active, products_slug_active;
ALTER TABLE users     ADD CONSTRAINT users_email_normalized_key UNIQUE (email_normalized);
ALTER TABLE merchants ADD CONSTRAINT merchants_slug_key UNIQUE (slug);
ALTER TABLE products  ADD CONSTRAINT products_slug_key UNIQUE (slug);

ALTER TABLE shipment_items
    DROP CONSTRAINT shipment_items_shipment_order_fk,
    DROP CONSTRAINT shipment_items_item_order_fk,
    ADD CONSTRAINT shipment_items_shipment_id_fkey
        FOREIGN KEY (shipment_id) REFERENCES shipments(id) ON DELETE RESTRICT,
    ADD CONSTRAINT shipment_items_order_item_id_fkey
        FOREIGN KEY (order_item_id) REFERENCES order_items(id) ON DELETE RESTRICT,
    DROP COLUMN order_id;
ALTER TABLE shipments   DROP CONSTRAINT shipments_id_order_key;
ALTER TABLE order_items DROP CONSTRAINT order_items_id_order_key;

COMMIT;
