-- +goose Up
-- +goose StatementBegin
CREATE TABLE configuracion (
    id SERIAL PRIMARY KEY,
    nombre VARCHAR(255) NOT NULL,
    descripcion VARCHAR(500) NOT NULL,
    codigo VARCHAR(50) NOT NULL UNIQUE,
    valor VARCHAR(500) NOT NULL,
    tipo_dato VARCHAR(50) NOT NULL,
    estado VARCHAR(1) NOT NULL DEFAULT 'A', -- A=Activo | I=Inactivo
    fecha_creacion TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    fecha_modificacion TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    usuario_modificacion VARCHAR(255) NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS configuracion;
-- +goose StatementEnd