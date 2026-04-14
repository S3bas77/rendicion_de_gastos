-- +goose Up
-- +goose StatementBegin

-- =========================
-- PROCEDURE: actualizar eventos masivamente
-- =========================
CREATE OR REPLACE PROCEDURE update_event_statuses()
LANGUAGE plpgsql
AS
$$
DECLARE
v_event_id INT;
    v_task_name VARCHAR(255);
    v_created_date timestamptz;
    v_flow_state VARCHAR(150);
    v_deadline_days INT;
    v_deadline_calculated timestamptz;
    v_compliance_status VARCHAR(150);
BEGIN
FOR v_event_id, v_task_name, v_created_date IN
SELECT er.id, er.task_name, er.created_date
FROM public.expense_request_events er
WHERE er.task_id != 0 AND er.end_date IS NULL
    LOOP
-- Obtener reglas
SELECT r.flow_state, r.deadline_days
INTO v_flow_state, v_deadline_days
FROM public.expense_assignment_rules r
WHERE r.task_name = v_task_name
    LIMIT 1;

-- Calcular deadline
v_deadline_calculated := v_created_date + (v_deadline_days || ' days')::interval;

        -- Verificar si la fecha calculada cae en un fin de semana (sábado o domingo)
        IF EXTRACT(DOW FROM v_deadline_calculated) = 6 THEN
            -- Si es sábado, añadir 2 días (lunes)
            v_deadline_calculated := v_deadline_calculated + INTERVAL '2 days';
        ELSIF EXTRACT(DOW FROM v_deadline_calculated) = 0 THEN
            -- Si es domingo, añadir 1 día (lunes)
            v_deadline_calculated := v_deadline_calculated + INTERVAL '1 day';
END IF;

        -- Calcular compliance
        IF v_deadline_calculated > NOW() THEN
            v_compliance_status := 'Plazo en tiempo';
ELSE
            v_compliance_status := 'Plazo vencido';
END IF;

        -- Actualizar registro
UPDATE public.expense_request_events
SET flow_state = v_flow_state,
    deadline_status = v_deadline_calculated,
    compliance_status = v_compliance_status
WHERE id = v_event_id;
END LOOP;
END;
$$;

-- =========================
-- FUNCTION: trigger para cada fila
-- =========================
CREATE OR REPLACE FUNCTION public.update_event_for_single_row()
RETURNS trigger
LANGUAGE plpgsql
AS $function$
DECLARE
    v_flow_state         varchar(150);
    v_deadline_days      int;
    v_deadline_date      date;        -- fecha límite en días hábiles
    v_deadline_ts        timestamptz; -- fecha/hora final (preserva hora de creación)
    v_timepart           interval;    -- parte horaria de created_date
    v_compliance_status  varchar(150);
    v_added              int := 0;
BEGIN
    IF NEW.task_id IS NOT NULL THEN
        -- 1) Regla: obtener flow_state y días de plazo
        SELECT r.flow_state, r.deadline_days
        INTO   v_flow_state, v_deadline_days
        FROM public.expense_assignment_rules r
        WHERE r.task_name = NEW.task_name
        LIMIT 1;

        -- Si no hay regla, considera 0 días (deadline = mismo día hábil)
        v_deadline_days := COALESCE(v_deadline_days, 0);

        -- 2) Construir deadline en días hábiles, excluyendo sábados(6) y domingos(0)
        v_deadline_date := NEW.created_date::date;
        v_timepart := (NEW.created_date - date_trunc('day', NEW.created_date)); -- preserva la hora

        -- Contar N días hábiles a partir del día siguiente a created_date
        WHILE v_added < v_deadline_days LOOP
            v_deadline_date := v_deadline_date + 1;
            IF EXTRACT(DOW FROM v_deadline_date) NOT IN (0, 6) THEN
                v_added := v_added + 1;
            END IF;
        END LOOP;

        -- 3) Armar timestamptz final conservando la hora original
        v_deadline_ts := (v_deadline_date::timestamp + v_timepart)::timestamptz;

        -- 4) Calcular compliance en función del deadline hábil
        IF v_deadline_ts > now() THEN
            v_compliance_status := 'Plazo en tiempo';
        ELSE
            v_compliance_status := 'Plazo vencido';
        END IF;

        -- 5) Actualizar la fila NEW
        NEW.flow_state        := v_flow_state;
        NEW.deadline_status   := v_deadline_ts;
        NEW.compliance_status := v_compliance_status;
    END IF;

    RETURN NEW;
END;
$function$;

-- Asegurar trigger actualizado


CREATE TRIGGER trg_expense_request_events_biud
BEFORE INSERT OR UPDATE
ON public.expense_request_events
FOR EACH ROW
EXECUTE FUNCTION public.update_event_for_single_row();
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_expense_request_events_biud ON public.expense_request_events;
DROP PROCEDURE IF EXISTS update_event_statuses();
DROP FUNCTION IF EXISTS update_event_for_single_row();

-- +goose StatementEnd
