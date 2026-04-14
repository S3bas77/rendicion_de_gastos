-- +goose Up
-- +goose StatementBegin

-- Crear tabla code_form
CREATE TABLE IF NOT EXISTS code_form (
	form_type TEXT NOT NULL,
	anio INT NOT NULL,
	sequence_form INT NOT NULL DEFAULT 1000000,
	CONSTRAINT code_form_pkey PRIMARY KEY (form_type, anio)
);

-- Crear función get_code_form_seq
CREATE OR REPLACE FUNCTION public.get_code_form_seq(tipoin text, anioin integer)
RETURNS integer
LANGUAGE plpgsql
AS $function$
DECLARE
    current_sequence INTEGER;
BEGIN
    -- Intentar actualizar la secuencia
    UPDATE code_form
    SET sequence_form = sequence_form + 1
    WHERE form_type = tipoin AND anio = anioin
    RETURNING sequence_form INTO current_sequence;

    -- Si no existía, insertar y devolver 1000000
    IF NOT FOUND THEN
        INSERT INTO code_form (form_type, anio, sequence_form)
        VALUES (tipoin, anioin, 1000000);
        current_sequence := 1000000;
    END IF;

    RETURN current_sequence;
END;
$function$;

-- Crear tabla solicitudes
-- Creación de la tabla `expense_requests`
CREATE TABLE public.expense_requests (
    id SERIAL PRIMARY KEY,  -- ID único para cada solicitud
    business_unit_id INT NOT NULL,  -- Relación con la tabla `business_units`
    bank_account_id INT NOT NULL,  -- Relación con la tabla `business_units_bank_accounts`
    register_date TIMESTAMPTZ,  -- Fecha de registro
    request_number VARCHAR(50) NOT NULL UNIQUE,  -- Número único de solicitud
    group_id INT NOT NULL,  -- Relación con la tabla `grupos`
    request_status_id INT,  -- Relación con la tabla `estados_solicitudes`
    employee_id INT NOT NULL,  -- Relación con la tabla `employees`
    business_partners_id VARCHAR(50) NOT NULL,  -- ID del socio de negocio
    business_partners_account VARCHAR(50) NOT NULL,  -- Cuenta del socio de negocio
    amount DECIMAL(15, 2) NOT NULL,  -- Monto de la solicitud
    currency_type_id INT NOT NULL,  -- Relación con la tabla `currency_type`
    payment_type_id INT NOT NULL,  -- Relación con la tabla `payment_type`
    request_type_id INT NOT NULL,  -- Relación con la tabla `request_type`
    expense_type VARCHAR(20) NOT NULL,  -- Tipo de gasto (interno, externo)
    rendition_date TIMESTAMPTZ,  -- Fecha de rendición
    due_date TIMESTAMPTZ,  -- Fecha de anticipo requerido
    priority_id INT NOT NULL,  -- Relación con la tabla `priority`
    title TEXT,  -- Título de la solicitud
    description TEXT,  -- Descripción de la solicitud
    client_id INT,  -- Relación con la tabla `sap_customers`
    requesting_client_id INT,  -- Relación con la tabla `requesting_clients`
    project_id INT,  -- Relación con la tabla `projects`
    practical_area_id INT,  -- Relación con la tabla `practical_areas`
    usuario_owner_id INT NOT NULL,  -- Relación con la tabla `usuario` (propietario)
    usuario_asignado_id INT NOT NULL,  -- Relación con la tabla `usuario` (asignado)
    jbpm_definition_id VARCHAR(255),  -- ID de la definición de proceso JBPM
    jbpm_container_id VARCHAR(255),  -- ID del contenedor JBPM
    jbpm_process_id INT DEFAULT 0,  -- ID del proceso JBPM
    jbpm_task_id INT DEFAULT 0,  -- ID de la tarea JBPM
    jbpm_instance_state VARCHAR(50) DEFAULT 'EDIT',  -- Estado de la instancia JBPM
    task_name TEXT,  -- Nombre de la tarea
    flow_state TEXT,
    is_exception BOOLEAN DEFAULT FALSE,
    status CHAR(1) DEFAULT 'A' NOT NULL,  -- Estado de la solicitud (A = Activa, I = Inactiva)
    user_created VARCHAR(50),  -- Usuario que creó la solicitud
    date_created TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,  -- Fecha de creación
    user_updated VARCHAR(50),  -- Usuario que actualizó la solicitud
    date_updated TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,  -- Fecha de actualización
    selected_account BOOLEAN DEFAULT FALSE NOT NULL,  -- Indica si la cuenta fue seleccionada
    is_reembolso BOOLEAN DEFAULT FALSE,
    nro_asiento_sap VARCHAR(255), 
    f_create_sap TIMESTAMPTZ,
    -- Relaciones con claves foráneas (sin usar CONSTRAINT)
    FOREIGN KEY (bank_account_id) REFERENCES public.business_units_bank_accounts(id) ON DELETE CASCADE,
    FOREIGN KEY (business_unit_id) REFERENCES public.business_units(id) ON DELETE CASCADE,
    FOREIGN KEY (client_id) REFERENCES public.sap_customers(id) ON DELETE CASCADE,
    FOREIGN KEY (currency_type_id) REFERENCES public.currency_type(id) ON DELETE CASCADE,
    FOREIGN KEY (employee_id) REFERENCES public.employees(id) ON DELETE CASCADE,
    FOREIGN KEY (group_id) REFERENCES public.grupos(id) ON DELETE CASCADE,
    FOREIGN KEY (payment_type_id) REFERENCES public.payment_type(id) ON DELETE CASCADE,
    FOREIGN KEY (practical_area_id) REFERENCES public.practical_areas(id) ON DELETE CASCADE,
    FOREIGN KEY (priority_id) REFERENCES public.priority(id) ON DELETE CASCADE,
    FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE,
    FOREIGN KEY (request_status_id) REFERENCES public.estados_solicitudes(id) ON DELETE CASCADE,
    FOREIGN KEY (request_type_id) REFERENCES public.request_type(id) ON DELETE CASCADE,
    FOREIGN KEY (requesting_client_id) REFERENCES public.requesting_clients(id) ON DELETE CASCADE,
    FOREIGN KEY (usuario_asignado_id) REFERENCES public.usuario(id) ON DELETE CASCADE,
    FOREIGN KEY (usuario_owner_id) REFERENCES public.usuario(id) ON DELETE CASCADE
);


