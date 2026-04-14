-- +goose Up
-- +goose StatementBegin
BEGIN;

ALTER TABLE public.employees
  DROP CONSTRAINT IF EXISTS employees_business_unit_id_fkey;
ALTER TABLE public.employees
  ADD CONSTRAINT employees_business_unit_id_fkey
  FOREIGN KEY (business_unit_id) REFERENCES public.business_units(id);

ALTER TABLE public.suppliers
  DROP CONSTRAINT IF EXISTS suppliers_business_unit_id_fkey;
ALTER TABLE public.suppliers
  ADD CONSTRAINT suppliers_business_unit_id_fkey
  FOREIGN KEY (business_unit_id) REFERENCES public.business_units(id);

ALTER TABLE public.expense_request_events
  DROP CONSTRAINT IF EXISTS expense_request_events_group_id_fkey;
ALTER TABLE public.expense_request_events
  ADD CONSTRAINT expense_request_events_group_id_fkey
  FOREIGN KEY (group_id) REFERENCES public.grupos(id);

ALTER TABLE public.expense_request_events
  DROP CONSTRAINT IF EXISTS expense_request_events_usuario_asignado_id_fkey;
ALTER TABLE public.expense_request_events
  ADD CONSTRAINT expense_request_events_usuario_asignado_id_fkey
  FOREIGN KEY (usuario_asignado_id) REFERENCES public.usuario(id);

ALTER TABLE public.sap_customers
  DROP CONSTRAINT IF EXISTS sap_customers_business_unit_id_fkey;
