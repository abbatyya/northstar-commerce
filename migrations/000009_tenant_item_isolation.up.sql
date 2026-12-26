-- Stop cart and order items referencing another merchant's SKU.
-- Requires PostgreSQL 15+ (ON DELETE SET NULL with a column list).
BEGIN;

ALTER TABLE cart_items  ADD COLUMN merchant_id UUID;
ALTER TABLE order_items ADD COLUMN merchant_id UUID;

-- Backfill existing rows from the parent cart or order
UPDATE cart_items ci  SET merchant_id = c.merchant_id FROM carts c  WHERE c.id = ci.cart_id;
UPDATE order_items oi SET merchant_id = o.merchant_id FROM orders o WHERE o.id = oi.order_id;

ALTER TABLE cart_items  ALTER COLUMN merchant_id SET NOT NULL;
ALTER TABLE order_items ALTER COLUMN merchant_id SET NOT NULL;

ALTER TABLE carts ADD CONSTRAINT carts_id_merchant_key UNIQUE (id, merchant_id);

ALTER TABLE cart_items
    DROP CONSTRAINT cart_items_cart_id_fkey,
    DROP CONSTRAINT cart_items_sku_id_fkey,
    ADD CONSTRAINT cart_items_cart_merchant_fk
        FOREIGN KEY (cart_id, merchant_id) REFERENCES carts(id, merchant_id) ON DELETE CASCADE,
    ADD CONSTRAINT cart_items_sku_merchant_fk
        FOREIGN KEY (sku_id, merchant_id) REFERENCES skus(id, merchant_id) ON DELETE RESTRICT;

ALTER TABLE order_items
    DROP CONSTRAINT order_items_order_id_fkey,
    DROP CONSTRAINT order_items_sku_id_fkey,
    ADD CONSTRAINT order_items_order_merchant_fk
        FOREIGN KEY (order_id, merchant_id) REFERENCES orders(id, merchant_id) ON DELETE RESTRICT,
    -- clear only sku_id; merchant_id must stay
    ADD CONSTRAINT order_items_sku_merchant_fk
        FOREIGN KEY (sku_id, merchant_id) REFERENCES skus(id, merchant_id) ON DELETE SET NULL (sku_id);

COMMIT;
