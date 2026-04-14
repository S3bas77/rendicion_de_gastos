-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS rendicion_detalle
(
    id SERIAL PRIMARY KEY,

    -- FK (opcional) a la cabecera. Si ya tienes la tabla rendicion_cabecera, puedes
    -- agregar el REFERENCES si lo deseas. Por ahora se deja como entero libre:
    rendicion_cabecera_id INTEGER NULL,

    -- FK (opcional) al proveedor
    proveedor_id INTEGER NULL
        REFERENCES suppliers(id)
        ON UPDATE CASCADE
        ON DELETE SET NULL,

    -- FK (opcional) a la subcategoría
    gasto_subcategoria_id INTEGER NULL
        REFERENCES gasto_subcategoria(id)
        ON UPDATE CASCADE
        ON DELETE SET NULL,

    -- Datos de respaldo
    respaldo_tipo                 VARCHAR(50)  NULL,
    respaldo_fecha                TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    respaldo_concepto             TEXT  NULL,
    respaldo_numero_factura       VARCHAR(50)  NULL,
    respaldo_numero_recibo        VARCHAR(50)  NULL,
    respaldo_numero_transaccion   VARCHAR(50)  NULL,
    respaldo_importe              NUMERIC(15,2) NOT NULL,
    respaldo_observacion          TEXT NULL,

    -- Nuevos campos de respaldo
    respaldo_razon_social         VARCHAR(200) NULL,
    respaldo_nit                  VARCHAR(30)  NULL,
    respaldo_codigo_alfanumerico  VARCHAR(50)  NULL,
    impuesto  VARCHAR(50)  NULL,
    doc_fisico VARCHAR(50) NULL,

    parent_tipo VARCHAR(50) NULL,

    -- Auditoría/estado
    status        CHAR(1)     NOT NULL DEFAULT 'A',
    user_created  VARCHAR(50) NULL,
    date_created  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_updated  VARCHAR(50) NULL,
    date_updated  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- Índices (usar NO TRANSACTION para permitir CONCURRENTLY si lo deseas)

-- Por cabecera
-- +goose NO TRANSACTION
CREATE INDEX IF NOT EXISTS idx_rendicion_detalle_cabecera_id
ON rendicion_detalle (rendicion_cabecera_id);

-- Por proveedor
-- +goose NO TRANSACTION
CREATE INDEX IF NOT EXISTS idx_rendicion_detalle_proveedor_id
ON rendicion_detalle (proveedor_id);

-- Por subcategoría
-- +goose NO TRANSACTION
CREATE INDEX IF NOT EXISTS idx_rendicion_detalle_gasto_subcategoria_id
ON rendicion_detalle (gasto_subcategoria_id);

-- Búsqueda case-insensitive por user_created
-- +goose NO TRANSACTION
CREATE INDEX IF NOT EXISTS idx_rendicion_detalle_user_created_lower
ON rendicion_detalle (lower(user_created));

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX IF EXISTS idx_rendicion_detalle_user_created_lower;
-- +goose NO TRANSACTION
DROP INDEX IF EXISTS idx_rendicion_detalle_gasto_subcategoria_id;
-- +goose NO TRANSACTION
DROP INDEX IF EXISTS idx_rendicion_detalle_proveedor_id;
-- +goose NO TRANSACTION
DROP INDEX IF EXISTS idx_rendicion_detalle_cabecera_id;

-- +goose StatementBegin
DROP TABLE IF EXISTS rendicion_detalle;
-- +goose StatementEnd
