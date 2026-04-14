-- +goose Up
-- +goose StatementBegin
BEGIN;

CREATE TABLE IF NOT EXISTS public.sync_projects_log (
  id            bigserial PRIMARY KEY,
  log_time      timestamptz NOT NULL DEFAULT now(),
  action        text NOT NULL,              -- skip_no_code | seed_from_other_bu | upsert_insert | upsert_update | ignore_other_bu_exists
  reason        text NULL,
  pk_redis      text NULL,
  code          text NULL,
  bu_source     int NULL,
  bu_target     int NULL,
  company_db    text NULL,
  project_id    bigint NULL,
  issuer        text NULL,
  u_estado_src  smallint NULL,
  u_estado_dst  text NULL,
  message       text NULL,
  extra         jsonb NULL
);

CREATE INDEX IF NOT EXISTS idx_sync_projects_log_time   ON public.sync_projects_log (log_time DESC);
CREATE INDEX IF NOT EXISTS idx_sync_projects_log_code   ON public.sync_projects_log (code);
CREATE INDEX IF NOT EXISTS idx_sync_projects_log_action ON public.sync_projects_log (action);

COMMIT;
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
BEGIN;

DROP INDEX IF EXISTS public.idx_sync_projects_log_action;
DROP INDEX IF EXISTS public.idx_sync_projects_log_code;
DROP INDEX IF EXISTS public.idx_sync_projects_log_time;

DROP TABLE IF EXISTS public.sync_projects_log;

COMMIT;
-- +goose StatementEnd
