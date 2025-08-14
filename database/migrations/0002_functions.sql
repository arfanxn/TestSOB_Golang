CREATE OR REPLACE FUNCTION ensure_tenant_partition(tid UUID) RETURNS VOID AS $$
DECLARE
    part_name TEXT := 'messages_t_' || replace(tid::TEXT, '-', '');
BEGIN
    EXECUTE format(
        'CREATE TABLE IF NOT EXISTS %I PARTITION OF messages FOR VALUES IN (%L)',
part_name, tid::text
    );
END;
$$ LANGUAGE plpgsql;
