-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS gasto_categoria
(
	id SERIAL PRIMARY KEY,
	name varchar(50) NULL UNIQUE,
	status char(1) NOT NULL   DEFAULT 'A',
	user_created varchar(50) NOT NULL,
	date_created TIMESTAMPTZ NOT NULL   DEFAULT CURRENT_TIMESTAMP,
	user_updated varchar(50) NOT NULL,
	date_updated TIMESTAMPTZ NOT NULL   DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO
    gasto_categoria ( name,  status, user_created,date_created,user_updated,date_updated)
VALUES
    (  'Papelería', 'A', 'system',CURRENT_TIMESTAMP,'system',CURRENT_TIMESTAMP),
    ( 'Servicios Básicos', 'A', 'system',CURRENT_TIMESTAMP,'system',CURRENT_TIMESTAMP);
-- +goose StatementEnd
    
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS gasto_categoria;
-- +goose StatementEnd
