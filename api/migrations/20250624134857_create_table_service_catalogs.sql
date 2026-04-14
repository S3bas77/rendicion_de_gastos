-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS service_catalogs
(
	id SERIAL PRIMARY KEY,
	service_name varchar(200) NOT NULL,	-- nombre del servicio
	status char(1) NOT NULL   DEFAULT 'A',
	user_created varchar(50) NULL,
	date_created TIMESTAMPTZ NOT NULL   DEFAULT CURRENT_TIMESTAMP,
	user_updated varchar(50) NULL,
	date_updated TIMESTAMPTZ NOT NULL   DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO
    service_catalogs (service_name, status, user_created)
VALUES
    ('Servicio1', 'A', 'system'),
    ('Servicio2', 'A', 'system'),
    ('Servicio3', 'A', 'system'),
    ('Servicio4', 'A', 'system'),
    ('Servicio5', 'A', 'system'),
    ('Servicio6', 'A', 'system'),
    ('Servicio7', 'A', 'system'),
    ('Servicio8', 'A', 'system');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS service_catalogs;
-- +goose StatementEnd
