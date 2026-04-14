-------------------------------------------------------------------
-- Migración: grupos
-------------------------------------------------------------------
-- +goose Up
-- +goose StatementBegin
CREATE TABLE grupos (
    id             SERIAL      PRIMARY KEY,
    nombre         VARCHAR(255)    NOT NULL,
    descripcion    VARCHAR(500),
    estado         VARCHAR(1)      NOT NULL DEFAULT 'A',-- A=Activo | I=Inactivo
    user_created   VARCHAR(255)    NOT NULL,
    date_created   TIMESTAMPTZ       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_updated   VARCHAR(255),
    date_updated   TIMESTAMPTZ       NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO grupos (nombre, descripcion, estado, user_created)
VALUES
  ('GRUPO_ADMIN', 'Grupo de  administradores', 'A', 'system'),
  ('GRUPO_SOLICITANTE', 'Grupo de solicitantes', 'A', 'system'),
  ('GRUPO_APROBADOR_AREA', 'Grupo de  aprobadores de gastos internos', 'A', 'system'),
  ('GRUPO_APROBADOR_PROYECTO', 'Grupo de  aprobadores de gastos externos', 'A', 'system'),
  ('GRUPO_APROBADOR_DIRECCION', 'Grupo de aprobadores de montos', 'A', 'system'),
  ('GRUPO_TESORERIA', 'Grupo de tesoreros', 'A', 'system'),
  ('GRUPO_CONTABILIDAD', 'Grupo de contadores', 'A', 'system'),
  ('GRUPO_CLIENTE', 'Grupo de clientes', 'A', 'system');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS grupos;
-- +goose StatementEnd