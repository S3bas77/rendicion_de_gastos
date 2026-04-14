-- +goose Up
INSERT INTO public.parametros
    (grupo, codigo, descripcion, valor, tipo, editable, setting_key, setting_value, estado, user_created)
VALUES
    (
        'SAP',
        'SAP_CASHFLOW_LINE_ITEM_ID',
        'ID de línea de flujo de caja para CashFlowAssignments en VendorPayment (Outgoing Payments).',
        '17',
        'int',
        'S',
        'SAP_CASHFLOW_LINE_ITEM_ID',
        '17',
        'A',
        'goose'
    );

-- +goose Down
DELETE FROM public.parametros
WHERE codigo = 'SAP_CASHFLOW_LINE_ITEM_ID'
  AND (setting_key = 'SAP_CASHFLOW_LINE_ITEM_ID' OR setting_key IS NULL);
