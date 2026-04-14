-- +goose Up
-- +goose StatementBegin
INSERT INTO expense_assignment_rules 
(task_name, group_id, user_assignments_table, keep_assignee, flow_state, deadline_days, status, user_created, date_created, user_updated, date_updated)
VALUES ('Solicitud cancelada',              2,NULL,  false, 'Cancelada', 2, 'A', 'system', '2025-08-20 06:05:36.888', NULL, '2025-08-20 06:07:17.837');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin


-- +goose StatementEnd
