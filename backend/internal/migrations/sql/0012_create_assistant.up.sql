-- VendorSaathi Phase 8: Assistant tables for voice assistant sessions, messages, and tool logs.

BEGIN;

CREATE TABLE IF NOT EXISTS assistant_sessions (
    id VARCHAR(64) PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    role_snapshot TEXT NOT NULL,
    language_hint TEXT,
    status TEXT NOT NULL CHECK (status IN ('active', 'closed', 'expired', 'archived')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_activity_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS ix_assistant_sessions_user_activity ON assistant_sessions(user_id, last_activity_at DESC);
CREATE INDEX IF NOT EXISTS ix_assistant_sessions_status ON assistant_sessions(status);

CREATE TABLE IF NOT EXISTS assistant_messages (
    id VARCHAR(64) PRIMARY KEY,
    session_id VARCHAR(64) NOT NULL REFERENCES assistant_sessions(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    message_role TEXT NOT NULL CHECK (message_role IN ('user', 'assistant', 'tool', 'system')),
    input_type TEXT NOT NULL CHECK (input_type IN ('speech', 'text', 'system', 'tool')),
    content TEXT NOT NULL,
    language TEXT,
    tool_name TEXT,
    tool_call_id TEXT,
    tool_result TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_assistant_messages_session_created ON assistant_messages(session_id, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_assistant_messages_user_created ON assistant_messages(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS assistant_summaries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id VARCHAR(64) NOT NULL REFERENCES assistant_sessions(id) ON DELETE CASCADE,
    summary_text TEXT NOT NULL,
    covered_through_message_id VARCHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_assistant_summaries_session ON assistant_summaries(session_id);

CREATE TABLE IF NOT EXISTS assistant_tool_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id VARCHAR(64) NOT NULL REFERENCES assistant_sessions(id) ON DELETE CASCADE,
    message_id VARCHAR(64) REFERENCES assistant_messages(id) ON DELETE SET NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    tool_name TEXT NOT NULL,
    argument_digest TEXT,
    execution_status TEXT NOT NULL CHECK (execution_status IN ('success', 'failed', 'rejected')),
    idempotency_key TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    error_code TEXT
);

CREATE INDEX IF NOT EXISTS ix_assistant_tool_logs_session ON assistant_tool_logs(session_id, started_at DESC);
CREATE INDEX IF NOT EXISTS ix_assistant_tool_logs_user ON assistant_tool_logs(user_id, started_at DESC);
CREATE INDEX IF NOT EXISTS ix_assistant_tool_logs_idempotency ON assistant_tool_logs(idempotency_key) WHERE idempotency_key IS NOT NULL;

CREATE TABLE IF NOT EXISTS assistant_pending_actions (
    id VARCHAR(64) PRIMARY KEY,
    session_id VARCHAR(64) NOT NULL REFERENCES assistant_sessions(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    tool_name TEXT NOT NULL,
    validated_arguments TEXT NOT NULL,
    human_summary TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'confirmed', 'rejected', 'expired', 'executed', 'failed')),
    idempotency_key TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    confirmed_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_assistant_pending_actions_session ON assistant_pending_actions(session_id, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_assistant_pending_actions_user ON assistant_pending_actions(user_id, status, expires_at);
CREATE INDEX IF NOT EXISTS ix_assistant_pending_actions_expires ON assistant_pending_actions(expires_at) WHERE status = 'pending';

COMMIT;
