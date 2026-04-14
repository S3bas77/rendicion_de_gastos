-- +goose Up
-- +goose StatementBegin

CREATE OR REPLACE FUNCTION fn_set_flow_state_from_rules()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    -- Si no hay task_name, no podemos buscar la regla
    IF NEW.task_name IS NULL THEN
        NEW.flow_state := NULL;
        RETURN NEW;
    END IF;

    -- Buscamos el flow_state en la tabla de reglas
    SELECT ear.flow_state
    INTO NEW.flow_state
    FROM expense_assignment_rules AS ear
    WHERE ear.task_name = NEW.task_name
    LIMIT 1;

    -- Si no encuentra coincidencia, NEW.flow_state quedará en NULL.
    -- Si prefieres que falle en ese caso, descomenta esto:
    /*
    IF NEW.flow_state IS NULL THEN
        RAISE EXCEPTION 'No se encontró flow_state en expense_assignment_rules para task_name=%', NEW.task_name;
    END IF;
    */

    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS trg_set_flow_state_on_expense_request ON expense_requests;

CREATE TRIGGER trg_set_flow_state_on_expense_request
BEFORE INSERT OR UPDATE OF task_name
ON expense_requests
FOR EACH ROW
EXECUTE FUNCTION fn_set_flow_state_from_rules();

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_set_flow_state_on_expense_request ON expense_requests;
DROP FUNCTION IF EXISTS fn_set_flow_state_from_rules();

-- +goose StatementEnd
