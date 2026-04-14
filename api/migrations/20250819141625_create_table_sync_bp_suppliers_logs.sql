-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS public.sync_bp_suppliers_logs (
  id                 BIGSERIAL PRIMARY KEY,
  event_time         TIMESTAMPTZ NOT NULL DEFAULT now(),
  op                 VARCHAR(50),                -- 'insert' | 'update' | 'skip'
  supplier_id        BIGINT,
  supplier_sap_code  VARCHAR(50),
  bu_param           INT,
  bu_effective       INT,
  message            TEXT,
  sync_row           JSONB
);
-- (Opcional) Índices útiles para consultas frecuentes
-- CREATE INDEX IF NOT EXISTS idx_suppl_logs_event_time ON public.sync_bp_suppliers_logs(event_time);
-- CREATE INDEX IF NOT EXISTS idx_suppl_logs_supplier_id ON public.sync_bp_suppliers_logs(supplier_id);
-- CREATE INDEX IF NOT EXISTS idx_suppl_logs_sap_code ON public.sync_bp_suppliers_logs(supplier_sap_code);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
-- (Si creaste los índices opcionales arriba, elimínalos aquí)
-- DROP INDEX IF EXISTS public.idx_suppl_logs_sap_code;
-- DROP INDEX IF EXISTS public.idx_suppl_logs_supplier_id;
-- DROP INDEX IF EXISTS public.idx_suppl_logs_event_time;

DROP TABLE IF EXISTS public.sync_bp_suppliers_logs;
-- +goose StatementEnd
