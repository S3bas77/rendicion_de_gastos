-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS gasto_subcategoria
(
	id SERIAL PRIMARY KEY,
    gasto_categoria_id integer NOT NULL REFERENCES gasto_categoria (id),
    cuenta_contable_id integer REFERENCES cuenta_contable (id),
	name varchar(50) NULL,
	cuenta_contable_nro varchar(20) NOT NULL,
	status char(1) NOT NULL   DEFAULT 'A',
	user_created varchar(50) NOT NULL,
	date_created TIMESTAMPTZ NOT NULL   DEFAULT CURRENT_TIMESTAMP,
	user_updated varchar(50) NOT NULL,
	date_updated TIMESTAMPTZ NOT NULL   DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO
    gasto_subcategoria (gasto_categoria_id,cuenta_contable_id, name, cuenta_contable_nro,status, user_created,date_created,user_updated,date_updated)
VALUES
    (1, 1,'Tóner y Cartuchos',      '112100003',   'A', 'system',CURRENT_TIMESTAMP,'system',CURRENT_TIMESTAMP),
    (1, 1,'Cuadernos y Carpetas',   '112100003',   'A', 'system',CURRENT_TIMESTAMP,'system',CURRENT_TIMESTAMP),
    (2, 2,'Electricidad',           '112100003',    'A', 'system ',CURRENT_TIMESTAMP,'system',CURRENT_TIMESTAMP),
    (2, 2, 'Agua',                  '112100003',    'A', 'system',CURRENT_TIMESTAMP,'system',CURRENT_TIMESTAMP),
    (2, 2,'Internet',               '112100003',    'A', 'system',CURRENT_TIMESTAMP,'system',CURRENT_TIMESTAMP),
    (2, 2, 'Teléfono',              '112100003',    'A', 'system',CURRENT_TIMESTAMP,'system',CURRENT_TIMESTAMP);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS gasto_subcategoria;
-- +goose StatementEnd