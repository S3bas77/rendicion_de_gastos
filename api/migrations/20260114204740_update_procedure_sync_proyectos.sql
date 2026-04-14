-- +goose Up
-- +goose StatementBegin
DROP PROCEDURE IF EXISTS public.sp_sync_projects_full();

CREATE OR REPLACE PROCEDURE public.sp_sync_projects_full()
 LANGUAGE plpgsql
AS $procedure$
DECLARE
  v_target_bu    int;
  v_log_enabled  boolean := false;

  r_rec          record;      -- fila ganadora por code desde staging
  v_estado_code  text;        -- 'A'/'I' mapeado
  v_now          timestamp := now();

  v_upsert_id    bigint;      -- id en projects tras upsert
  v_action       text;        -- 'ins' | 'upd'

  v_tm_states_raw text;       -- (ADD) valor crudo del parámetro (CSV)
  v_tm_states_arr text[];     -- (ADD) estados TM normalizados para comparación
BEGIN
  -- Parámetros
  BEGIN
    SELECT valor::int INTO v_target_bu
    FROM public.parametros
    WHERE grupo='SYNC' AND codigo='projects_target_bu' AND estado='A'
    ORDER BY id DESC LIMIT 1;
  EXCEPTION WHEN OTHERS THEN
    v_target_bu := NULL;
  END;

  BEGIN
    SELECT CASE WHEN valor ILIKE 'true' OR valor='1' THEN true ELSE false END
      INTO v_log_enabled
    FROM public.parametros
    WHERE grupo='SYNC' AND codigo='projects_logs_enabled_triggers' AND estado='A'
    ORDER BY id DESC LIMIT 1;
  EXCEPTION WHEN OTHERS THEN
    v_log_enabled := false;
  END;

  BEGIN
    SELECT valor INTO v_tm_states_raw  -- (ADD)
    FROM public.parametros
    WHERE grupo='SYNC' AND codigo='tm_project_states' AND estado='A'
    ORDER BY id DESC LIMIT 1;

    v_tm_states_arr := ARRAY(          -- (ADD)
      SELECT UPPER(BTRIM(x))
      FROM unnest(string_to_array(COALESCE(v_tm_states_raw,''), ',')) AS x
      WHERE BTRIM(x) <> ''
    );
  EXCEPTION WHEN OTHERS THEN
    v_tm_states_arr := ARRAY[]::text[]; -- (ADD)
  END;

  /*
   * GANADOR por code:
   *  - Prioriza target si existe (is_target=1), dentro del target toma el más reciente
   *  - Si no hay target, toma el más reciente del BU mínimo observado para ese code
   * Además, calculamos el BU de destino (dest_bu) para company_db.
   */
  FOR r_rec IN
    WITH base AS (
      SELECT s.*,
             (CASE WHEN v_target_bu IS NOT NULL AND s.id_business_units = v_target_bu THEN 1 ELSE 0 END) AS is_target,
             MIN(s.id_business_units) OVER (PARTITION BY s.code) AS min_bu
      FROM public.sync_proyectos s
      WHERE s.code IS NOT NULL AND BTRIM(s.code) <> ''
    ),
    ranked AS (
      SELECT * ,
             ROW_NUMBER() OVER (
               PARTITION BY code
               ORDER BY
                 is_target DESC,
                 CASE WHEN is_target = 0 THEN min_bu END ASC,
                 sync_updated_at DESC
             ) AS rn,
             CASE
               WHEN is_target = 1 THEN v_target_bu
               ELSE min_bu
             END AS dest_bu
      FROM base
    )
    SELECT *
    FROM ranked
    WHERE rn = 1
    ORDER BY code
  LOOP
    -- Mapear estado: si viene estado_tm, manda; si no, usa u_estado (MOD)
    IF NULLIF(BTRIM(r_rec.descripcion_estado_tm), '') IS NOT NULL THEN  -- (ADD)
      IF UPPER(BTRIM(r_rec.descripcion_estado_tm)) = ANY (v_tm_states_arr) THEN -- (ADD)
        v_estado_code := 'A';                                -- (ADD)
      ELSE
        v_estado_code := 'I';                                -- (ADD)
      END IF;
    ELSE
      v_estado_code := CASE                                  -- (MOD)
                         WHEN r_rec.u_estado = 1 THEN 'I'
                         WHEN r_rec.u_estado = 2 THEN 'A'
                         ELSE NULL
                       END;
    END IF;

    -- UPSERT en (code, company_db = dest_bu)
    WITH up AS (
      INSERT INTO public.projects (
        code, "name",
        valid_from, valid_to, active,
        u_reembol, u_factur, u_moneda_tarifa, u_tar_plana, u_idioma, u_y,
        u_monto_fijo, u_comentarios, u_estado, u_clien_code, u_clien_nom,
        u_forma_cobro, u_fecha_creacion_p, u_area_proyecto, u_area_proyecto_code, u_abogado_encargado,
        u_tarifa, u_horas_retainer, u_regional, u_embaidtm, u_gasto_reembolsable,
        u_incluye_iva, u_moneda_proyecto, u_soc_responsable, u_tipo_honorario,
        u_cod_anterior, u_sucursal,
        sync_updated_at, company_db, responsible_id, issuer, id_subarea_tm, subarea_description
      )
      VALUES (
        r_rec.code, NULLIF(BTRIM(r_rec.name), ''),
        r_rec.valid_from, r_rec.valid_to, NULLIF(BTRIM(r_rec.active), ''),
        NULLIF(BTRIM(r_rec.u_reembol), ''), NULLIF(BTRIM(r_rec.u_factur), ''), NULLIF(BTRIM(r_rec.u_moneda_tarifa), ''), r_rec.u_tar_plana, NULLIF(BTRIM(r_rec.u_idioma), ''), NULLIF(BTRIM(r_rec.u_y), ''),
        r_rec.u_monto_fijo, NULLIF(BTRIM(r_rec.u_comentarios), ''), v_estado_code, NULLIF(BTRIM(r_rec.u_clien_code), ''), NULLIF(BTRIM(r_rec.u_clien_nom), ''),
        NULLIF(BTRIM(r_rec.u_forma_cobro), ''), r_rec.u_fecha_creacion_p, NULLIF(BTRIM(r_rec.u_area_proyecto), ''), NULLIF(BTRIM(r_rec.practice_area_code), ''), NULLIF(BTRIM(r_rec.u_abogado_encargado), ''),
        r_rec.u_tarifa, r_rec.u_horas_retainer, NULLIF(BTRIM(r_rec.u_regional), ''), NULLIF(BTRIM(r_rec.u_embaidtm), ''), NULLIF(BTRIM(r_rec.u_gasto_reembolsable), ''),
        NULLIF(BTRIM(r_rec.u_incluye_iva), ''), NULLIF(BTRIM(r_rec.u_moneda_proyecto), ''), NULLIF(BTRIM(r_rec.u_soc_responsable), ''), NULLIF(BTRIM(r_rec.u_tipo_honorario), ''),
        r_rec.u_cod_anterior, NULLIF(BTRIM(r_rec.u_sucursal), ''),
        COALESCE(r_rec.sync_updated_at, v_now), r_rec.dest_bu, r_rec.responsible_id, NULLIF(BTRIM(r_rec.issuer), ''), NULLIF(r_rec.id_subarea_tm, ''), NULLIF(r_rec.subarea_description, '')
      )
      ON CONFLICT (code, company_db) DO UPDATE
      SET
        "name"               = COALESCE(NULLIF(EXCLUDED."name", ''),               projects."name"),
        valid_from           = COALESCE(EXCLUDED.valid_from,                        projects.valid_from),
        valid_to             = COALESCE(EXCLUDED.valid_to,                          projects.valid_to),
        active               = COALESCE(NULLIF(EXCLUDED.active, ''),                projects.active),
        u_reembol            = COALESCE(NULLIF(EXCLUDED.u_reembol, ''),             projects.u_reembol),
        u_factur             = COALESCE(NULLIF(EXCLUDED.u_factur, ''),              projects.u_factur),
        u_moneda_tarifa      = COALESCE(NULLIF(EXCLUDED.u_moneda_tarifa, ''),       projects.u_moneda_tarifa),
        u_tar_plana          = COALESCE(EXCLUDED.u_tar_plana,                       projects.u_tar_plana),
        u_idioma             = COALESCE(NULLIF(EXCLUDED.u_idioma, ''),              projects.u_idioma),
        u_y                  = COALESCE(NULLIF(EXCLUDED.u_y, ''),                   projects.u_y),
        u_monto_fijo         = COALESCE(EXCLUDED.u_monto_fijo,                      projects.u_monto_fijo),
        u_comentarios        = COALESCE(NULLIF(EXCLUDED.u_comentarios, ''),         projects.u_comentarios),
        u_estado             = COALESCE(NULLIF(EXCLUDED.u_estado, ''),              projects.u_estado),
        u_clien_code         = COALESCE(NULLIF(EXCLUDED.u_clien_code, ''),          projects.u_clien_code),
        u_clien_nom          = COALESCE(NULLIF(EXCLUDED.u_clien_nom, ''),           projects.u_clien_nom),
        u_forma_cobro        = COALESCE(NULLIF(EXCLUDED.u_forma_cobro, ''),         projects.u_forma_cobro),
        u_fecha_creacion_p   = COALESCE(EXCLUDED.u_fecha_creacion_p,                projects.u_fecha_creacion_p),
        u_area_proyecto      = COALESCE(NULLIF(EXCLUDED.u_area_proyecto, ''),       projects.u_area_proyecto),
        u_area_proyecto_code = COALESCE(NULLIF(EXCLUDED.u_area_proyecto_code, ''), projects.u_area_proyecto_code),
        u_abogado_encargado  = COALESCE(NULLIF(EXCLUDED.u_abogado_encargado, ''),   projects.u_abogado_encargado),
        u_tarifa             = COALESCE(EXCLUDED.u_tarifa,                          projects.u_tarifa),
        u_horas_retainer     = COALESCE(EXCLUDED.u_horas_retainer,                  projects.u_horas_retainer),
        u_regional           = COALESCE(NULLIF(EXCLUDED.u_regional, ''),            projects.u_regional),
        u_embaidtm           = COALESCE(NULLIF(EXCLUDED.u_embaidtm, ''),            projects.u_embaidtm),
        u_gasto_reembolsable = COALESCE(NULLIF(EXCLUDED.u_gasto_reembolsable, ''),  projects.u_gasto_reembolsable),
        u_incluye_iva        = COALESCE(NULLIF(EXCLUDED.u_incluye_iva, ''),         projects.u_incluye_iva),
        u_moneda_proyecto    = COALESCE(NULLIF(EXCLUDED.u_moneda_proyecto, ''),     projects.u_moneda_proyecto),
        u_soc_responsable    = COALESCE(NULLIF(EXCLUDED.u_soc_responsable, ''),     projects.u_soc_responsable),
        u_tipo_honorario     = COALESCE(NULLIF(EXCLUDED.u_tipo_honorario, ''),      projects.u_tipo_honorario),
        u_cod_anterior       = COALESCE(EXCLUDED.u_cod_anterior,                    projects.u_cod_anterior),
        u_sucursal           = COALESCE(NULLIF(EXCLUDED.u_sucursal, ''),            projects.u_sucursal),
        sync_updated_at      = COALESCE(EXCLUDED.sync_updated_at,                   projects.sync_updated_at),
        responsible_id       = COALESCE(EXCLUDED.responsible_id,                    projects.responsible_id),
        issuer               = COALESCE(NULLIF(EXCLUDED.issuer, ''),                projects.issuer),
        id_subarea_tm        = COALESCE(NULLIF(EXCLUDED.id_subarea_tm, ''),         projects.id_subarea_tm),
        subarea_description  = COALESCE(NULLIF(EXCLUDED.subarea_description, ''),   projects.subarea_description)

      RETURNING id, (xmax = 0) AS inserted
    )
    SELECT id,
           CASE WHEN inserted THEN 'ins' ELSE 'upd' END
      INTO v_upsert_id, v_action
    FROM up;

    -- (Opcional) reflejar id en staging de la fila ganadora
    UPDATE public.sync_proyectos
       SET id = v_upsert_id
     WHERE pk_redis = r_rec.pk_redis;

    -- Logging (no dejar que un fallo de log rompa el proceso)
    IF v_log_enabled THEN
      BEGIN
        INSERT INTO public.sync_projects_log(
          action, reason, pk_redis, code, bu_source, bu_target, company_db,
          project_id, issuer, u_estado_src, u_estado_dst, message, extra
        ) VALUES (
          v_action, NULL, r_rec.pk_redis, r_rec.code, r_rec.id_business_units, v_target_bu, r_rec.dest_bu,
          v_upsert_id, r_rec.issuer, r_rec.u_estado, v_estado_code,
          'sp_sync_projects_full', jsonb_build_object('sync_updated_at', r_rec.sync_updated_at)
        );
      EXCEPTION WHEN OTHERS THEN
        RAISE NOTICE 'No se pudo escribir log en sync_projects_log: %', SQLERRM;
      END;
    END IF;
  END LOOP;
END;
$procedure$
;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP PROCEDURE IF EXISTS public.sp_sync_projects_full();
-- +goose StatementEnd
