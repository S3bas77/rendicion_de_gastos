-- +goose Up
-- +goose StatementBegin
CREATE TABLE rendicion_cabecera
(
    id SERIAL PRIMARY KEY,
    
    register_date TIMESTAMPTZ NULL,
    request_number varchar(50),
    rendicion_number varchar(50)  NOT NULL UNIQUE,
    estado_rendicion varchar(50) ,
    status char(1) NOT NULL   DEFAULT 'A',
    user_created varchar(50) NULL,
    date_created TIMESTAMPTZ  NOT NULL   DEFAULT CURRENT_TIMESTAMP,
    user_updated varchar(50) NULL,
    date_updated TIMESTAMPTZ  NOT NULL   DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS rendicion_cabecera;
-- +goose StatementEnd
