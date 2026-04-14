-------------------------------------------------------------------
-- Migración: persona
-------------------------------------------------------------------
-- +goose Up
-- +goose StatementBegin
CREATE TABLE persona (
    id                 SERIAL      PRIMARY KEY,
    nombre             VARCHAR(255) NOT NULL,
    apellido_paterno   VARCHAR(255) NOT NULL,
    apellido_materno   VARCHAR(255) NOT NULL,
    carnet_identidad   VARCHAR(50)  NOT NULL,
    tipo_documento     VARCHAR(50),
    correo             VARCHAR(255),
    direccion          VARCHAR(500),
    estado             VARCHAR(1)   NOT NULL DEFAULT 'A',-- A=Activo | I=Inactivo
    user_created       VARCHAR(255) NOT NULL,
    date_created       TIMESTAMPTZ    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_updated       VARCHAR(255),
    date_updated       TIMESTAMPTZ    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO persona (nombre, apellido_paterno, apellido_materno, carnet_identidad, tipo_documento, correo, direccion, estado, user_created)
VALUES
  ('Juan', 'Pérez', 'Gómez', '12345678', 'DNI', 'juan.perez@example.com', 'Calle Falsa 123', 'A', 'system');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS persona;
-- +goose StatementEnd