-------------------------------------------------------------------
-- Migración: roles
-------------------------------------------------------------------
-- +goose Up
-- +goose StatementBegin
CREATE TABLE roles (
    id             SERIAL      PRIMARY KEY,
    nombre         VARCHAR(255)    NOT NULL,
    descripcion    VARCHAR(500),
    estado         VARCHAR(1)      NOT NULL DEFAULT 'A',-- A=Activo | I=Inactivo
    user_created   VARCHAR(255)    NOT NULL,
    date_created   TIMESTAMPTZ       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_updated   VARCHAR(255),
    date_updated   TIMESTAMPTZ       
);

INSERT INTO roles (nombre, descripcion, estado, user_created)
VALUES('SUPERADMIN', 'Super administrador con todos los permisos', 'A', 'system');


INSERT INTO roles (nombre, descripcion, estado, user_created)
VALUES('SOLICITANTE', 'PERMISOS-SOLICITANTE', 'A', 'system');

INSERT INTO roles (nombre, descripcion, estado, user_created)
VALUES('APROBADORES', 'PERMISOS-APROBADORES', 'A', 'system');

INSERT INTO roles (nombre, descripcion, estado, user_created)
VALUES('TESORERIA', 'PERMISOS-TESORERIA', 'A', 'system');


INSERT INTO roles (nombre, descripcion, estado, user_created)
VALUES('CLIENTES', 'PERMISOS-CLIENTES', 'A', 'system');

INSERT INTO roles (nombre,descripcion,estado,user_created)
VALUES ('CONTABILIDAD','PERMISOS-CONTABILIDAD','A','System')

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS roles;
-- +goose StatementEnd