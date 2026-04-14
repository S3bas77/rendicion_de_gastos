-- +goose Up
-- Procedimiento para sincronizar clientes desde staging según BU objetivo
-- +goose StatementBegin
CREATE OR REPLACE PROCEDURE public.sp_sync_bp_clients_full()
LANGUAGE plpgsql
AS $procedure$
DECLARE
  v_target_bu   int;
  v_log_enabled boolean := false;

  r_rec record;          -- fila ganadora por card_code (desde staging)
  v_existing_id int;     -- id en sap_customers (si existe)
  v_owner_bu    int;     -- BU owner actual en sap_customers
  v_status_code varchar(1);
  v_now timestamp := now();
BEGIN
  -- Parámetros operativos
  BEGIN
    SELECT valor::int INTO v_target_bu
    FROM public.parametros
    WHERE grupo='SYNC' AND codigo='clients_target_bu' AND estado='A'
    ORDER BY id DESC LIMIT 1;
  EXCEPTION WHEN OTHERS THEN v_target_bu := NULL;
  END;

  BEGIN
    SELECT CASE WHEN valor ILIKE 'true' OR valor='1' THEN true ELSE false END
      INTO v_log_enabled
    FROM public.parametros
    WHERE grupo='SYNC' AND codigo='clients_logs_enabled_triggers' AND estado='A'
    ORDER BY id DESC LIMIT 1;
  EXCEPTION WHEN OTHERS THEN v_log_enabled := false;
  END;

  /*
   * Elegimos UNA fila “ganadora” por card_code desde staging:
   *  - Si existe fila del BU objetivo => priorizarla (la más reciente)
   *  - Si NO existe target => tomar la más reciente del BU MÍNIMO observado p/ese card_code
   */
  FOR r_rec IN
    WITH stg AS (
      SELECT s.*,
             (CASE WHEN v_target_bu IS NOT NULL AND s.business_unit_id = v_target_bu THEN 1 ELSE 0 END) AS is_target,
             MIN(s.business_unit_id) OVER (PARTITION BY s.card_code) AS min_bu
      FROM public.sync_bp_clients s
      WHERE s.card_code IS NOT NULL AND BTRIM(s.card_code) <> ''
    ),
    ranked AS (
      SELECT *,
             ROW_NUMBER() OVER (
               PARTITION BY card_code
               ORDER BY
                 is_target DESC,                                           -- primero target si existe
                 CASE WHEN is_target = 0 THEN min_bu END ASC,              -- si no es target, prioriza BU mínimo
                 sync_updated_at DESC                                      -- y dentro, el más reciente
             ) AS rn
      FROM stg
    )
    SELECT * FROM ranked WHERE rn = 1
    ORDER BY card_code
  LOOP
    -- Estado actual en master (lock fila si existe)
    SELECT c.id, c.business_unit_id
      INTO v_existing_id, v_owner_bu
    FROM public.sap_customers c
    WHERE c.customer_sap_code = r_rec.card_code
    FOR UPDATE OF c;

    -- Mapear status desde staging
    v_status_code := CASE
      WHEN COALESCE(UPPER(BTRIM(r_rec.status)), '') IN ('Y','YES','TRUE','1','TYES') THEN 'A'
      ELSE 'I'
    END;

    IF v_existing_id IS NULL THEN
      -- INSERT determinista (ya viene “ganador” con target o BU mínimo)
      INSERT INTO public.sap_customers (
        business_unit_id, customer_sap_code, customer_name, customer_trade_name,
        regional_id, business_type, business_parterns_type, identification_number,
        mail, phone_number, cellular, bank_account, associated_account, currency,
        cfg_expense_limit, cfg_expense_limit_days, cfg_mora_limit_amount, cfg_mora_limit_days,
        cfg_limit_date_report, contact_name, contact_email, issuer, status,
        user_created, date_created, user_updated, date_updated
      ) VALUES (
        r_rec.business_unit_id,
        r_rec.card_code,
        LEFT(COALESCE(r_rec.legal_name,''),100),
        LEFT(COALESCE(r_rec.trade_name,''),100),
        NULL,
        NULLIF(BTRIM(COALESCE(r_rec.legal_sector,'')), ''),
        NULL,
        NULLIF(BTRIM(COALESCE(r_rec.id_number,'')), ''),
        LEFT(COALESCE(NULLIF(BTRIM(r_rec.email_address),''), NULL),100),
        LEFT(COALESCE(r_rec.phone_number,''),20),
        LEFT(COALESCE(r_rec.cellular,''),20),
        NULL,
        NULLIF(BTRIM(COALESCE(r_rec.debtor_account,'')), ''),
        LEFT(COALESCE(r_rec.currency,''),10),
        NULL, 0, NULL, 0, NULL,
        NULLIF(BTRIM(COALESCE(r_rec.contact_name,'')), ''),
        NULLIF(BTRIM(COALESCE(r_rec.contact_email,'')), ''),
        NULLIF(BTRIM(COALESCE(r_rec.issuer,'')), ''),
        v_status_code,
        'sync_proc', v_now, 'sync_proc', v_now
      )
      ON CONFLICT (customer_sap_code) DO UPDATE SET
        business_unit_id       = EXCLUDED.business_unit_id,
        customer_name          = COALESCE(NULLIF(EXCLUDED.customer_name,''), sap_customers.customer_name),
        customer_trade_name    = COALESCE(NULLIF(EXCLUDED.customer_trade_name,''), sap_customers.customer_trade_name),
        business_type          = COALESCE(NULLIF(EXCLUDED.business_type,''), sap_customers.business_type),
        identification_number  = COALESCE(NULLIF(EXCLUDED.identification_number,''), sap_customers.identification_number),
        mail                   = COALESCE(NULLIF(EXCLUDED.mail,''), sap_customers.mail),
        phone_number           = COALESCE(NULLIF(EXCLUDED.phone_number,''), sap_customers.phone_number),
        cellular               = COALESCE(NULLIF(EXCLUDED.cellular,''), sap_customers.cellular),
        associated_account     = COALESCE(NULLIF(EXCLUDED.associated_account,''), sap_customers.associated_account),
        currency               = COALESCE(NULLIF(EXCLUDED.currency,''), sap_customers.currency),
        contact_name           = COALESCE(NULLIF(EXCLUDED.contact_name,''), sap_customers.contact_name),
        contact_email          = COALESCE(NULLIF(EXCLUDED.contact_email,''), sap_customers.contact_email),
        issuer                 = COALESCE(NULLIF(EXCLUDED.issuer,''), sap_customers.issuer),
        status                 = EXCLUDED.status,
        user_updated           = 'sync_proc',
        date_updated           = v_now
      RETURNING id INTO v_existing_id;

    ELSE
      -- UPDATE controlado por política owner/target
      IF v_target_bu IS NOT NULL AND v_owner_bu = v_target_bu THEN
        IF r_rec.business_unit_id = v_target_bu THEN
          UPDATE public.sap_customers sc
          SET business_unit_id       = v_target_bu,
              customer_name          = COALESCE(NULLIF(LEFT(COALESCE(r_rec.legal_name,''),100),''), sc.customer_name),
              customer_trade_name    = COALESCE(NULLIF(LEFT(COALESCE(r_rec.trade_name,''),100),''), sc.customer_trade_name),
              business_type          = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.legal_sector,'')),''), sc.business_type),
              identification_number  = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.id_number,'')),''), sc.identification_number),
              mail                   = COALESCE(NULLIF(LEFT(COALESCE(NULLIF(BTRIM(r_rec.email_address),''), NULL),100),''), sc.mail),
              phone_number           = COALESCE(NULLIF(LEFT(COALESCE(r_rec.phone_number,''),20),''), sc.phone_number),
              cellular               = COALESCE(NULLIF(LEFT(COALESCE(r_rec.cellular,''),20),''), sc.cellular),
              associated_account     = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.debtor_account,'')),''), sc.associated_account),
              currency               = COALESCE(NULLIF(LEFT(COALESCE(r_rec.currency,''),10),''), sc.currency),
              contact_name           = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.contact_name,'')),''), sc.contact_name),
              contact_email          = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.contact_email,'')),''), sc.contact_email),
              issuer                 = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.issuer,'')),''), sc.issuer),
              status                 = v_status_code,
              user_updated           = 'sync_proc',
              date_updated           = v_now
          WHERE sc.id = v_existing_id;
        END IF;

      ELSIF v_target_bu IS NOT NULL AND r_rec.business_unit_id = v_target_bu THEN
        -- takeover por target
        UPDATE public.sap_customers sc
        SET business_unit_id       = v_target_bu,
            customer_name          = COALESCE(NULLIF(LEFT(COALESCE(r_rec.legal_name,''),100),''), sc.customer_name),
            customer_trade_name    = COALESCE(NULLIF(LEFT(COALESCE(r_rec.trade_name,''),100),''), sc.customer_trade_name),
            business_type          = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.legal_sector,'')),''), sc.business_type),
            identification_number  = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.id_number,'')),''), sc.identification_number),
            mail                   = COALESCE(NULLIF(LEFT(COALESCE(NULLIF(BTRIM(r_rec.email_address),''), NULL),100),''), sc.mail),
            phone_number           = COALESCE(NULLIF(LEFT(COALESCE(r_rec.phone_number,''),20),''), sc.phone_number),
            cellular               = COALESCE(NULLIF(LEFT(COALESCE(r_rec.cellular,''),20),''), sc.cellular),
            associated_account     = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.debtor_account,'')),''), sc.associated_account),
            currency               = COALESCE(NULLIF(LEFT(COALESCE(r_rec.currency,''),10),''), sc.currency),
            contact_name           = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.contact_name,'')),''), sc.contact_name),
            contact_email          = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.contact_email,'')),''), sc.contact_email),
            issuer                 = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.issuer,'')),''), sc.issuer),
            status                 = v_status_code,
            user_updated           = 'sync_proc',
            date_updated           = v_now
        WHERE sc.id = v_existing_id;

      ELSIF r_rec.business_unit_id = v_owner_bu THEN
        -- update por owner actual
        UPDATE public.sap_customers sc
        SET business_unit_id       = v_owner_bu,
            customer_name          = COALESCE(NULLIF(LEFT(COALESCE(r_rec.legal_name,''),100),''), sc.customer_name),
            customer_trade_name    = COALESCE(NULLIF(LEFT(COALESCE(r_rec.trade_name,''),100),''), sc.customer_trade_name),
            business_type          = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.legal_sector,'')),''), sc.business_type),
            identification_number  = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.id_number,'')),''), sc.identification_number),
            mail                   = COALESCE(NULLIF(LEFT(COALESCE(NULLIF(BTRIM(r_rec.email_address),''), NULL),100),''), sc.mail),
            phone_number           = COALESCE(NULLIF(LEFT(COALESCE(r_rec.phone_number,''),20),''), sc.phone_number),
            cellular               = COALESCE(NULLIF(LEFT(COALESCE(r_rec.cellular,''),20),''), sc.cellular),
            associated_account     = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.debtor_account,'')),''), sc.associated_account),
            currency               = COALESCE(NULLIF(LEFT(COALESCE(r_rec.currency,''),10),''), sc.currency),
            contact_name           = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.contact_name,'')),''), sc.contact_name),
            contact_email          = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.contact_email,'')),''), sc.contact_email),
            issuer                 = COALESCE(NULLIF(BTRIM(COALESCE(r_rec.issuer,'')),''), sc.issuer),
            status                 = v_status_code,
            user_updated           = 'sync_proc',
            date_updated           = v_now
        WHERE sc.id = v_existing_id;
      END IF;
    END IF;

    -- (opcional) reflejar id master en la fila ganadora de staging
    UPDATE public.sync_bp_clients
       SET id = v_existing_id
     WHERE pk_redis = r_rec.pk_redis;

    -- (opcional) log por fila ganadora
    IF v_log_enabled THEN
      BEGIN
        INSERT INTO public.sync_bp_clients_log(
          action, reason, pk_redis, card_code, bu_source, bu_target, client_id, status, u_embaidtm, issuer, message
        ) VALUES (
          CASE WHEN v_existing_id IS NULL THEN 'insert' ELSE 'update_or_skip' END,
          NULL, r_rec.pk_redis, r_rec.card_code,
          r_rec.business_unit_id, v_target_bu, v_existing_id, v_status_code,
          r_rec.u_embaidtm, r_rec.issuer, 'sp_sync_bp_clients_full'
        );
      EXCEPTION WHEN OTHERS THEN
        RAISE NOTICE 'No se pudo escribir log en sync_bp_clients_log: %', SQLERRM;
      END;
    END IF;
  END LOOP;
END;
$procedure$;
-- +goose StatementEnd

-- +goose Down
-- Rollback: elimina el procedimiento
-- +goose StatementBegin
DROP PROCEDURE IF EXISTS public.sp_sync_bp_clients_full();
-- +goose StatementEnd
