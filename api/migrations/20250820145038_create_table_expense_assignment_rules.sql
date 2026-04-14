-- +goose Up
-- +goose StatementBegin
-- SQL in section 'Up' is executed when this migration is applied.
CREATE TABLE expense_assignment_rules (
    id SERIAL NOT NULL,                          -- Uso de SERIAL para autoincremento
    task_name VARCHAR(255) NOT NULL,              -- Nombre de la tarea
    group_id INT NOT NULL,                       -- ID del grupo asociado
    user_assignments_table VARCHAR(255),          -- Tabla de asignación de usuarios (opcional)
    keep_assignee bool DEFAULT false NOT NULL,
    flow_state varchar(150) NOT NULL,
    deadline_days int DEFAULT 5 NOT NULL,
    status CHAR(1) DEFAULT 'A' NOT NULL,          -- Estado de la regla (A para activo, etc.)
    user_created VARCHAR(50),                     -- Usuario que creó el registro
    date_created TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,  -- Fecha de creación con zona horaria
    user_updated VARCHAR(50),                     -- Usuario que actualizó el registro
    date_updated TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,  -- Fecha de actualización con zona horaria
    CONSTRAINT expense_assignment_rules_group_id FOREIGN KEY (group_id) 
        REFERENCES public.grupos(id) ON DELETE CASCADE,  -- Relación con la tabla grupos
    CONSTRAINT expense_assignment_rules_pkey PRIMARY KEY (id)  -- Clave primaria
);


INSERT INTO expense_assignment_rules
(task_name, group_id, user_assignments_table, keep_assignee, flow_state, deadline_days, status, user_created, date_created, user_updated, date_updated)
VALUES('Registro de solicitud de anticipo', 2, NULL, false, 'Cancelado', 5, 'A', 'system', '2025-08-20 06:05:36.888', NULL, '2025-08-20 06:07:17.837'),
('Revision y Aprobacion - Ant Reem', 4, NULL, false, 'Pendiente aprobación - RP', 5, 'A', NULL, '2025-08-20 06:08:24.639', NULL, '2025-08-20 06:08:24.639'),
('Revision y Aprobacion - Ant Corp', 3, NULL, false, 'Pendiente aprobación - RA', 5, 'A', NULL, '2025-08-20 06:11:21.856', NULL, '2025-08-20 06:11:21.856'),
('Revision y aprobacion Direccion', 5, NULL, false, 'Pendiente aprobación - RD', 5, 'A', NULL, '2025-08-20 06:11:21.869', NULL, '2025-08-20 06:11:21.869'),
('Revision de la Solicitud de Anticipo', 6, NULL, false, 'En proceso de pago', 5, 'A', NULL, '2025-08-20 06:12:07.420', NULL, '2025-08-20 06:12:07.420'),
('Registro de Anticipo y Desembolso SAP', 6, NULL, true, 'En proceso de pago', 5, 'A', NULL, '2025-08-20 06:13:14.257', NULL, '2025-08-20 06:13:14.257'),
('Desembolsar Anticipo', 6, NULL, true, 'En proceso de pago', 5, 'A', NULL, '2025-08-20 06:14:09.365', NULL, '2025-08-20 06:14:09.365'),
('Registro de Gastos', 2, NULL, false, 'Pendiente de rendir', 5, 'A', NULL, '2025-08-20 06:14:09.380', NULL, '2025-08-20 06:14:09.380'),
('Rendicion de Gastos', 2, NULL, true, 'Pendiente de rendir', 5, 'A', NULL, '2025-08-20 06:16:52.678', NULL, '2025-08-20 06:16:52.678'),
('Solicita Excepcion fecha tope presentacion RG al Cliente', 2, NULL, false, 'Solicita Excepcion fecha tope presentacion RG al Cliente', 5, 'A', NULL, '2025-08-20 06:16:52.699', NULL, '2025-08-20 06:16:52.699'),
('Revisa Solicitud de Excepcion de Fecha tope de presentacion RG', 8, NULL, false, 'Revisa Solicitud de Excepcion de Fecha tope de presentacion RG', 5, 'I', NULL, '2025-08-20 06:19:55.017', NULL, '2025-08-20 06:19:55.017'),
('Validar Rendicion de Gastos y Documentos', 7, NULL, false, 'Rendición en revisión', 5, 'A', NULL, '2025-08-20 06:19:55.037', NULL, '2025-08-20 06:19:55.037'),
('Registro RG en Sistema contable SAP', 7, NULL, false, 'Completado', 5, 'A', NULL, '2025-08-20 06:19:55.049', NULL, '2025-08-20 06:19:55.049'),
('Reembolso', 7, NULL, false, 'Pendiente reembolso', 5, 'A', NULL, '2025-11-14 18:48:18.946', NULL, '2025-11-14 18:48:18.946');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- SQL in section 'Down' is executed when this migration is rolled back.
DROP TABLE IF EXISTS expense_assignment_rules;

-- +goose StatementEnd

-- Inserciones en la tabla expense_assignment_rules

