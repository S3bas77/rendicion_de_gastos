-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS positions (
        id SERIAL PRIMARY KEY,
        position_code varchar(5) NOT NULL, -- Id empleado
        position_name varchar(50) NOT NULL, -- id unidad de negocio
        status char(1) NOT NULL DEFAULT 'A'
    );

INSERT INTO
    positions (position_code, position_name, status)
VALUES
    ('A1', 'Asociado', 'A'),
    ('A2', 'Asociado', 'A'),
    ('Acont', 'Auxiliar Contable', 'A'),
    ('Acont', 'Analista de Cuentas por Cobrar', 'A'),
    ('Acont', 'Analista Contable', 'A'),
    ('AMKT', 'Analista de Marketing', 'A'),
    ('ANEG', 'Analista de Negocios', 'A');

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS positions;

-- +goose StatementEnd