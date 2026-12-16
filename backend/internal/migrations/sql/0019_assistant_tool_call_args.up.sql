BEGIN;
ALTER TABLE assistant_messages ADD COLUMN IF NOT EXISTS tool_arguments TEXT;
COMMIT;
