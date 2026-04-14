-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS employee_business_units
(
    id SERIAL PRIMARY KEY,
	employee_id integer NOT NULL REFERENCES employees (id),	-- Id empleado
	business_unit_id integer NOT NULL REFERENCES business_units (id),	-- id unidad de negocio
	"default" boolean NOT NULL,	-- Valor por defecto true/false
	status char(1) NOT NULL   DEFAULT 'A'
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS employee_business_units;
-- +goose StatementEnd
