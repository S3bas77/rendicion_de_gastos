-- +goose Up
-- +goose StatementBegin
ALTER TABLE expense_requests ADD nro_pago_sap varchar(30) NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
