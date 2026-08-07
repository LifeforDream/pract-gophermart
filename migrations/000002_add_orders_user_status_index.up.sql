CREATE INDEX IF NOT EXISTS idx_orders_user_id_status ON orders(user_id, status) INCLUDE (accrual);
