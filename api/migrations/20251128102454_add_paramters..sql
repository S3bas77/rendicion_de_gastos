-- +goose Up
-- +goose StatementBegin

INSERT INTO parametros
  (grupo, codigo, descripcion, valor, tipo, editable, estado, user_created)
VALUES
('DEFAULT_CONTABLE_ACCOUNT', 'iva_account', 'Cuenta por defecto para impuesto del 13%', '112700001', 'int', 'true', 'A', 'admin');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
