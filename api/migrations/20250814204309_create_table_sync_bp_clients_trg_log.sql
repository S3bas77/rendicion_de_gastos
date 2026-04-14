-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS public.sync_bp_clients_log (
  id               bigserial PRIMARY KEY,
  event_time       timestamptz NOT NULL DEFAULT now(),
  action           varchar(20) NOT NULL,          -- 'insert' | 'update' | 'skip'
  reason           varchar(50),                   -- motivo del skip (p.ej., 'status<>tYES')
  pk_redis         varchar(200),
  card_code        varchar(50),
  bu_source        int4,
  bu_target        int4,
  client_id        bigint,
  status           varchar(50),
  u_embaidtm       varchar(50),
  issuer           text,
  message          text                           -- info adicional
);

CREATE INDEX IF NOT EXISTS idx_sync_bp_clients_log_when
  ON public.sync_bp_clients_log (event_time DESC);

CREATE INDEX IF NOT EXISTS idx_sync_bp_clients_log_key
  ON public.sync_bp_clients_log (card_code, bu_target, client_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_sync_bp_clients_log_key;
DROP INDEX IF EXISTS idx_sync_bp_clients_log_when;
DROP TABLE IF EXISTS public.sync_bp_clients_log;
-- +goose StatementEnd