ALTER TABLE public.sap_customers
  ADD CONSTRAINT sap_customers_business_unit_id_fkey
  FOREIGN KEY (business_unit_id) REFERENCES public.business_units(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_bank_account_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_bank_account_id_fkey
  FOREIGN KEY (bank_account_id) REFERENCES public.business_units_bank_accounts(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_business_unit_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_business_unit_id_fkey
  FOREIGN KEY (business_unit_id) REFERENCES public.business_units(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_client_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_client_id_fkey
  FOREIGN KEY (client_id) REFERENCES public.sap_customers(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_currency_type_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_currency_type_id_fkey
  FOREIGN KEY (currency_type_id) REFERENCES public.currency_type(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_employee_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_employee_id_fkey
  FOREIGN KEY (employee_id) REFERENCES public.employees(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_group_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_group_id_fkey
  FOREIGN KEY (group_id) REFERENCES public.grupos(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_payment_type_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_payment_type_id_fkey
  FOREIGN KEY (payment_type_id) REFERENCES public.payment_type(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_practical_area_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_practical_area_id_fkey
  FOREIGN KEY (practical_area_id) REFERENCES public.practical_areas(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_priority_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_priority_id_fkey
  FOREIGN KEY (priority_id) REFERENCES public.priority(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_project_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_project_id_fkey
  FOREIGN KEY (project_id) REFERENCES public.projects(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_request_status_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_request_status_id_fkey
  FOREIGN KEY (request_status_id) REFERENCES public.estados_solicitudes(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_request_type_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_request_type_id_fkey
  FOREIGN KEY (request_type_id) REFERENCES public.request_type(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_requesting_client_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_requesting_client_id_fkey
  FOREIGN KEY (requesting_client_id) REFERENCES public.requesting_clients(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_usuario_asignado_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_usuario_asignado_id_fkey
  FOREIGN KEY (usuario_asignado_id) REFERENCES public.usuario(id);

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_usuario_owner_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_usuario_owner_id_fkey
  FOREIGN KEY (usuario_owner_id) REFERENCES public.usuario(id);

ALTER TABLE public.expense_rendition_detail
  DROP CONSTRAINT IF EXISTS expense_rendition_detail_expense_rendition_id_fkey;
ALTER TABLE public.expense_rendition_detail
  ADD CONSTRAINT expense_rendition_detail_expense_rendition_id_fkey
  FOREIGN KEY (expense_rendition_id) REFERENCES public.expense_renditions(id);

ALTER TABLE public.expense_assignment_rules
  DROP CONSTRAINT IF EXISTS expense_assignment_rules_group_id;
ALTER TABLE public.expense_assignment_rules
  ADD CONSTRAINT expense_assignment_rules_group_id
  FOREIGN KEY (group_id) REFERENCES public.grupos(id);

ALTER TABLE public.expense_request_executions
  DROP CONSTRAINT IF EXISTS expense_request_executions_expense_request_id_fkey;
ALTER TABLE public.expense_request_executions
  ADD CONSTRAINT expense_request_executions_expense_request_id_fkey
  FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id);

ALTER TABLE public.expense_request_modifications
  DROP CONSTRAINT IF EXISTS expense_request_modifications_expense_request_id_fkey;
ALTER TABLE public.expense_request_modifications
  ADD CONSTRAINT expense_request_modifications_expense_request_id_fkey
  FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id);

ALTER TABLE public.expense_request_logs
  DROP CONSTRAINT IF EXISTS expense_request_logs_expense_request_id_fkey;
ALTER TABLE public.expense_request_logs
  ADD CONSTRAINT expense_request_logs_expense_request_id_fkey
  FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id);

ALTER TABLE public.expense_disbursements
  DROP CONSTRAINT IF EXISTS expense_disbursements_expense_request_id_fkey;
ALTER TABLE public.expense_disbursements
  ADD CONSTRAINT expense_disbursements_expense_request_id_fkey
  FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id);

ALTER TABLE public.disbursements
  DROP CONSTRAINT IF EXISTS disbursements_expense_request_id_fkey;
ALTER TABLE public.disbursements
  ADD CONSTRAINT disbursements_expense_request_id_fkey
  FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id);

COMMIT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
BEGIN;

ALTER TABLE public.disbursements
  DROP CONSTRAINT IF EXISTS disbursements_expense_request_id_fkey;
ALTER TABLE public.disbursements
  ADD CONSTRAINT disbursements_expense_request_id_fkey
  FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_disbursements
  DROP CONSTRAINT IF EXISTS expense_disbursements_expense_request_id_fkey;
ALTER TABLE public.expense_disbursements
  ADD CONSTRAINT expense_disbursements_expense_request_id_fkey
  FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_request_logs
  DROP CONSTRAINT IF EXISTS expense_request_logs_expense_request_id_fkey;
ALTER TABLE public.expense_request_logs
  ADD CONSTRAINT expense_request_logs_expense_request_id_fkey
  FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_request_modifications
  DROP CONSTRAINT IF EXISTS expense_request_modifications_expense_request_id_fkey;
ALTER TABLE public.expense_request_modifications
  ADD CONSTRAINT expense_request_modifications_expense_request_id_fkey
  FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_request_executions
  DROP CONSTRAINT IF EXISTS expense_request_executions_expense_request_id_fkey;
ALTER TABLE public.expense_request_executions
  ADD CONSTRAINT expense_request_executions_expense_request_id_fkey
  FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_assignment_rules
  DROP CONSTRAINT IF EXISTS expense_assignment_rules_group_id;
ALTER TABLE public.expense_assignment_rules
  ADD CONSTRAINT expense_assignment_rules_group_id
  FOREIGN KEY (group_id) REFERENCES public.grupos(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_rendition_detail
  DROP CONSTRAINT IF EXISTS expense_rendition_detail_expense_rendition_id_fkey;
ALTER TABLE public.expense_rendition_detail
  ADD CONSTRAINT expense_rendition_detail_expense_rendition_id_fkey
  FOREIGN KEY (expense_rendition_id) REFERENCES public.expense_renditions(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_usuario_owner_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_usuario_owner_id_fkey
  FOREIGN KEY (usuario_owner_id) REFERENCES public.usuario(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_usuario_asignado_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_usuario_asignado_id_fkey
  FOREIGN KEY (usuario_asignado_id) REFERENCES public.usuario(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_requesting_client_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_requesting_client_id_fkey
  FOREIGN KEY (requesting_client_id) REFERENCES public.requesting_clients(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_request_type_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_request_type_id_fkey
  FOREIGN KEY (request_type_id) REFERENCES public.request_type(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_request_status_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_request_status_id_fkey
  FOREIGN KEY (request_status_id) REFERENCES public.estados_solicitudes(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_project_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_project_id_fkey
  FOREIGN KEY (project_id) REFERENCES public.projects(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_priority_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_priority_id_fkey
  FOREIGN KEY (priority_id) REFERENCES public.priority(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_practical_area_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_practical_area_id_fkey
  FOREIGN KEY (practical_area_id) REFERENCES public.practical_areas(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_payment_type_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_payment_type_id_fkey
  FOREIGN KEY (payment_type_id) REFERENCES public.payment_type(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_group_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_group_id_fkey
  FOREIGN KEY (group_id) REFERENCES public.grupos(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_employee_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_employee_id_fkey
  FOREIGN KEY (employee_id) REFERENCES public.employees(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_currency_type_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_currency_type_id_fkey
  FOREIGN KEY (currency_type_id) REFERENCES public.currency_type(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_client_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_client_id_fkey
  FOREIGN KEY (client_id) REFERENCES public.sap_customers(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_business_unit_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_business_unit_id_fkey
  FOREIGN KEY (business_unit_id) REFERENCES public.business_units(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_requests
  DROP CONSTRAINT IF EXISTS expense_requests_bank_account_id_fkey;
ALTER TABLE public.expense_requests
  ADD CONSTRAINT expense_requests_bank_account_id_fkey
  FOREIGN KEY (bank_account_id) REFERENCES public.business_units_bank_accounts(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.sap_customers
  DROP CONSTRAINT IF EXISTS sap_customers_business_unit_id_fkey;
ALTER TABLE public.sap_customers
  ADD CONSTRAINT sap_customers_business_unit_id_fkey
  FOREIGN KEY (business_unit_id) REFERENCES public.business_units(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_request_events
  DROP CONSTRAINT IF EXISTS expense_request_events_usuario_asignado_id_fkey;
ALTER TABLE public.expense_request_events
  ADD CONSTRAINT expense_request_events_usuario_asignado_id_fkey
  FOREIGN KEY (usuario_asignado_id) REFERENCES public.usuario(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.expense_request_events
  DROP CONSTRAINT IF EXISTS expense_request_events_group_id_fkey;
ALTER TABLE public.expense_request_events
  ADD CONSTRAINT expense_request_events_group_id_fkey
  FOREIGN KEY (group_id) REFERENCES public.grupos(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.suppliers
  DROP CONSTRAINT IF EXISTS suppliers_business_unit_id_fkey;
ALTER TABLE public.suppliers
  ADD CONSTRAINT suppliers_business_unit_id_fkey
  FOREIGN KEY (business_unit_id) REFERENCES public.business_units(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

ALTER TABLE public.employees
  DROP CONSTRAINT IF EXISTS employees_business_unit_id_fkey;
ALTER TABLE public.employees
  ADD CONSTRAINT employees_business_unit_id_fkey
  FOREIGN KEY (business_unit_id) REFERENCES public.business_units(id)
  ON UPDATE CASCADE ON DELETE CASCADE;

COMMIT;
-- +goose StatementEnd
