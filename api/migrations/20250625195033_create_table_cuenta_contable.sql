-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS cuenta_contable (
	id SERIAL PRIMARY KEY,
	account_code varchar(20) NOT NULL,
	account_name varchar(100) NOT NULL,
	status bpchar(1) DEFAULT 'A'::bpchar NULL,
	user_created varchar(50) NOT NULL,
	date_created TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,
	user_updated varchar(50) NOT NULL,
	date_updated TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL
);

INSERT INTO cuenta_contable (account_code, account_name,status, user_created,date_created, user_updated,date_updated)
VALUES
  ('112100003', 'Gastos Generales', 'A', 'system',CURRENT_TIMESTAMP,'system',CURRENT_TIMESTAMP),
  ('112100003', 'Gastos de Oficina', 'A', 'system',CURRENT_TIMESTAMP,'system',CURRENT_TIMESTAMP),
  ('112100003', 'Servicios Públicos', 'A', 'system',CURRENT_TIMESTAMP,'system',CURRENT_TIMESTAMP);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS cuenta_contable;
-- +goose StatementEnd
