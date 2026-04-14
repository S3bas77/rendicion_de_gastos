-- +goose Up
-- +goose StatementBegin
INSERT INTO configuracion (nombre, descripcion, codigo, valor, tipo_dato, estado, usuario_modificacion) 
VALUES
('Máximo de días de mora del cliente', 'Valor máximo de comparación para los días de cliente en mora.', 'MAXIMO_MORA_CLIENTE_DIAS', '60', 'NUMERICO', 'A', 'admin'),
('Límite de monto de gasto corporativo', 'Monto máximo para aprobación directa de gastos corporativos.', 'LIMITE_MONTO_GASTO_CORPORATIVO', '2000', 'NUMERICO', 'A', 'admin'),
('Límite de monto de gasto reembolsable', 'Monto máximo para aprobación directa de gastos reembolsables.', 'LIMITE_MONTO_GASTO_REEMBOSABLE', '2000', 'NUMERICO', 'A', 'admin'),
('Día mínimo del mes para fecha de presentación RG', 'Día mínimo del mes permitido para la validación de fecha de presentación RG.', 'DIA_MES_MINIMO_FECHA_PRESENTACION_RG', '30', 'NUMERICO', 'A', 'admin'),
('Día máximo del mes para fecha de presentación RG', 'Día máximo del mes permitido para la validación de fecha de presentación RG.', 'DIA_MES_MAXIMO_FECHA_PRESENTACION_RG', '30', 'NUMERICO', 'A', 'admin');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM configuracion
WHERE codigo IN (
    'MAXIMO_MORA_CLIENTE_DIAS',
    'LIMITE_MONTO_GASTO_CORPORATIVO',
    'LIMITE_MONTO_GASTO_REEMBOSABLE',
    'DIA_MES_MINIMO_FECHA_PRESENTACION_RG',
    'DIA_MES_MAXIMO_FECHA_PRESENTACION_RG'
);
-- +goose StatementEnd
