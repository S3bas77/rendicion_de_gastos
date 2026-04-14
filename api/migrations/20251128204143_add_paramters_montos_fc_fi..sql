-- +goose Up
-- +goose StatementBegin
INSERT INTO parametros
  (grupo, codigo, descripcion, valor, tipo, editable, estado, user_created)
VALUES
('APPROVED_AMOUNT_LIMIT', 'amount_limit_fc', 'Monto limite fondo cliente para aprobacion por dirección', '50000', 'double', 'true', 'A', 'admin'),
('APPROVED_AMOUNT_LIMIT', 'amount_limit_fi', 'Monto limite fondo interno para aprobacion por dirección', '1', 'double', 'true', 'A', 'admin');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
