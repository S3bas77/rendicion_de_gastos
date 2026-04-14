-- +goose Up
-- +goose StatementBegin
CREATE TABLE public.sync_bp_suppliers (
    id INTEGER,                                      -- Nuevo ID opcional, no es PK, acepta NULL
    card_code text,
    card_name TEXT,
    card_foreign_name TEXT,
    federal_tax_id TEXT,
    currency TEXT,
    card_type text,
    group_code INTEGER,
    phone1 TEXT,
    cellular TEXT,
    email_address TEXT,
    industry INTEGER,
    debitor_account TEXT,
    properties1 TEXT,
    properties2 TEXT,
    properties3 TEXT,
    u_clien_padre TEXT,
    u_embaidtm text,
    valid TEXT,
    frozen TEXT,
    id_business_units INTEGER,
    sync_updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    pk_redis text NOT NULL,
    CONSTRAINT pk_sync_bp_suppliers_pk_redis PRIMARY KEY (pk_redis)
);

-- Índices útiles para búsquedas y filtros
CREATE INDEX idx_bp_suppliers_card_name ON public.sync_bp_suppliers USING btree (card_name);
CREATE INDEX idx_bp_suppliers_email_address ON public.sync_bp_suppliers USING btree (email_address);
CREATE INDEX idx_bp_suppliers_federal_tax_id ON public.sync_bp_suppliers USING btree (federal_tax_id);
CREATE INDEX idx_bp_suppliers_group_code ON public.sync_bp_suppliers USING btree (group_code);
CREATE INDEX idx_bp_suppliers_valid ON public.sync_bp_suppliers USING btree (valid);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_bp_suppliers_group_code;
DROP INDEX IF EXISTS idx_bp_suppliers_valid;
DROP INDEX IF EXISTS idx_bp_suppliers_email_address;
DROP INDEX IF EXISTS idx_bp_suppliers_card_name;
DROP INDEX IF EXISTS idx_bp_suppliers_federal_tax_id;
DROP TABLE IF EXISTS public.sync_bp_suppliers;
-- +goose StatementEnd
