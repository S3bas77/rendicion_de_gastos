-- +goose Up
-- SQL en 'Up' se ejecuta al aplicar la migración

-- +goose StatementBegin
-- Función que actualiza el parámetro 'deadline_days' en expense_assignment_rules basado en el parámetro actualizado en parametros
CREATE OR REPLACE FUNCTION public.actualizar_deadline_expense_assignment_rules()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    -- Verificar si el parámetro modificado es 'Plazo' y si el código coincide
    IF NEW.grupo = 'Plazo' THEN
        -- Actualizar el campo 'deadline_days' en 'expense_assignment_rules' basado en el 'codigo' de 'parametros'
        UPDATE public.expense_assignment_rules
        SET deadline_days = NEW.valor::int
        WHERE task_name = NEW.codigo;
    END IF;

    -- Retornar la fila nueva
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- Trigger sobre la tabla parametros
DROP TRIGGER IF EXISTS actualizar_deadline_after_parametros_update ON public.parametros;

CREATE TRIGGER actualizar_deadline_after_parametros_update
AFTER UPDATE ON public.parametros
FOR EACH ROW
EXECUTE FUNCTION public.actualizar_deadline_expense_assignment_rules();

-- +goose Down
-- SQL en 'Down' se ejecuta al hacer rollback de la migración

-- Eliminar trigger y función
DROP TRIGGER IF EXISTS actualizar_deadline_after_parametros_update ON public.parametros;

DROP FUNCTION IF EXISTS public.actualizar_deadline_expense_assignment_rules;
