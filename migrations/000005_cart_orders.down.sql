ALTER TABLE inventory_reservations DROP CONSTRAINT IF EXISTS inventory_reservations_order_fk;
DROP TABLE IF EXISTS order_address_snapshots;
DROP TABLE IF EXISTS customer_addresses;
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS cart_items;
DROP TABLE IF EXISTS carts;
