-- +goose Up
-- Procedimiento para sincronizar proveedores desde staging según BU objetivo
-- +goose StatementBegin
CREATE OR REPLACE PROCEDURE public.sp_sync_bp_suppliers_full()
LANGUAGE plpgsql
AS $procedure$
DECLARE
  v_target_bu   int;
  v_log_enabled boolean := false;

  r_rec record;          -- fila ganadora por card_code
  v_existing_id int;
  v_owner_bu    int;
  v_status_code varchar(1);
  v_now timestamp := now();
BEGIN
  -- Parámetros operativos
  BEGIN
    SELECT valor::int INTO v_target_bu
    FROM public.parametros
    WHERE grupo='SYNC' AND codigo='suppliers_target_bu' AND estado='A'
    ORDER BY id DESC LIMIT 1;
  EXCEPTION WHEN OTHERS THEN v_target_bu := NULL;
  END;

  BEGIN
    SELECT CASE WHEN valor ILIKE 'true' OR valor='1' THEN true ELSE false END
      INTO v_log_enabled
    FROM public.parametros
    WHERE grupo='SYNC' AND codigo='suppliers_logs_enabled_triggers' AND estado='A'
    ORDER BY id DESC LIMIT 1;
  EXCEPTION WHEN OTHERS THEN v_log_enabled := false;
  END;

  -- Ganador por card_code (prioriza target; si no, BU mínimo; y luego el más reciente)
  FOR r_rec IN
    WITH stg AS (
      SELECT s.*,
             (CASE WHEN v_target_bu IS NOT NULL AND s.id_business_units = v_target_bu THEN 1 ELSE 0 END) AS is_target,
             MIN(s.id_business_units) OVER (PARTITION BY s.card_code) AS min_bu
      FROM public.sync_bp_suppliers s
      WHERE s.card_code IS NOT NULL AND BTRIM(s.card_code) <> ''
    ),
    ranked AS (
      SELECT *,
             ROW_NUMBER() OVER (
               PARTITION BY card_code
               ORDER BY
                 is_target DESC,
                 CASE WHEN is_target = 0 THEN min_bu END ASC,
                 sync_updated_at DESC
             ) AS rn
      FROM stg
    )
    SELECT * FROM ranked WHERE rn = 1
    ORDER BY card_code
  LOOP
    -- Master actual
    SELECT sp.id, sp.business_unit_id
      INTO v_existing_id, v_owner_bu
    FROM public.suppliers sp
    WHERE sp.supplier_sap_code = r_rec.card_code
    FOR UPDATE OF sp;

    -- Status desde frozen
    v_status_code := CASE
      WHEN COALESCE(UPPER(BTRIM(r_rec.valid)), '') IN ('Y','YES','TRUE','1','TYES') THEN 'A'
      ELSE 'I'
    END;

    IF v_existing_id IS NULL THEN
      -- INSERT determinista (ganador ya priorizado)
      INSERT INTO public.suppliers (
        business_unit_id, supplier_sap_code, supplier_name, supplier_trade_name,
        identification_number, email, phone_number, cellular,
        bank_account, associated_account, currency, business_type, status,
        user_created, date_created, user_updated, date_updated
      ) VALUES (
        r_rec.id_business_units,
        r_rec.card_code,
        LEFT(COALESCE(r_rec.card_name,''),100),
        LEFT(COALESCE(r_rec.card_foreign_name,''),100),
        NULLIF(BTRIM(COALESCE(r_rec.federal_tax_id,'')), ''),
        LEFT(COALESCE(r_rec.email_address,''),100),
        LEFT(COALESCE(r_rec.phone1,''),20),
        LEFT(COALESCE(r_rec.cellular,''),30),
        NULL,
        NULLIF(BTRIM(COALESCE(r_rec.debitor_account,'')), ''),
        LEFT(COALESCE(r_rec.currency,''),10),
        NULLIF(BTRIM(COALESCE(r_rec.card_type,'')), ''),
        v_status_code,
        'sync_proc', v_now, 'sync_proc', v_now
      )
      ON CONFLICT (supplier_sap_code) DO UPDATE SET
        business_unit_id      = EXCLUDED.business_unit_id,
        supplier_name         = COALESCE(NULLIF(EXCLUDED.supplier_name,''), suppliers.supplier_name),
        supplier_trade_name   = COALESCE(NULLIF(EXCLUDED.supplier_trade_name,''), suppliers.supplier_trade_name),
        identification_number = COALESCE(NULLIF(EXCLUDED.identification_number,''), suppliers.identification_number),
        email                 = COALESCE(NULLIF(EXCLUDED.email,''), suppliers.email),
        phone_number          = COALESCE(NULLIF(EXCLUDED.phone_number,''), suppliers.phone_number),
        cellular              = COALESCE(NULLIF(EXCLUDED.cellular,''), suppliers.cellular),
        associated_account    = COALESCE(NULLIF(EXCLUDED.associated_account,''), suppliers.associated_account),
        currency              = COALESCE(NULLIF(EXCLUDED.currency,''), suppliers.currency),
        business_type         = COALESCE(NULLIF(EXCLUDED.business_type,''), suppliers.business_type),
        status                = EXCLUDED.status,
        user_updated          = 'sync_proc',
        date_updated          = v_now
      RETURNING id INTO v_existing_id;

    ELSE
      -- UPDATE según owner/target
      IF v_target_bu IS NOT NULL AND v_owner_bu = v_target_bu THEN
        IF r_rec.id_business_units = v_target_bu THEN
          UPDATE public.suppliers s
          SET business_unit_id      = v_target_bu,
              supplier_name         = COALESCE(NULLIF(LEFT(COALESCE(r_rec.card_name,''),100),''), s.supplier_name),
              supplier_trade_name   = COALESCE(NULLIF(LEFT(COALESCE(r_rec.card_foreign_name,''),100),''), s.supplier_trade_name),
              identification_number = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.federal_tax_id,'')),''), s.identification_number),
              email                 = COALESCE(NULLIF(LEFT(COALESCE(r_rec.email_address,''),100),''), s.email),
              phone_number          = COALESCE(NULLIF(LEFT(COALESCE(r_rec.phone1,''),20),''), s.phone_number),
              cellular              = COALESCE(NULLIF(LEFT(COALESCE(r_rec.cellular,''),30),''), s.cellular),
              associated_account    = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.debitor_account,'')),''), s.associated_account),
              currency              = COALESCE(NULLIF(LEFT(COALESCE(r_rec.currency,''),10),''), s.currency),
              business_type         = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.card_type,'')),''), s.business_type),
              status                = v_status_code,
              user_updated          = 'sync_proc',
              date_updated          = v_now
          WHERE s.id = v_existing_id;
        END IF;

      ELSIF v_target_bu IS NOT NULL AND r_rec.id_business_units = v_target_bu THEN
        -- takeover por target
        UPDATE public.suppliers s
        SET business_unit_id      = v_target_bu,
            supplier_name         = COALESCE(NULLIF(LEFT(COALESCE(r_rec.card_name,''),100),''), s.supplier_name),
            supplier_trade_name   = COALESCE(NULLIF(LEFT(COALESCE(r_rec.card_foreign_name,''),100),''), s.supplier_trade_name),
            identification_number = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.federal_tax_id,'')),''), s.identification_number),
            email                 = COALESCE(NULLIF(LEFT(COALESCE(r_rec.email_address,''),100),''), s.email),
            phone_number          = COALESCE(NULLIF(LEFT(COALESCE(r_rec.phone1,''),20),''), s.phone_number),
            cellular              = COALESCE(NULLIF(LEFT(COALESCE(r_rec.cellular,''),30),''), s.cellular),
            associated_account    = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.debitor_account,'')),''), s.associated_account),
            currency              = COALESCE(NULLIF(LEFT(COALESCE(r_rec.currency,''),10),''), s.currency),
            business_type         = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.card_type,'')),''), s.business_type),
            status                = v_status_code,
            user_updated          = 'sync_proc',
            date_updated          = v_now
        WHERE s.id = v_existing_id;

      ELSIF r_rec.id_business_units = v_owner_bu THEN
        -- update por owner actual
        UPDATE public.suppliers s
        SET business_unit_id      = v_owner_bu,
            supplier_name         = COALESCE(NULLIF(LEFT(COALESCE(r_rec.card_name,''),100),''), s.supplier_name),
            supplier_trade_name   = COALESCE(NULLIF(LEFT(COALESCE(r_rec.card_foreign_name,''),100),''), s.supplier_trade_name),
            identification_number = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.federal_tax_id,'')),''), s.identification_number),
            email                 = COALESCE(NULLIF(LEFT(COALESCE(r_rec.email_address,''),100),''), s.email),
            phone_number          = COALESCE(NULLIF(LEFT(COALESCE(r_rec.phone1,''),20),''), s.phone_number),
            cellular              = COALESCE(NULLIF(LEFT(COALESCE(r_rec.cellular,''),30),''), s.cellular),
            associated_account    = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.debitor_account,'')),''), s.associated_account),
            currency              = COALESCE(NULLIF(LEFT(COALESCE(r_rec.currency,''),10),''), s.currency),
            business_type         = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.card_type,'')),''), s.business_type),
            status                = v_status_code,
            user_updated          = 'sync_proc',
            date_updated          = v_now
        WHERE s.id = v_existing_id;
      END IF;
    END IF;

    -- (opcional) reflejar id master en staging
    UPDATE public.sync_bp_suppliers
       SET id = v_existing_id
     WHERE pk_redis = r_rec.pk_redis;

    -- (opcional) log (op corto para evitar VARCHAR(10) overflow)
    IF v_log_enabled THEN
      BEGIN
        INSERT INTO public.sync_bp_suppliers_logs(
          op, supplier_id, supplier_sap_code, bu_param, bu_effective, message, sync_row
        ) VALUES (
          'sp_sup',
          v_existing_id,
          r_rec.card_code,
          v_target_bu,
          r_rec.id_business_units,
          'sync por procedimiento',
          to_jsonb(r_rec)
        );
      EXCEPTION WHEN OTHERS THEN
        RAISE NOTICE 'No se pudo escribir log suppliers: %', SQLERRM;
      END;
    END IF;
  END LOOP;
END;
$procedure$;
-- +goose StatementEnd

-- +goose Down
-- Rollback: elimina el procedimiento
-- +goose StatementBegin
DROP PROCEDURE IF EXISTS public.sp_sync_bp_suppliers_full();
-- +goose StatementEnd
