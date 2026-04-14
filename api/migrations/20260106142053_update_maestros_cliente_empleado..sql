-- +goose Up
-- +goose StatementBegin
UPDATE sap_customers
SET business_unit_id=1, cfg_expense_limit=10000, cfg_dia_mes_rendition=25;


UPDATE employees
SET business_unit_id=1, cfg_expense_limit=5000, cfg_dia_mes_rendition=30;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
