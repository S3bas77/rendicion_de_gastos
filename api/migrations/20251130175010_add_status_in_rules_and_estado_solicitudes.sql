-- +goose Up
-- +goose StatementBegin
INSERT INTO expense_assignment_rules (task_name, group_id, user_assignments_table, keep_assignee, flow_state, deadline_days, status, user_created, date_created, user_updated, date_updated)
VALUES ('Solicitud rechazada',2,NULL,false,'Rechazada',2,'A','system','2025-08-20 06:05:36.888', NULL, '2025-08-20 06:07:17.837');

INSERT INTO expense_assignment_rules (task_name, group_id, user_assignments_table, keep_assignee, flow_state, deadline_days, status, user_created, date_created, user_updated, date_updated)
VALUES ('Solicitud observada',2,NULL,false,'Observada',2,'A','system','2025-08-20 06:05:36.888', NULL, '2025-08-20 06:07:17.837');
	
INSERT INTO estados_solicitudes (orden,descripcion,"next",status,user_created)
VALUES ('OBSERVED','Observada','OBSERVED','A','system');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
