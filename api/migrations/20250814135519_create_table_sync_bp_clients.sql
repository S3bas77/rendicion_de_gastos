-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS public.sync_bp_clients (
  id                int4 NULL,
  pk_redis          text PRIMARY KEY,   -- "<business_unit_id>:<card_code>"
  u_embaidtm        text,
  card_code         text,
  legal_name        text NOT NULL,
  trade_name        text,
  nationality_type  text,
  id_doc_type       text,
  id_number         text,
  nit_tm            text,
  country           text,
  city              text,
  legal_sector      text,
  debtor_account    text,
  status            text,
  phone_number text NULL,
  cellular text NULL,
  currency text NULL,
  email_address text NULL,
  business_unit_id  int4,
  contact_name      text,
  contact_email     text,
  issuer            text,                       -- campo nuevo
  sync_updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sync_bp_clients_bu_code
  ON public.sync_bp_clients (business_unit_id, card_code);

CREATE INDEX IF NOT EXISTS idx_sync_bp_clients_contact_email
  ON public.sync_bp_clients (contact_email);

CREATE INDEX IF NOT EXISTS idx_sync_bp_clients_cardcode
  ON public.sync_bp_clients (card_code);

CREATE INDEX IF NOT EXISTS idx_sync_bp_clients_cardcode_sync
  ON public.sync_bp_clients (card_code, sync_updated_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_sync_bp_clients_cardcode_sync;
DROP INDEX IF EXISTS idx_sync_bp_clients_cardcode;
DROP INDEX IF EXISTS idx_sync_bp_clients_contact_email;
DROP INDEX IF EXISTS idx_sync_bp_clients_bu_code;

DROP TABLE IF EXISTS public.sync_bp_clients;
-- +goose StatementEnd
