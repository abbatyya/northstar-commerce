BEGIN;

ALTER TABLE order_items
    DROP CONSTRAINT order_items_order_merchant_fk,
    DROP CONSTRAINT order_items_sku_merchant_fk,
    ADD CONSTRAINT order_items_order_id_fkey
        FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT,
    ADD CONSTRAINT order_items_sku_id_fkey
        FOREIGN KEY (sku_id) REFERENCES skus(id) ON DELETE SET NULL,
    DROP COLUMN merchant_id;

ALTER TABLE cart_items
    DROP CONSTRAINT cart_items_cart_merchant_fk,
    DROP CONSTRAINT cart_items_sku_merchant_fk,
    ADD CONSTRAINT cart_items_cart_id_fkey
        FOREIGN KEY (cart_id) REFERENCES carts(id) ON DELETE CASCADE,
    ADD CONSTRAINT cart_items_sku_id_fkey
        FOREIGN KEY (sku_id) REFERENCES skus(id) ON DELETE RESTRICT,
    DROP COLUMN merchant_id;

ALTER TABLE carts DROP CONSTRAINT carts_id_merchant_key;

COMMIT;
