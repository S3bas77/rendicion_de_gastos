-- +goose Up
-- +goose StatementBegin

-- Table to manage subflow states
CREATE TABLE public.subflow_states (
                                       id SERIAL PRIMARY KEY,  -- ID único de cada estado
                                       name TEXT NOT NULL,  -- Nombre del estado
                                       description TEXT,  -- Descripción del estado
                                       previous_state INT,  -- Referencia al estado anterior (id de la misma tabla)
                                       next_state INT,  -- Referencia al siguiente estado (id de la misma tabla)
                                       subflow TEXT,  -- Define el tipo de flujo (Desembolso, Aprobación, etc.)
                                       status CHAR(1) DEFAULT 'A' NOT NULL,  -- Estado del subflujo (A = Activo, I = Inactivo)
                                       user_created VARCHAR(50),  -- Usuario que creó el registro
                                       date_created TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,  -- Fecha de creación
                                       user_updated VARCHAR(50),  -- Usuario que actualizó el registro
                                       date_updated TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,  -- Fecha de actualización
                                       next_transition_type VARCHAR(100) DEFAULT 'directo',  -- Tipo de transición al siguiente estado
                                       previous_transition_type VARCHAR(100) DEFAULT 'directo',  -- Tipo de transición al estado anterior

    -- Referencias de claves foráneas (sin usar CONSTRAINT explícitos)
                                       FOREIGN KEY (next_state) REFERENCES public.subflow_states(id) ON UPDATE CASCADE,  -- Referencia al estado siguiente
                                       FOREIGN KEY (previous_state) REFERENCES public.subflow_states(id) ON UPDATE CASCADE  -- Referencia al estado anterior
);

-- Disbursements table
-- Creación de la tabla `disbursements`
CREATE TABLE public.disbursements (
                                      id SERIAL PRIMARY KEY,  -- ID único para cada desembolso
                                      expense_request_id INT,  -- Referencia a la solicitud de gasto
                                      expense_type VARCHAR(20) NOT NULL,  -- Tipo de gasto (reembolsable, no reembolsable, etc.)
                                      subflow_state_id INT,  -- Relación con el estado del subflujo
                                      payment_doc_number TEXT,  -- Número de documento de pago
                                      accounting_entry_number TEXT,  -- Número de asiento contable
                                      sap_disbursements_date TIMESTAMPTZ,  -- Fecha de pago (puede ser NULL si no se pagó)
                                      bank_payment BOOLEAN DEFAULT FALSE NOT NULL,  -- Indica si fue pagado por banco
                                      bank_payment_date TIMESTAMPTZ,  -- Fecha de pago (puede ser NULL si no se pagó)
                                      canceled BOOLEAN DEFAULT FALSE,  -- Indica si el desembolso fue cancelado
                                      cancellation_reason TEXT,  -- Razón de la cancelación si fue cancelado
                                      usuario_asignado_id INT,  -- Referencia al usuario asignado para el desembolso (relación con la tabla `usuario`)
                                      card_code VARCHAR(50),
                                      doc_currency VARCHAR(50),
                                      control_account VARCHAR(50),
                                      payment_means VARCHAR(50),
                                    bank_name VARCHAR(100) NULL,
                                    amount numeric(15, 2) NULL,
                                    account_number VARCHAR(50) NULL,
                                    serie_sap VARCHAR(50) NULL,
                                    associated_account_code VARCHAR(50) null,
                                      status CHAR(1) DEFAULT 'A' NOT NULL,  -- Estado del desembolso (A = Activo, I = Inactivo)
                                      user_created VARCHAR(50),  -- Usuario que creó el registro
                                      date_created TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,  -- Fecha de creación
                                      user_updated VARCHAR(50),  -- Usuario que actualizó el registro
                                      date_updated TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,  -- Fecha de actualización

    -- Referencias de claves foráneas sin CONSTRAINT explícito
                                      FOREIGN KEY (expense_request_id) REFERENCES public.expense_requests(id) ON DELETE CASCADE,  -- Relación con la tabla `expense_requests`
                                      FOREIGN KEY (subflow_state_id) REFERENCES public.subflow_states(id),  -- Relación con la tabla `subflow_states`
                                      FOREIGN KEY (usuario_asignado_id) REFERENCES public.usuario(id) ON UPDATE CASCADE  -- Relación con la tabla `usuario` (usuario asignado)
);

-- Crear índices para mejorar el rendimiento de las consultas
CREATE INDEX idx_expense_request_id ON public.disbursements USING btree (expense_request_id);
CREATE INDEX idx_subflow_state_id ON public.disbursements USING btree (subflow_state_id);



-- Insertar los estados sin referencias
-- Insertamos los registros sin preocuparse de las relaciones entre ellos.
INSERT INTO public.subflow_states
(id, "name", description, previous_state, next_state, subflow, status, user_created, date_created, user_updated, date_updated, next_transition_type, previous_transition_type)
VALUES
    (3, 'Pago Sap', 'Pago Sap', NULL, NULL, 'Desembolso', 'I', 'system', '2025-09-11 05:49:29.458', NULL, '2025-09-11 05:49:29.458', '', ''),
    (2, 'Pago en Banco Procesado', 'Pago en Banco Procesado', NULL, NULL, 'Desembolso', 'A', 'system', '2025-09-11 05:47:44.594', NULL, '2025-09-11 05:47:44.594', 'desembolso_sap', 'update_false'),
    (1, 'Preparar Pago en Banco', 'Pago en Banco', NULL, NULL, 'Desembolso', 'A', 'system', '2025-09-11 05:46:11.074', NULL, '2025-09-11 05:46:11.074', 'update_true', '');


-- Actualizar los estados con las relaciones
-- Actualizamos las relaciones entre los estados después de la inserción
--UPDATE public.subflow_states
--SET previous_state = NULL, next_state = 2
--WHERE id = 3;  -- "Pago Sap"

UPDATE public.subflow_states
SET previous_state = 1, next_state = 3
WHERE id = 2;  -- "Pago en Banco Procesado"

UPDATE public.subflow_states
SET next_state = 2
WHERE id = 1;  -- "Preparar Pago en Banco"




-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Drop the tables if necessary
DROP TABLE IF EXISTS public.disbursements;
DROP TABLE IF EXISTS public.subflow_states

-- Eliminar el trigger si existe

-- Eliminar la función si existe

-- +goose StatementEnd
