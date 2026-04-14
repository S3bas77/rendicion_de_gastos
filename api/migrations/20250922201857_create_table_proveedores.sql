-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS proveedores (
    id SERIAL PRIMARY KEY,
    nombre        VARCHAR(150) NOT NULL,
    nit           VARCHAR(50)  NOT NULL UNIQUE,
    status        CHAR(1)      NOT NULL DEFAULT 'A',
    user_created  VARCHAR(50)  NULL,
    date_created  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_updated  VARCHAR(50)  NULL,
    date_updated  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Índice útil para búsquedas por nombre
CREATE INDEX IF NOT EXISTS idx_proveedores_nombre ON proveedores (nombre);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS proveedores;
-- +goose StatementEnd
