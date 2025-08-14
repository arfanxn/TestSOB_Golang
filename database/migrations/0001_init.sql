CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Drop the table if it exists (in case of wrong structure)
DROP TABLE IF EXISTS messages CASCADE;

CREATE TABLE messages (
  id UUID DEFAULT uuid_generate_v4(),
  tenant_id UUID NOT NULL,
  payload JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (id, tenant_id)
) PARTITION BY LIST (tenant_id);

CREATE INDEX idx_messages_tenant_created_at
  ON messages (tenant_id, created_at DESC, id DESC);
