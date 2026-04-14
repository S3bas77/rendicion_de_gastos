
select
  er.jbpm_instance_state,
  er.request_number, 
  p.id,
  p.code,
  p.name,
  p.company_db 
FROM public.expense_requests er
JOIN public.projects p
  ON p.id = er.project_id
WHERE er.jbpm_instance_state = 'STATE_COMPLETED' and er.project_id IS NOT null order by id asc;


--1
DELETE FROM public.projects p
WHERE NOT EXISTS (
  SELECT 1
  FROM public.expense_requests er
  WHERE er.project_id = p.id
);

select
  er.request_number,
  p.id,
  p.code,
  p.name
FROM public.expense_requests er
JOIN public.projects p
  ON p.id = er.project_id
WHERE er.project_id IS NOT null order by id asc;

SELECT COUNT(DISTINCT p.id) AS total_proyectos_utilizados
FROM public.expense_requests er
JOIN public.projects p
  ON p.id = er.project_id
WHERE er.project_id IS NOT NULL;

select count(*) from projects;

SELECT id,code,company_db FROM public.projects where code like '%SR%' and company_db ='2';
SELECT id,code,company_db FROM public.projects where code like '%RE%' and company_db ='8';
SELECT id,code,company_db FROM public.projects where code like '%LI%' and company_db ='7'; ---
SELECT id,code,company_db FROM public.projects where code like '%NE%' and company_db ='5'; ---
SELECT id,code,company_db FROM public.projects where code like '%SC%' and company_db ='6';

SELECT count(id) FROM public.projects where code like '%SR%' and company_db ='2';
SELECT count(id)  FROM public.projects where code like '%RE%' and company_db ='8';
SELECT count(id) FROM public.projects where code like '%LI%' and company_db ='7'; 
SELECT count(id) FROM public.projects where code like '%NE%' and company_db ='5'; 
SELECT count(id)  FROM public.projects where code like '%SC%' and company_db ='6';






CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS ux_projects_code
ON public.projects (code);


CREATE OR REPLACE PROCEDURE public.sp_sync_projects_full()
 LANGUAGE plpgsql
AS $procedure$
DECLARE
  v_log_enabled   boolean := false;

  r_rec           record;
  v_estado_code   text;
  v_now           timestamp := now();

  v_upsert_id     bigint;
  v_action        text;

  v_tm_states_raw text;
  v_tm_states_arr text[];