-- Índice único ya implícito por PRIMARY KEY: id
-- Índice único ya implícito por UNIQUE: request_number

-- Consultas por empleado y estado de solicitud
CREATE INDEX idx_expense_requests_employee_status
    ON expense_requests(employee_id, request_status_id);

-- Consultas por fechas importantes
CREATE INDEX idx_expense_requests_due_date
    ON expense_requests(due_date);

CREATE INDEX idx_expense_requests_register_date
    ON expense_requests(register_date);

CREATE INDEX idx_expense_requests_rendition_date
    ON expense_requests(rendition_date);

-- Consultas por clientes
CREATE INDEX idx_expense_requests_client
    ON expense_requests(client_id);

CREATE INDEX idx_expense_requests_requesting_client
    ON expense_requests(requesting_client_id);

-- Consultas por usuario responsable o asignado
CREATE INDEX idx_expense_requests_owner_id
    ON expense_requests(usuario_owner_id);

CREATE INDEX idx_expense_requests_asigned_id
    ON expense_requests(usuario_asignado_id);

-- Consultas por prioridad y grupo
CREATE INDEX idx_expense_requests_priority
    ON expense_requests(priority_id);

CREATE INDEX idx_expense_requests_group
    ON expense_requests(group_id);

-- Consultas por tipo de gasto
CREATE INDEX idx_expense_requests_expense_type
    ON expense_requests(expense_type);

-- Consultas por proyecto
CREATE INDEX idx_expense_requests_project
    ON expense_requests(project_id);

-- Consultas combinadas (por ejemplo, reportes)
CREATE INDEX idx_expense_requests_status_employee_due
    ON expense_requests(request_status_id, employee_id, due_date);


-- Datos de prueba

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS public.get_code_form_seq(text, integer);
DROP TABLE IF EXISTS expense_requests;
DROP TABLE IF EXISTS code_form;
-- +goose StatementEnd
