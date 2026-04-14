-- +goose Up
-- +goose StatementBegin
-- Procedimiento: sincroniza cant_dias y saldo hacia sap_customers
-- y registra en sync_clients_mora.id el id del sap_customers actualizado
CREATE OR REPLACE PROCEDURE public.sp_sync_mora_to_sap_customers()
 LANGUAGE plpgsql
AS $procedure$
BEGIN
  -- ========== FACTURA ==========
  -- Actualiza límites principales
  UPDATE public.sap_customers c
     SET cfg_mora_limit_days   = ROUND(scm.cant_dias)::int,
         cfg_mora_limit_amount = ROUND(scm.saldo::numeric, 2)::numeric(10,2)
  FROM public.sync_clients_mora scm
  WHERE UPPER(COALESCE(scm.description,'')) = 'FACTURA'
    AND c.customer_sap_code = scm.card_code
    AND (
         c.cfg_mora_limit_days   IS DISTINCT FROM ROUND(scm.cant_dias)::int
      OR c.cfg_mora_limit_amount IS DISTINCT FROM ROUND(scm.saldo::numeric, 2)::numeric(10,2)
    );

  -- Escribe de vuelta el id del cliente a la fila de FACTURA
  UPDATE public.sync_clients_mora scm
     SET id = c.id
  FROM public.sap_customers c
  WHERE UPPER(COALESCE(scm.description,'')) = 'FACTURA'
    AND c.customer_sap_code = scm.card_code
    AND (scm.id IS DISTINCT FROM c.id);

  -- ========== NOTA DEBITO ==========
  -- Actualiza límites "note"
  UPDATE public.sap_customers c
     SET cfg_mora_limit_days_note   = ROUND(scm.cant_dias)::int,
         cfg_mora_limit_amount_note = ROUND(scm.saldo::numeric, 2)::numeric(10,2)
  FROM public.sync_clients_mora scm
  WHERE UPPER(COALESCE(scm.description,'')) = 'NOTA DEBITO'
    AND c.customer_sap_code = scm.card_code
    AND (
         c.cfg_mora_limit_days_note   IS DISTINCT FROM ROUND(scm.cant_dias)::int
      OR c.cfg_mora_limit_amount_note IS DISTINCT FROM ROUND(scm.saldo::numeric, 2)::numeric(10,2)
    );

  -- Escribe de vuelta el id del cliente a la fila de NOTA DEBITO
  UPDATE public.sync_clients_mora scm
     SET id = c.id
  FROM public.sap_customers c
  WHERE UPPER(COALESCE(scm.description,'')) = 'NOTA DEBITO'
    AND c.customer_sap_code = scm.card_code
    AND (scm.id IS DISTINCT FROM c.id);

END;
$procedure$
;

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

-- Elimina el procedimiento
DROP PROCEDURE IF EXISTS public.sp_sync_mora_to_sap_customers(integer);

-- Elimina índices creados en el Up
DROP INDEX IF EXISTS public.idx_sync_clients_mora_bu_desc_ccode_updated;
DROP INDEX IF EXISTS public.idx_sap_customers_card_code;

-- +goose StatementEnd