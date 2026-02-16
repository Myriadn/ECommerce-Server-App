-- Migration: 002_update_product_images_url
-- Description: Update all existing product images to use placeholder URL
-- Date: 2025-01-14

-- Update all existing product_images to use placeholder URL
UPDATE product_images
SET image_url = 'https://placehold.co/360x360'
WHERE image_url IS NOT NULL;

-- Optional: Add comment for tracking
COMMENT ON TABLE product_images IS 'Product images - Updated to use placeholder URLs on 2025-01-14';
