-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS requesting_clients (
        id SERIAL PRIMARY KEY,
        client_project_id integer NOT NULL, -- Id de cliente de proyecto
        requesting_client_name varchar(100) NOT NULL, -- nombre del cliente solicitante
        status char(1) NOT NULL DEFAULT 'A'
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS requesting_clients;
-- +goose StatementEnd
