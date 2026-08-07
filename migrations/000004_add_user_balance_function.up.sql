CREATE FUNCTION user_balance(p_user_id BIGINT)
RETURNS TABLE (current DOUBLE PRECISION, withdrawn DOUBLE PRECISION)
LANGUAGE sql STABLE
AS $$
    SELECT
        COALESCE((SELECT SUM(accrual) FROM orders WHERE user_id = p_user_id AND status = 'PROCESSED'), 0)
            - COALESCE((SELECT SUM(sum) FROM withdrawals WHERE user_id = p_user_id), 0),
        COALESCE((SELECT SUM(sum) FROM withdrawals WHERE user_id = p_user_id), 0);
$$;
