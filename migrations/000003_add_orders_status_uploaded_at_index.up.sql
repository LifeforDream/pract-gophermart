CREATE INDEX IF NOT EXISTS idx_orders_status_uploaded_at ON orders(status, uploaded_at);