BEGIN
  -- Logs enabled
  BEGIN
    SELECT CASE WHEN valor ILIKE 'true' OR valor = '1' THEN true ELSE false END
      INTO v_log_enabled
    FROM public.parametros
    WHERE grupo = 'SYNC'
      AND codigo = 'projects_logs_enabled_triggers'
      AND estado = 'A'
    ORDER BY id DESC
    LIMIT 1;
  EXCEPTION WHEN OTHERS THEN
    v_log_enabled := false;
  END;

  -- Estados TM permitidos (CSV en parametros: SYNC/tm_project_states)
  BEGIN
    SELECT valor
      INTO v_tm_states_raw
    FROM public.parametros
    WHERE grupo = 'SYNC'
      AND codigo = 'tm_project_states'
      AND estado = 'A'
    ORDER BY id DESC
    LIMIT 1;

    v_tm_states_arr := ARRAY(
      SELECT UPPER(BTRIM(x))
      FROM unnest(string_to_array(COALESCE(v_tm_states_raw, ''), ',')) AS x
      WHERE BTRIM(x) <> ''
    );
  EXCEPTION WHEN OTHERS THEN
    v_tm_states_arr := ARRAY[]::text[];
  END;

  /*
   * GANADOR por code (1 por code):
   * - dest_bu se deriva del tag del code: SR=2, LI=7, SC=6, RE=8, NE=5
   * - si existe en staging una fila cuyo id_business_units coincide con dest_bu, se prioriza
   * - luego el más reciente por sync_updated_at y desempate por pk_redis
   */
  FOR r_rec IN
    WITH raw AS (
      SELECT
        s.*,
        BTRIM(s.code) AS code_norm,
        UPPER(BTRIM(split_part(BTRIM(s.code), '-', 2))) AS code_tag
      FROM public.sync_proyectos s
      WHERE s.code IS NOT NULL
        AND BTRIM(s.code) <> ''
    ),
    mapped AS (
      SELECT
        r.*,
        CASE r.code_tag
          WHEN 'SR' THEN 2
          WHEN 'LI' THEN 7
          WHEN 'SC' THEN 6
          WHEN 'RE' THEN 8
          WHEN 'NE' THEN 5
          ELSE NULL
        END AS dest_bu
      FROM raw r
    ),
    base AS (
      SELECT
        m.*,
        CASE WHEN m.dest_bu IS NOT NULL AND m.id_business_units = m.dest_bu THEN 1 ELSE 0 END AS is_mapped
      FROM mapped m
      WHERE m.dest_bu IS NOT NULL
    ),
    ranked AS (
      SELECT
        b.*,
        ROW_NUMBER() OVER (
          PARTITION BY b.code_norm
          ORDER BY
            b.is_mapped DESC,
            b.sync_updated_at DESC,
            b.pk_redis DESC
        ) AS rn
      FROM base b
    )
    SELECT *
    FROM ranked
    WHERE rn = 1
    ORDER BY code_norm
  LOOP
    -- Mapear estado: si viene descripcion_estado_tm, manda; si no, usa u_estado
    IF NULLIF(BTRIM(r_rec.descripcion_estado_tm), '') IS NOT NULL THEN
      IF UPPER(BTRIM(r_rec.descripcion_estado_tm)) = ANY (v_tm_states_arr) THEN
        v_estado_code := 'A';
      ELSE
        v_estado_code := 'I';
      END IF;
    ELSE
      v_estado_code := CASE
                         WHEN r_rec.u_estado = 1 THEN 'I'
                         WHEN r_rec.u_estado = 2 THEN 'A'
                         ELSE NULL
                       END;
    END IF;

    -- UPSERT único por code, usando company_db derivado del code (dest_bu)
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
        r_rec.code_norm, NULLIF(BTRIM(r_rec.name), ''),
        r_rec.valid_from, r_rec.valid_to, NULLIF(BTRIM(r_rec.active), ''),
        NULLIF(BTRIM(r_rec.u_reembol), ''), NULLIF(BTRIM(r_rec.u_factur), ''), NULLIF(BTRIM(r_rec.u_moneda_tarifa), ''), r_rec.u_tar_plana, NULLIF(BTRIM(r_rec.u_idioma), ''), NULLIF(BTRIM(r_rec.u_y), ''),
        r_rec.u_monto_fijo, NULLIF(BTRIM(r_rec.u_comentarios), ''), v_estado_code, NULLIF(BTRIM(r_rec.u_clien_code), ''), NULLIF(BTRIM(r_rec.u_clien_nom), ''),
        NULLIF(BTRIM(r_rec.u_forma_cobro), ''), r_rec.u_fecha_creacion_p, NULLIF(BTRIM(r_rec.u_area_proyecto), ''), NULLIF(BTRIM(r_rec.practice_area_code), ''), NULLIF(BTRIM(r_rec.u_abogado_encargado), ''),
        r_rec.u_tarifa, r_rec.u_horas_retainer, NULLIF(BTRIM(r_rec.u_regional), ''), NULLIF(BTRIM(r_rec.u_embaidtm), ''), NULLIF(BTRIM(r_rec.u_gasto_reembolsable), ''),
        NULLIF(BTRIM(r_rec.u_incluye_iva), ''), NULLIF(BTRIM(r_rec.u_moneda_proyecto), ''), NULLIF(BTRIM(r_rec.u_soc_responsable), ''), NULLIF(BTRIM(r_rec.u_tipo_honorario), ''),
        r_rec.u_cod_anterior, NULLIF(BTRIM(r_rec.u_sucursal), ''),
        COALESCE(r_rec.sync_updated_at, v_now), r_rec.dest_bu, r_rec.responsible_id, NULLIF(BTRIM(r_rec.issuer), ''), NULLIF(r_rec.id_subarea_tm, ''), NULLIF(r_rec.subarea_description, '')
      )
      ON CONFLICT (code) DO UPDATE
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
        subarea_description  = COALESCE(NULLIF(EXCLUDED.subarea_description, ''),   projects.subarea_description),
        company_db           = EXCLUDED.company_db
      RETURNING id, (xmax = 0) AS inserted
    )
    SELECT id,
           CASE WHEN inserted THEN 'ins' ELSE 'upd' END
      INTO v_upsert_id, v_action
    FROM up;

    -- Reflejar id en staging para todas las filas del mismo code
    UPDATE public.sync_proyectos
       SET id = v_upsert_id
     WHERE BTRIM(code) = r_rec.code_norm;

    -- Logging (si falla, no rompe el proceso)
    IF v_log_enabled THEN
      BEGIN
        INSERT INTO public.sync_projects_log(
          action, reason, pk_redis, code, bu_source, bu_target, company_db,
          project_id, issuer, u_estado_src, u_estado_dst, message, extra
        ) VALUES (
          v_action, NULL, r_rec.pk_redis, r_rec.code_norm, r_rec.id_business_units, r_rec.dest_bu, r_rec.dest_bu,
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

CALL public.sp_sync_projects_full();

select count(*) from projects;

SELECT DISTINCT
  p.company_db,
  p.id AS project_id,
  p.code,
  p.name
FROM public.expense_requests er
JOIN public.projects p
  ON p.id = er.project_id
WHERE er.project_id IS NOT NULL
ORDER BY p.company_db, p.id;

--- duplicados

SELECT
  btrim(code) AS code_norm,
  COUNT(*)    AS duplicates
FROM public.projects
GROUP BY btrim(code)
HAVING COUNT(*) > 1
ORDER BY duplicates DESC, code_norm;

SELECT p.*
FROM public.projects p
JOIN (
  SELECT btrim(code) AS code_norm
  FROM public.projects
  GROUP BY btrim(code)
  HAVING COUNT(*) > 1
) d
  ON btrim(p.code) = d.code_norm
ORDER BY btrim(p.code), p.id;

SELECT
  btrim(code)       AS code_norm,
  btrim(company_db) AS company_db_norm,
  COUNT(*)          AS duplicates
FROM public.projects
GROUP BY btrim(code), btrim(company_db)
HAVING COUNT(*) > 1
ORDER BY duplicates DESC, code_norm, company_db_norm;

SELECT p.*
FROM public.projects p
JOIN (
  SELECT btrim(code) AS code_norm, btrim(company_db) AS company_db_norm
  FROM public.projects
  GROUP BY btrim(code), btrim(company_db)
  HAVING COUNT(*) > 1
) d
  ON btrim(p.code) = d.code_norm
 AND btrim(p.company_db) = d.company_db_norm
ORDER BY btrim(p.code), btrim(p.company_db), p.id;

