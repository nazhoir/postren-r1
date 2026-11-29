DROP INDEX IF EXISTS api_token_user_idx;
ALTER TABLE api_token DROP COLUMN IF EXISTS user_id;
