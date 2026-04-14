-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS overdue_payments
(
	id SERIAL PRIMARY KEY,
    business_unit_id integer NULL,
	sincronizacion_id varchar(50) NULL,
	sincronizacion_date TIMESTAMPTZ NULL,
	client_code varchar(50) NULL,
	client_name varchar(50) NULL,
	max_day_overdue integer NULL,
	total_overdue_invoice_amount numeric(10,2) NULL,	-- Monto total de mora acumulada de facturas pendientes
	qty_overdue_invoices integer NULL,	-- Cantidad de facturas vencidas
	total_overdue_expenses numeric(10,2) NULL,	-- Monto total acumluda de notas de debito
	qty_overdue_expenses integer NULL,	-- Cantidad de reembolsos vencidos
	status char(1) NOT NULL   DEFAULT 'A',
	user_created varchar(50) NULL,
	date_created TIMESTAMPTZ  NOT NULL   DEFAULT CURRENT_TIMESTAMP,
	user_updated varchar(50) NULL,
	date_updated TIMESTAMPTZ NOT NULL   DEFAULT CURRENT_TIMESTAMP
);
INSERT INTO overdue_payments (business_unit_id, sincronizacion_id, sincronizacion_date, client_code, client_name, max_day_overdue, total_overdue_invoice_amount, qty_overdue_invoices, total_overdue_expenses, qty_overdue_expenses, status)
VALUES
    (1, 'sync_001', '2023-06-22 12:00:00', 'C001', 'Cliente Uno', 30, 1000.00, 5, 200.00, 2, 'A'),
    (1, 'sync_002', '2023-06-22 12:00:00', 'C002', 'Cliente Dos', 60, 1500.00, 3, 300.00, 1, 'A'),
    (2, 'sync_003', '2023-06-22 12:00:00', 'C003', 'Cliente Tres',   90, 2000.00, 4, 400.00, 3, 'A'),
    (2, 'sync_004', '2023-06-22 12:00:00', 'C004', 'Cliente Cuatro', 120, 2500.00, 2, 500.00, 1, 'A');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS overdue_payments;
-- +goose StatementEnd
