-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS business_units_bank_accounts (
                                                            id SERIAL PRIMARY KEY,                         -- Identificador único de la cuenta
                                                            account_number VARCHAR(50) NOT NULL,            -- Número de cuenta
    bank_name VARCHAR(100) NOT NULL,                -- Nombre del banco
    account_type VARCHAR(50) NOT NULL,              -- Tipo de cuenta (ahorros, corriente, etc.)
    currency_type_id INT NOT NULL REFERENCES public.currency_type(id) ON UPDATE CASCADE ON DELETE CASCADE,  -- Moneda de la cuenta (por ejemplo: USD, EUR, etc.)
    business_unit_id INT NOT NULL REFERENCES public.business_units(id) ON UPDATE CASCADE ON DELETE CASCADE, -- Relación con la unidad de negocio (como el dueño de la cuenta)
    status CHAR(1) NOT NULL DEFAULT 'A',           -- Estado de la cuenta (por ejemplo: 'A' para activa, 'I' para inactiva)
    user_created VARCHAR(50) NULL,                  -- Usuario que creó la cuenta
    date_created TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,  -- Fecha y hora de creación
    user_updated VARCHAR(50) NULL,                  -- Usuario que actualizó la cuenta (si aplica)
    date_updated TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP, -- Fecha y hora de la última actualización
    is_default BOOLEAN DEFAULT FALSE,
    associated_account_code    VARCHAR(50) NOT NULL,
    CONSTRAINT unique_account_number UNIQUE(account_number)   -- Garantiza que no se repitan números de cuenta
    );

CREATE INDEX idx_bank_accounts_account_number ON business_units_bank_accounts(account_number);
CREATE INDEX idx_bank_accounts_bank_name ON business_units_bank_accounts(bank_name);


CREATE OR REPLACE FUNCTION enforce_single_default_account()
RETURNS TRIGGER AS $$
BEGIN
  IF NEW.is_default THEN
UPDATE public.business_units_bank_accounts
SET is_default = FALSE
WHERE business_unit_id = NEW.business_unit_id
  AND id <> NEW.id;
END IF;
RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_enforce_single_default_account
    BEFORE INSERT OR UPDATE ON public.business_units_bank_accounts
                         FOR EACH ROW
                         EXECUTE FUNCTION enforce_single_default_account();

INSERT INTO business_units_bank_accounts (
    account_number,
    associated_account_code,
    bank_name,
    account_type,
    currency_type_id,
    business_unit_id,
    status,
    user_created,
    date_created,
    user_updated,
    date_updated
)
VALUES
    -- MORENO BALDIVIESO SRL  (business_unit_id = 1)
    ('4010900602',        '111400001', 'Banco Mercantil Santa Cruz',   'Corriente', 1, 2, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('6353170013',        '111400002', 'Banco Bisa',                   'Corriente', 1, 2, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('144066210',         '111400003', 'Banco Union',                  'Ahorros',   1, 2, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('2015088316362',     '111400004', 'Banco de Credito',             'Corriente', 1, 2, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('1041347007',        '111400005', 'Banco Economico',              'Corriente', 1, 2, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('100-0323590',       '111400006', 'Banco Nacional de Bolivia',    'Corriente', 1, 2, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('4010900591',        '111500001', 'Banco Mercantil Santa Cruz',   'Corriente', 1, 2, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('6353172016',        '111500002', 'Banco Bisa',                   'Corriente', 1, 2, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('100607877',         '111500004', 'Banco BBA Americas',           'Corriente', 1, 2, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- MB LITIGIOS SRL  (business_unit_id = 2)
    ('564737-001-4',      '111400002', 'Banco Bisa',                   'Corriente', 1, 7, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('564737-201-7',      '111500002', 'Banco Bisa',                   'Corriente', 1, 7, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- MB SERVICIOS REGULATORIOS SRL  (business_unit_id = 3)
    ('201-5085069-3-64',  '111400001', 'Banco de Credito',             'Corriente', 1, 8, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('201-5057116-2-01',  '111500004', 'Banco Credito',                'Corriente', 1, 8, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('1309396706',        '111500001', 'TERRABANK',                    'Corriente', 1, 8, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- ESTUDIO DE ABOGADOS SOCIEDAD CIVIL  (business_unit_id = 4)
    ('1000244135',        '111400001', 'Banco Nacional de Bolivia',    'Corriente', 1, 6, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('701-5043362-3-87',  '111400002', 'Banco de Credito',             'Corriente', 1, 6, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('1400609531',        '111500001', 'Banco Nacional de Bolivia',    'Corriente', 1, 6, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('701-5043124-2-73',  '111500002', 'Banco de Credito',             'Corriente', 1, 6, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- MB NEGOCIOS SRL  (business_unit_id = 5)
    ('2015044370364',     '111400004', 'Banco BCP',                    'Corriente', 1, 5, 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS business_units_bank_accounts;
-- +goose StatementEnd
