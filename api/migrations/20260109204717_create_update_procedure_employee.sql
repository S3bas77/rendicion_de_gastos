-- +goose Up
-- +goose StatementBegin
-- DROP PROCEDURE public.sp_sync_bp_employees_full();

DROP PROCEDURE IF EXISTS public.sp_sync_bp_employees_full();

CREATE OR REPLACE PROCEDURE public.sp_sync_bp_employees_full()
LANGUAGE plpgsql
AS $procedure$
DECLARE
  -- Parámetros
  v_log_enabled    boolean := false;
  v_tm_bu          int := 0;         -- BU TM (excluido de SAP)
  v_sap_bu_min     int := 1;         -- BU mínimo SAP considerado
  v_sap_target_bu  int := 1;         -- BU SAP preferido / unidad por defecto
  v_sync_user      text := 'sync_proc';

  -- Loop por usuario normalizado (parte izquierda del email)
  r_user   record;
  src_ge1  record;   -- SAP
  src_0    record;   -- TM
  new_emp_id bigint;
  v_status   varchar(1);
  v_now      timestamp := now();
BEGIN
  -- === Leer parámetros ===
  BEGIN
    SELECT CASE WHEN valor ILIKE 'true' OR valor='1' THEN true ELSE false END
      INTO v_log_enabled
    FROM public.parametros
    WHERE grupo='SYNC' AND codigo='employees_logs_enabled_triggers' AND estado='A'
    ORDER BY id DESC LIMIT 1;
  EXCEPTION WHEN OTHERS THEN
    v_log_enabled := false;
  END;

  BEGIN
    SELECT valor::int INTO v_tm_bu
    FROM public.parametros
    WHERE grupo='SYNC' AND codigo='employees_tm_bu_value' AND estado='A'
    ORDER BY id DESC LIMIT 1;
  EXCEPTION WHEN OTHERS THEN
    v_tm_bu := 0;
  END;

  BEGIN
    SELECT valor::int INTO v_sap_bu_min
    FROM public.parametros
    WHERE grupo='SYNC' AND codigo='employees_sap_bu_min' AND estado='A'
    ORDER BY id DESC LIMIT 1;
  EXCEPTION WHEN OTHERS THEN
    v_sap_bu_min := 1;
  END;

  BEGIN
    SELECT valor::int INTO v_sap_target_bu
    FROM public.parametros
    WHERE grupo='SYNC' AND codigo='employees_sap_target_bu' AND estado='A'
    ORDER BY id DESC LIMIT 1;
  EXCEPTION WHEN OTHERS THEN
    v_sap_target_bu := 1;
  END;

  BEGIN
    SELECT NULLIF(valor,'') INTO v_sync_user
    FROM public.parametros
    WHERE grupo='SYNC' AND codigo='employees_sync_user' AND estado='A'
    ORDER BY id DESC LIMIT 1;

    IF v_sync_user IS NULL THEN
      v_sync_user := 'sync_proc';
    END IF;
  EXCEPTION WHEN OTHERS THEN
    v_sync_user := 'sync_proc';
  END;

  --------------------------------------------------------------------
  -- 1) Usuarios con presencia en TM y SAP (COINCIDENCIAS POR CORREO)
  --    Coincidencia por parte izquierda del correo (norm_user)
  --------------------------------------------------------------------
  FOR r_user IN
    WITH base AS (
      SELECT s.*,
             split_part(lower(btrim(s.email_address)), '@', 1) AS norm_user
      FROM public.sync_bp_employee s
      WHERE s.email_address IS NOT NULL
        AND btrim(s.email_address) <> ''
    )
    SELECT norm_user
    FROM base
    GROUP BY norm_user
    HAVING
      SUM(CASE WHEN id_business_units = v_tm_bu THEN 1 ELSE 0 END) >= 1
      AND
      SUM(CASE WHEN id_business_units >= v_sap_bu_min
                 AND id_business_units <> v_tm_bu THEN 1 ELSE 0 END) >= 1
  LOOP
    src_ge1 := NULL;
    src_0   := NULL;

    -- SAP: prioriza unidad por defecto
    SELECT *
      INTO src_ge1
    FROM public.sync_bp_employee
    WHERE split_part(lower(btrim(email_address)),'@',1) = r_user.norm_user
      AND id_business_units >= v_sap_bu_min
      AND id_business_units <> v_tm_bu
    ORDER BY
      CASE WHEN id_business_units = v_sap_target_bu THEN 0 ELSE 1 END,
      sync_updated_at DESC,
      id_business_units ASC
    LIMIT 1;

    -- TM
    SELECT *
      INTO src_0
    FROM public.sync_bp_employee
    WHERE split_part(lower(btrim(email_address)),'@',1) = r_user.norm_user
      AND id_business_units = v_tm_bu
    ORDER BY sync_updated_at DESC
    LIMIT 1;

    IF src_ge1 IS NULL OR src_0 IS NULL THEN
      IF v_log_enabled THEN
        BEGIN
          INSERT INTO public.sync_bp_employee_trg_log(action, email_norm, note)
          VALUES ('SKIP', r_user.norm_user, 'Falta fuente SAP o TM');
        EXCEPTION WHEN OTHERS THEN
          NULL;
        END;
      END IF;
      CONTINUE;
    END IF;

    -- Status desde 'valid' (TYES=>A, TNO=>I, fallback I)
    v_status := CASE
                  WHEN UPPER(BTRIM(COALESCE(src_ge1.valid, src_0.valid))) = 'TYES' THEN 'A'
                  WHEN UPPER(BTRIM(COALESCE(src_ge1.valid, src_0.valid))) = 'TNO'  THEN 'I'
                  ELSE 'I'
                END;

    BEGIN
      new_emp_id := NULL;

      INSERT INTO public.employees AS e (
        business_unit_id, employee_sap_code, employee_tm_code,
        first_name, last_name, full_name, regional_id, business_type, business_parterns_type,
        identification_number, mail, phone_number, cellular, bank_account, associated_account,
        cfg_expense_limit, cfg_limit_date_report, sla, currency, depto_id, position_id,
        status, user_created, date_created
      )
      VALUES (
        src_ge1.id_business_units, src_ge1.card_code, src_0.card_code,
        NULL, NULL, src_ge1.card_name, NULL, NULL, src_ge1.card_type,
        src_ge1.federal_tax_id, src_ge1.email_address, src_ge1.phone1, src_ge1.cellular,
        NULL, COALESCE(src_ge1.debitor_account, src_ge1.card_code),
        0, NULL, 0, src_ge1.currency, NULL, NULL,
        v_status, v_sync_user, v_now
      )
      ON CONFLICT (employee_sap_code) DO UPDATE SET
        employee_tm_code        = EXCLUDED.employee_tm_code,
        full_name               = EXCLUDED.full_name,
        business_parterns_type  = EXCLUDED.business_parterns_type,
        identification_number   = EXCLUDED.identification_number,
        mail                    = EXCLUDED.mail,
        phone_number            = EXCLUDED.phone_number,
        cellular                = EXCLUDED.cellular,
        associated_account      = EXCLUDED.associated_account,
        currency                = EXCLUDED.currency,
        business_unit_id        = EXCLUDED.business_unit_id,
        status                  = EXCLUDED.status,
        user_updated            = v_sync_user,
        date_updated            = v_now
      WHERE (e.business_unit_id <> v_sap_target_bu)
         OR (EXCLUDED.business_unit_id = v_sap_target_bu)
      RETURNING e.id INTO new_emp_id;

      -- Si el UPDATE quedó bloqueado por el WHERE, no hay RETURNING: recuperar el id existente
      IF new_emp_id IS NULL THEN
        SELECT id
          INTO new_emp_id
        FROM public.employees
        WHERE employee_sap_code = src_ge1.card_code
        ORDER BY id DESC
        LIMIT 1;
      END IF;

      -- Propagar employees.id a staging (todas las filas de ese norm_user)
      UPDATE public.sync_bp_employee
         SET id = new_emp_id
       WHERE split_part(lower(btrim(email_address)),'@',1) = r_user.norm_user
         AND id IS DISTINCT FROM new_emp_id;

      IF v_log_enabled THEN
        BEGIN
          INSERT INTO public.sync_bp_employee_trg_log(
            action, email_norm, employees_id, src_ge1_code, src_0_code, note
          ) VALUES (
            'UPSERT',
            r_user.norm_user,
            new_emp_id,
            src_ge1.card_code,
            src_0.card_code,
            format('status=%s bu=%s target_bu=%s', v_status, src_ge1.id_business_units, v_sap_target_bu)
          );
        EXCEPTION WHEN OTHERS THEN
          NULL;
        END;
      END IF;

    EXCEPTION WHEN OTHERS THEN
      IF v_log_enabled THEN
        BEGIN
          INSERT INTO public.sync_bp_employee_trg_log(
            action, email_norm, src_ge1_code, src_0_code, error_text, note
          ) VALUES (
            'ERR',
            r_user.norm_user,
            src_ge1.card_code,
            src_0.card_code,
            SQLERRM,
            'upsert employees (TM+SAP)'
          );
        EXCEPTION WHEN OTHERS THEN
          NULL;
        END;
      END IF;
      CONTINUE;
    END;
  END LOOP;

  --------------------------------------------------------------------
  -- 2) Usuarios que SOLO están en SAP (NO tienen TM)
  --    Se toman desde la unidad por defecto v_sap_target_bu
  --------------------------------------------------------------------
  FOR r_user IN
    WITH base AS (
      SELECT s.*,
             split_part(lower(btrim(s.email_address)), '@', 1) AS norm_user
      FROM public.sync_bp_employee s
      WHERE s.email_address IS NOT NULL
        AND btrim(s.email_address) <> ''
    )
    SELECT norm_user
    FROM base
    GROUP BY norm_user
    HAVING
      SUM(CASE WHEN id_business_units >= v_sap_bu_min
                 AND id_business_units <> v_tm_bu THEN 1 ELSE 0 END) >= 1
      AND
      SUM(CASE WHEN id_business_units = v_tm_bu THEN 1 ELSE 0 END) = 0
  LOOP
    src_ge1 := NULL;

    -- Intentar primero en la BU por defecto
    SELECT *
      INTO src_ge1
    FROM public.sync_bp_employee
    WHERE split_part(lower(btrim(email_address)),'@',1) = r_user.norm_user
      AND id_business_units = v_sap_target_bu
    ORDER BY sync_updated_at DESC
    LIMIT 1;

    -- Si no hay en la BU por defecto, usar prioridad general
    IF src_ge1 IS NULL THEN
      SELECT *
        INTO src_ge1
      FROM public.sync_bp_employee
      WHERE split_part(lower(btrim(email_address)),'@',1) = r_user.norm_user
        AND id_business_units >= v_sap_bu_min
        AND id_business_units <> v_tm_bu
      ORDER BY
        CASE WHEN id_business_units = v_sap_target_bu THEN 0 ELSE 1 END,
        sync_updated_at DESC,
        id_business_units ASC
      LIMIT 1;
    END IF;

    IF src_ge1 IS NULL THEN
      IF v_log_enabled THEN
        BEGIN
          INSERT INTO public.sync_bp_employee_trg_log(action, email_norm, note)
          VALUES ('SKIP_NO_TM', r_user.norm_user, 'Sin fuente SAP');
        EXCEPTION WHEN OTHERS THEN
          NULL;
        END;
      END IF;
      CONTINUE;
    END IF;

    -- Status solo desde SAP.valid
    v_status := CASE
                  WHEN UPPER(BTRIM(COALESCE(src_ge1.valid, 'TNO'))) = 'TYES' THEN 'A'
                  WHEN UPPER(BTRIM(COALESCE(src_ge1.valid, 'TNO'))) = 'TNO'  THEN 'I'
                  ELSE 'I'
                END;

    BEGIN
      new_emp_id := NULL;

      INSERT INTO public.employees AS e (
        business_unit_id, employee_sap_code, employee_tm_code,
        first_name, last_name, full_name, regional_id, business_type, business_parterns_type,
        identification_number, mail, phone_number, cellular, bank_account, associated_account,
        cfg_expense_limit, cfg_limit_date_report, sla, currency, depto_id, position_id,
        status, user_created, date_created
      )
      VALUES (
        src_ge1.id_business_units, src_ge1.card_code, NULL,
        NULL, NULL, src_ge1.card_name, NULL, NULL, src_ge1.card_type,
        src_ge1.federal_tax_id, src_ge1.email_address, src_ge1.phone1, src_ge1.cellular,
        NULL, COALESCE(src_ge1.debitor_account, src_ge1.card_code),
        0, NULL, 0, src_ge1.currency, NULL, NULL,
        v_status, v_sync_user, v_now
      )
      ON CONFLICT (employee_sap_code) DO UPDATE SET
        full_name               = EXCLUDED.full_name,
        business_parterns_type  = EXCLUDED.business_parterns_type,
        identification_number   = EXCLUDED.identification_number,
        mail                    = EXCLUDED.mail,
        phone_number            = EXCLUDED.phone_number,
        cellular                = EXCLUDED.cellular,
        associated_account      = EXCLUDED.associated_account,
        currency                = EXCLUDED.currency,
        business_unit_id        = EXCLUDED.business_unit_id,
        status                  = EXCLUDED.status,
        user_updated            = v_sync_user,
        date_updated            = v_now
      WHERE (e.business_unit_id <> v_sap_target_bu)
         OR (EXCLUDED.business_unit_id = v_sap_target_bu)
      RETURNING e.id INTO new_emp_id;

      IF new_emp_id IS NULL THEN
        SELECT id
          INTO new_emp_id
        FROM public.employees
        WHERE employee_sap_code = src_ge1.card_code
        ORDER BY id DESC
        LIMIT 1;
      END IF;

      -- Propagar employees.id a staging (todas las filas de ese norm_user)
      UPDATE public.sync_bp_employee
         SET id = new_emp_id
       WHERE split_part(lower(btrim(email_address)),'@',1) = r_user.norm_user
         AND id IS DISTINCT FROM new_emp_id;

      IF v_log_enabled THEN
        BEGIN
          INSERT INTO public.sync_bp_employee_trg_log(
            action, email_norm, employees_id, src_ge1_code, note
          ) VALUES (
            'UPSERT_NO_TM',
            r_user.norm_user,
            new_emp_id,
            src_ge1.card_code,
            format('status=%s bu=%s target_bu=%s', v_status, src_ge1.id_business_units, v_sap_target_bu)
          );
        EXCEPTION WHEN OTHERS THEN
          NULL;
        END;
      END IF;

    EXCEPTION WHEN OTHERS THEN
      IF v_log_enabled THEN
        BEGIN
          INSERT INTO public.sync_bp_employee_trg_log(
            action, email_norm, src_ge1_code, error_text, note
          ) VALUES (
            'ERR_NO_TM',
            r_user.norm_user,
            src_ge1.card_code,
            SQLERRM,
            'upsert employees (solo SAP)'
          );
        EXCEPTION WHEN OTHERS THEN
          NULL;
        END;
      END IF;
      CONTINUE;
    END;
  END LOOP;

END;
$procedure$
;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP PROCEDURE IF EXISTS public.sp_sync_bp_employees_full();
-- +goose StatementEnd
