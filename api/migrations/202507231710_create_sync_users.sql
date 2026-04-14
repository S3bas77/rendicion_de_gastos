-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS public.sync_users (
    id INTEGER PRIMARY KEY,
    username TEXT,
    email TEXT,
    full_name TEXT,
    short_name TEXT,
    locale TEXT,
    user_type INTEGER,
    enabled BOOLEAN DEFAULT TRUE,
    super_admin BOOLEAN DEFAULT FALSE,
    days_allow INTEGER,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    sync_updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_users_email ON public.sync_users(email);
CREATE INDEX IF NOT EXISTS idx_users_shortname ON public.sync_users(short_name);
CREATE INDEX IF NOT EXISTS idx_users_username ON public.sync_users(username);
CREATE INDEX IF NOT EXISTS idx_users_enabled ON public.sync_users(enabled);
CREATE INDEX IF NOT EXISTS idx_users_user_type ON public.sync_users(user_type);
CREATE INDEX IF NOT EXISTS idx_users_updated_at ON public.sync_users(updated_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_users_shortname;
DROP INDEX IF EXISTS idx_users_username;
DROP INDEX IF EXISTS idx_users_enabled;
DROP INDEX IF EXISTS idx_users_user_type;
DROP INDEX IF EXISTS idx_users_updated_at;
DROP TABLE IF EXISTS public.sync_users;
-- +goose StatementEnd
