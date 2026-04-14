-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE VIEW public.business_partners_view AS
SELECT
    combined.id,
    combined.business_unit_id,
    combined.sap_code,
    combined.name,
    combined.bank_name,
    combined.bank_account,
    combined.associated_account,
    combined.source_table -- Nueva columna para indicar la tabla de origen
FROM (
         SELECT
             CAST(employees.id AS bigint) AS id,  -- Convertir explícitamente a bigint
             employees.business_unit_id,
             employees.employee_sap_code AS sap_code,
             employees.full_name AS name,
             employees.bank_name,
             employees.bank_account,
             employees.associated_account,
             'employees' AS source_table -- Indica que este registro viene de 'employees'
         FROM employees

         UNION ALL

         SELECT
             CAST(suppliers.id AS bigint) AS id,  -- Convertir explícitamente a bigint
             suppliers.business_unit_id,
             suppliers.supplier_sap_code AS sap_code,
             suppliers.supplier_name AS name,
             suppliers.bank_name,
             suppliers.bank_account,
             suppliers.associated_account,
             'suppliers' AS source_table -- Indica que este registro viene de 'suppliers'
         FROM suppliers

         UNION ALL

         SELECT
             CAST(sap_customers.id AS bigint) AS id,  -- Convertir explícitamente a bigint
             sap_customers.business_unit_id,
             sap_customers.customer_sap_code AS sap_code,
             sap_customers.customer_name AS name,
             sap_customers.bank_name,
             sap_customers.bank_account,
             sap_customers.associated_account,
             'sap_customers' AS source_table -- Indica que este registro viene de 'sap_customers'
         FROM sap_customers
     ) combined
ORDER BY combined.name;

-- +goose StatementEnd

-- +goose Down
    DROP VIEW public.business_partners_view;
-- +goose StatementBegin
-- +goose StatementEnd
