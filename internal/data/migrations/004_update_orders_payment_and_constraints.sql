-- +migrate Up

-- Add payment_method_id column to orders table
ALTER TABLE orders ADD COLUMN IF NOT EXISTS payment_method_id UUID;

-- Create index for payment_method_id
CREATE INDEX IF NOT EXISTS idx_orders_payment_method_id ON orders(payment_method_id);

-- Add foreign key constraint to payment_methods
ALTER TABLE orders
DROP CONSTRAINT IF EXISTS fk_orders_payment_method;

ALTER TABLE orders
ADD CONSTRAINT fk_orders_payment_method
FOREIGN KEY (payment_method_id)
REFERENCES payment_methods(id)
ON DELETE RESTRICT;

-- Add foreign key constraint to users
ALTER TABLE orders
DROP CONSTRAINT IF EXISTS fk_orders_user;

ALTER TABLE orders
ADD CONSTRAINT fk_orders_user
FOREIGN KEY (user_id)
REFERENCES users(id)
ON DELETE RESTRICT;

-- Add foreign key constraint to addresses
ALTER TABLE orders
DROP CONSTRAINT IF EXISTS fk_orders_address;

ALTER TABLE orders
ADD CONSTRAINT fk_orders_address
FOREIGN KEY (address_id)
REFERENCES addresses(id)
ON DELETE RESTRICT;

-- Create function to validate user is customer
CREATE OR REPLACE FUNCTION check_user_is_customer()
RETURNS TRIGGER AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM users
        WHERE id = NEW.user_id
        AND role_id = '550e8400-e29b-41d4-a716-446655440003'
    ) THEN
        RAISE EXCEPTION 'Orders can only be created by users with customer role';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to enforce customer role validation
DROP TRIGGER IF EXISTS trigger_check_user_is_customer ON orders;

CREATE TRIGGER trigger_check_user_is_customer
BEFORE INSERT OR UPDATE OF user_id ON orders
FOR EACH ROW
EXECUTE FUNCTION check_user_is_customer();

-- Add foreign key constraint for order_items to orders with CASCADE delete
ALTER TABLE order_items
DROP CONSTRAINT IF EXISTS fk_order_items_order;

ALTER TABLE order_items
ADD CONSTRAINT fk_order_items_order
FOREIGN KEY (order_id)
REFERENCES orders(id)
ON DELETE CASCADE;

-- Add foreign key constraint for order_items to products
ALTER TABLE order_items
DROP CONSTRAINT IF EXISTS fk_order_items_product;

ALTER TABLE order_items
ADD CONSTRAINT fk_order_items_product
FOREIGN KEY (product_id)
REFERENCES products(id)
ON DELETE RESTRICT;

-- Add foreign key constraint for order_items to product_variants (if column exists)
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'order_items'
        AND column_name = 'product_variant_id'
    ) THEN
        ALTER TABLE order_items DROP CONSTRAINT IF EXISTS fk_order_items_product_variant;
        ALTER TABLE order_items
        ADD CONSTRAINT fk_order_items_product_variant
        FOREIGN KEY (product_variant_id)
        REFERENCES product_variants(id)
        ON DELETE RESTRICT;
    END IF;
END $$;

-- Migrate existing payment_method varchar data to payment_method_id if needed
UPDATE orders o
SET payment_method_id = pm.id
FROM payment_methods pm
WHERE o.payment_method = pm.code
AND o.payment_method_id IS NULL;

-- Set default payment method for orders without payment_method_id (COD)
UPDATE orders
SET payment_method_id = '650e8400-e29b-41d4-a716-446655440014'
WHERE payment_method_id IS NULL;

-- Make payment_method_id NOT NULL after migration
ALTER TABLE orders ALTER COLUMN payment_method_id SET NOT NULL;

-- Drop old payment_method varchar column if exists
ALTER TABLE orders DROP COLUMN IF EXISTS payment_method;

-- Add indexes for better performance
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_payment_status ON orders(payment_status);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);
CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON order_items(product_id);

-- +migrate Down

-- Recreate payment_method varchar column
ALTER TABLE orders ADD COLUMN IF NOT EXISTS payment_method VARCHAR(50);

-- Migrate data back from payment_method_id to payment_method
UPDATE orders o
SET payment_method = pm.code
FROM payment_methods pm
WHERE o.payment_method_id = pm.id;

-- Drop trigger and function
DROP TRIGGER IF EXISTS trigger_check_user_is_customer ON orders;
DROP FUNCTION IF EXISTS check_user_is_customer();

-- Drop constraints
ALTER TABLE orders DROP CONSTRAINT IF EXISTS fk_orders_payment_method;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS fk_orders_user;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS fk_orders_address;
ALTER TABLE order_items DROP CONSTRAINT IF EXISTS fk_order_items_order;
ALTER TABLE order_items DROP CONSTRAINT IF EXISTS fk_order_items_product;
ALTER TABLE order_items DROP CONSTRAINT IF EXISTS fk_order_items_product_variant;

-- Drop indexes
DROP INDEX IF EXISTS idx_orders_payment_method_id;
DROP INDEX IF EXISTS idx_orders_user_id;
DROP INDEX IF EXISTS idx_orders_status;
DROP INDEX IF EXISTS idx_orders_payment_status;
DROP INDEX IF EXISTS idx_orders_created_at;
DROP INDEX IF EXISTS idx_order_items_order_id;
DROP INDEX IF EXISTS idx_order_items_product_id;

-- Drop payment_method_id column
ALTER TABLE orders DROP COLUMN IF EXISTS payment_method_id;
