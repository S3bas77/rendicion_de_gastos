-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS public.sync_bp_employee_trg_log (
  id            bigserial PRIMARY KEY,
  event_time    timestamptz NOT NULL DEFAULT now(),
  action        varchar(30) NOT NULL,   -- CHECK | SKIP | SOURCES | UPSERT_EMPLOYEES | PROPAGATE_ID | ERROR
  email_norm    text,
  cnt_zero      int,
  cnt_ge1       int,
  src_ge1_code  varchar(50),
  src_0_code    varchar(50),
  payload_ge1   jsonb,
  payload_0     jsonb,
  employees_id  bigint,
  error_text    text,
  note          text
);

CREATE INDEX IF NOT EXISTS ix_sync_bp_employee_trg_log_when
  ON public.sync_bp_employee_trg_log (event_time DESC);

CREATE INDEX IF NOT EXISTS ix_sync_bp_employee_trg_log_email
  ON public.sync_bp_employee_trg_log (email_norm);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS ix_sync_bp_employee_trg_log_email;
DROP INDEX IF EXISTS ix_sync_bp_employee_trg_log_when;
DROP TABLE IF EXISTS public.sync_bp_employee_trg_log;
-- +goose StatementEnd
