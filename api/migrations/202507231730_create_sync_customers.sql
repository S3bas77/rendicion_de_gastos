-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS public.sync_customers (
    id INTEGER PRIMARY KEY,
    name TEXT,
    trade_name TEXT,
    display_name TEXT,
    email TEXT,
    phone TEXT,
    address TEXT,
    city TEXT,
    state TEXT,
    country TEXT,
    postal_code TEXT,
    nit TEXT,
    primary_external_code TEXT,
    code TEXT,
    color TEXT,

    cmr_required_documents TEXT,
    cmr_pay_tms TEXT,
    number TEXT,

    billing_limit_date INTEGER,
    recepction_limit_date INTEGER,

    dms_integration INTEGER,
    with_iva INTEGER,
    value_tax INTEGER,
    enterprise_group INTEGER,
    payment_days INTEGER,
    national INTEGER,

    status TEXT,
    status_marking TEXT,
    enabled BOOLEAN,

    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    sync_updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_customers_external_code ON public.sync_customers(primary_external_code);
CREATE INDEX IF NOT EXISTS idx_customers_nit ON public.sync_customers(nit);
CREATE INDEX IF NOT EXISTS idx_customers_name ON public.sync_customers(name);
CREATE INDEX IF NOT EXISTS idx_customers_status ON public.sync_customers(status);
CREATE INDEX IF NOT EXISTS idx_customers_country ON public.sync_customers(country);
CREATE INDEX IF NOT EXISTS idx_customers_enabled ON public.sync_customers(enabled);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_customers_external_code;
DROP INDEX IF EXISTS idx_customers_nit;
DROP INDEX IF EXISTS idx_customers_name;
DROP INDEX IF EXISTS idx_customers_status;
DROP INDEX IF EXISTS idx_customers_country;
DROP INDEX IF EXISTS idx_customers_enabled;
DROP TABLE IF EXISTS public.sync_customers;
-- +goose StatementEnd
