-- +goose Up
-- +goose StatementBegin

-- Tabla de cabecera de rendiciones de gastos
CREATE TABLE IF NOT EXISTS expense_renditions (
    id SERIAL PRIMARY KEY,
    rendition_number VARCHAR(50) NOT NULL UNIQUE,   -- Ej.: '1-GG25-R-1000900'

    request_number_id VARCHAR(50) NOT NULL 
        REFERENCES expense_requests(request_number)  
        ON UPDATE CASCADE ON DELETE RESTRICT,   -- FK a la solicitud de anticipo/rendición

    presentation_date TIMESTAMPTZ ,
    total_advance NUMERIC(10,2) NOT NULL,
    total_amount NUMERIC(10,2) NOT NULL,
    balance NUMERIC(10,2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'Pendiente',

    -- Seguimiento
    user_created VARCHAR(50),
    date_created TIMESTAMPTZ  DEFAULT CURRENT_TIMESTAMP,
    user_updated VARCHAR(50),
    date_updated TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Tabla de líneas de detalle de cada rendición
CREATE TABLE IF NOT EXISTS expense_rendition_detail (
    id SERIAL PRIMARY KEY,

    -- FK a la cabecera de rendición (debe apuntar a expense_renditions.id)
    expense_rendition_id INTEGER NOT NULL
        REFERENCES expense_renditions(id)
        ON UPDATE CASCADE ON DELETE CASCADE,

    line_number INTEGER,
    support_type VARCHAR(20) NOT NULL,
    invoice_date DATE NOT NULL,
    expense_account VARCHAR(20),
    concept TEXT,
    provider VARCHAR(100),
    nit VARCHAR(20),
    invoice_number VARCHAR(50),
    amount NUMERIC(10,2) NOT NULL,

    -- Seguimiento
    user_created VARCHAR(50),
    date_created TIMESTAMPTZ  DEFAULT CURRENT_TIMESTAMP,
    user_updated VARCHAR(50),
    date_updated TIMESTAMPTZ  DEFAULT CURRENT_TIMESTAMP,

    -- Asegura unicidad de cada línea dentro de la rendición
    CONSTRAINT uq_rendition_line UNIQUE (expense_rendition_id, line_number)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS expense_rendition_detail;
DROP TABLE IF EXISTS expense_renditions;

-- +goose StatementEnd
