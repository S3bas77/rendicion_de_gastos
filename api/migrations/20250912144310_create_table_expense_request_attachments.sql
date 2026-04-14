-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS public.expense_request_attachments (
    id                  bigserial PRIMARY KEY,
    expense_request_id  int4 NULL,                    -- ← ahora puede ser NULL (sin FK)
    object_key          text NOT NULL,                -- p.ej.: solicitud/123/uuid.pdf
    file_name           text NOT NULL,                -- nombre original (para mostrar)
    content_type        text NOT NULL,                -- application/pdf, image/png, etc.
    size_bytes          bigint NOT NULL DEFAULT 0,
    checksum_sha256     text NULL,                    -- opcional, integridad
    uploaded_by         int4 NOT NULL,                -- usuario (id) del JWT
    uploaded_at         timestamptz NOT NULL DEFAULT now(),
    request_type        text NOT NULL,
    status              varchar(20) NOT NULL DEFAULT 'ACTIVE',
    -- CONSTRAINT uq_exp_req_obj UNIQUE (expense_request_id, object_key),   -- ← se elimina
    CONSTRAINT ck_era_status CHECK (status IN ('ACTIVE','DELETED'))
);

-- Índices normales
CREATE INDEX IF NOT EXISTS idx_era_req    ON public.expense_request_attachments(expense_request_id);
CREATE INDEX IF NOT EXISTS idx_era_status ON public.expense_request_attachments(status);

-- Unicidad equivalente a la constraint eliminada, pero con soporte para NULL:
--  a) cuando SÍ hay expense_request_id
CREATE UNIQUE INDEX IF NOT EXISTS uq_era_req_obj_notnull
    ON public.expense_request_attachments(expense_request_id, object_key)
    WHERE expense_request_id IS NOT NULL;

--  b) cuando NO hay expense_request_id (evita duplicar el mismo object_key "huérfano")
CREATE UNIQUE INDEX IF NOT EXISTS uq_era_obj_when_null
    ON public.expense_request_attachments(object_key)
    WHERE expense_request_id IS NULL;
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
-- Quitar índices únicos parciales
DROP INDEX IF EXISTS uq_era_obj_when_null;
DROP INDEX IF EXISTS uq_era_req_obj_notnull;

-- Índices normales originales
DROP INDEX IF EXISTS idx_era_status;
DROP INDEX IF EXISTS idx_era_req;

-- Tabla
DROP TABLE IF EXISTS public.expense_request_attachments;
-- +goose StatementEnd
