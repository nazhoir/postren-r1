-- TASK-019: API tokens need an owning user so mutations (payments, audit) can
-- attribute an actor. Applied after the approved R1 schema.
ALTER TABLE api_token ADD COLUMN user_id text REFERENCES "user"(id);
CREATE INDEX api_token_user_idx ON api_token (user_id);
