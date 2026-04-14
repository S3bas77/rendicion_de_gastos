-- +goose Up
-- +goose StatementBegin

INSERT INTO parametros
  (grupo, codigo, descripcion, valor, tipo, editable, estado, user_created)
VALUES
('DEFAULT_CONTABLE_ACCOUNT', 'it_retenciones_por_pagar_account', 'Cuenta por defecto el IT', '211600008', 'int', 'true', 'A', 'admin'),
('DEFAULT_CONTABLE_ACCOUNT', 'rc_iva_retenciones_de_servicio_account', 'Cuenta por defecto para RC-IVA', '211600013', 'int', 'true', 'A', 'admin'),
('DEFAULT_CONTABLE_ACCOUNT', 'gasto_a_cuenta_de_cliente_account', 'Cuenta por defecto para gasto de cliente', '112100003 ', 'int', 'true', 'A', 'admin');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
