-- +goose Up
-- SQL en 'Up' se ejecuta al aplicar la migración

-- +goose StatementBegin
-- Funcion que sincroniza cfg_dia_mes_rendicion en employees y sap_customers
CREATE OR REPLACE FUNCTION public.fn_parametros_sync_cfg_dia_mes_rendicion()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    v_dia int;
BEGIN
    -- Solo nos interesan estos 2 parámetros
    IF NEW.codigo NOT IN ('cfg_dia_mes_rendicion_empleado', 'cfg_dia_mes_rendicion_cliente') THEN
        RETURN NEW;
    END IF;

    -- Intentar parsear NEW.valor como entero
    BEGIN
        v_dia := NEW.valor::int;
    EXCEPTION WHEN others THEN
        v_dia := NULL;
    END;

    -- Validar rango 1..31
    IF v_dia IS NULL OR v_dia < 1 OR v_dia > 31 THEN
        RAISE EXCEPTION
            'Valor inválido para %: "%" (debe ser entero entre 1 y 31)',
            NEW.codigo, NEW.valor;
    END IF;

    -- Si es parámetro de empleados -> actualizar tabla employees
    IF NEW.codigo = 'cfg_dia_mes_rendicion_empleado' THEN
        UPDATE public.employees
           SET cfg_dia_mes_rendition = v_dia;
           -- Si quieres solo actualizar cuando sea distinto:
           -- SET cfg_dia_mes_rendicion = v_dia
           -- WHERE cfg_dia_mes_rendicion IS DISTINCT FROM v_dia;
    END IF;

    -- Si es parámetro de clientes -> actualizar tabla sap_customers
    IF NEW.codigo = 'cfg_dia_mes_rendicion_cliente' THEN
        UPDATE public.sap_customers
           SET cfg_dia_mes_rendition = v_dia;
           -- WHERE cfg_dia_mes_rendicion IS DISTINCT FROM v_dia;
    END IF;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- Trigger sobre la tabla parametros
DROP TRIGGER IF EXISTS trg_parametros_sync_cfg_dia_mes_rendicion ON public.parametros;

CREATE TRIGGER trg_parametros_sync_cfg_dia_mes_rendicion
AFTER INSERT OR UPDATE ON public.parametros
FOR EACH ROW
EXECUTE FUNCTION public.fn_parametros_sync_cfg_dia_mes_rendicion();


-- +goose Down
-- SQL en 'Down' se ejecuta al hacer rollback de la migración

-- Eliminar trigger y función
DROP TRIGGER IF EXISTS trg_parametros_sync_cfg_dia_mes_rendicion ON public.parametros;

DROP FUNCTION IF EXISTS public.fn_parametros_sync_cfg_dia_mes_rendicion();
