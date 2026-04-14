-- +goose Up
-- +goose StatementBegin
UPDATE permisos
SET nombre='Solicitud Fondos Internos'
WHERE nombre='Fondos internos';

UPDATE permisos
SET nombre='Solicitud Fondos Clientes'
WHERE nombre='Fondos cliente';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
