-- Add receipt_url column to orders table for storing receipt image URL
ALTER TABLE orders ADD COLUMN receipt_url TEXT;
