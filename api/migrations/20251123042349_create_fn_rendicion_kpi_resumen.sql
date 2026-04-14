-- +goose Up
-- +goose StatementBegin
-- Eliminar versión antigua (3 parámetros)
DROP FUNCTION IF EXISTS public.fn_rendicion_kpi_resumen(
  integer,
  date,
  text[]
);

-- Crear nueva versión con rango de fechas (5 parámetros)
CREATE OR REPLACE FUNCTION public.fn_rendicion_kpi_resumen(
    p_usuario_id integer DEFAULT NULL::integer,
    p_hoy        date    DEFAULT CURRENT_DATE,
    p_task_names text[]  DEFAULT NULL::text[],
    p_desde      date    DEFAULT NULL,
    p_hasta      date    DEFAULT NULL
)
RETURNS TABLE(
    kpi_pct numeric,
    kpi_cliente_pct numeric,
    kpi_monto_pendiente numeric,
    kpi_reembolso_pendiente numeric,
    cnt_pendientes integer,
    cnt_en_plazo integer,
    cnt_vencidos integer,
    cnt_rechazados integer,
    cnt_reembolso_pendiente integer,
    max_dias_vencidos integer,
    max_vencida_request_number text,
    max_vencida_task_name text,
    max_vencida_deadline date,
    max_vencida_dias integer
)
LANGUAGE sql
STABLE
AS $function$
WITH
tasks AS (
  SELECT lower(btrim(t)) AS task_name_norm
  FROM unnest(p_task_names) AS t
),

-- Base: forzamos la zona a America/La_Paz para que no se mueva a UTC
base AS (
  SELECT
    ere.id,
    ere.usuario_asignado_id,
    ere.request_number,
    COALESCE(ere.task_id, -1)                          AS task_id_key,
    lower(btrim(COALESCE(ere.action_event, '')))       AS action_event_norm,
    lower(btrim(COALESCE(ere.compliance_status, '')))  AS compliance_norm_persist,
    lower(btrim(COALESCE(ere.task_name, '')))          AS task_name_norm,
    lower(btrim(COALESCE(ere.flow_state, '')))         AS flow_state_norm,
    ere.end_date,
    ere.created_date::date                             AS created_dt,
    (ere.deadline_status AT TIME ZONE 'America/La_Paz')       AS deadline_ts_lpz,
    (ere.deadline_status AT TIME ZONE 'America/La_Paz')::date AS deadline_dt_lpz
  FROM expense_request_events ere
  WHERE ere.task_id IS NOT NULL
    AND (p_usuario_id IS NULL OR ere.usuario_asignado_id = p_usuario_id)
    AND (
      p_task_names IS NULL
      OR EXISTS (
        SELECT 1
        FROM tasks t
        WHERE t.task_name_norm = lower(btrim(COALESCE(ere.task_name,'')))
      )
    )
    AND (p_desde IS NULL OR ere.created_date::date >= p_desde)
    AND (p_hasta IS NULL OR ere.created_date::date <= p_hasta)
),

-- Recalcular compliance contra p_hoy usando fecha LPZ
pendientes_calc AS (
  SELECT
    b.*,
    CASE
      WHEN b.end_date IS NOT NULL OR b.action_event_norm <> '' THEN NULL
      WHEN b.deadline_dt_lpz IS NULL THEN 'plazo en tiempo'
      WHEN (b.deadline_dt_lpz < p_hoy) THEN 'plazo vencido'
      ELSE 'plazo en tiempo'
    END AS compliance_calc
  FROM base b
),

ultima_compliance AS (
  SELECT DISTINCT ON (request_number, task_id_key)
         request_number, task_id_key, compliance_calc AS compliance_norm
  FROM pendientes_calc
  WHERE compliance_calc IS NOT NULL
  ORDER BY request_number, task_id_key, id DESC
),

pendientes_cliente AS (
  SELECT * FROM pendientes_calc
  WHERE compliance_calc IS NOT NULL
),
ultima_cliente AS (
  SELECT DISTINCT ON (request_number, task_id_key)
         request_number, task_id_key, created_dt
  FROM pendientes_cliente
  ORDER BY request_number, task_id_key, id DESC
),
req_pendientes AS (
  SELECT DISTINCT request_number FROM ultima_cliente
),

-- excluir reembolsos del monto pendiente
req_pendientes_sin_reembolso AS (
  SELECT rp.request_number
  FROM req_pendientes rp
  JOIN expense_requests er ON er.request_number = rp.request_number
  WHERE COALESCE(er.is_reembolso, false) = false
),

-- KPI por cliente
con_cliente AS (
  SELECT
    u.request_number,
    u.task_id_key,
    u.created_dt,
    er.client_id,
    sc.cfg_dia_mes_rendition AS cfg_day_raw
  FROM ultima_cliente u
  LEFT JOIN expense_requests er ON er.request_number = u.request_number
  LEFT JOIN sap_customers sc    ON sc.id = er.client_id
),
otros AS (
  SELECT request_number, task_id_key, 1 AS en_plazo_cliente
  FROM con_cliente
  WHERE cfg_day_raw IS NULL OR cfg_day_raw = 0
),
validos AS (
  SELECT * FROM con_cliente WHERE cfg_day_raw > 0
),
calc_due AS (
  SELECT
    v.*,
    LEAST(
      v.cfg_day_raw,
      EXTRACT(DAY FROM (date_trunc('month', v.created_dt)::date + INTERVAL '1 month - 1 day'))
    )::int AS cfg_day_same_month,
    date_trunc('month', v.created_dt)::date                        AS month_start,
    (date_trunc('month', v.created_dt) + INTERVAL '1 month')::date AS next_month_start,
    (date_trunc('month', v.created_dt)::date + INTERVAL '1 month - 1 day')::date AS month_last,
    (date_trunc('month', v.created_dt) + INTERVAL '2 month - 1 day')::date       AS next_month_last
  FROM validos v
),
due_date AS (
  SELECT
    *,
    CASE
      WHEN EXTRACT(DAY FROM created_dt)::int <= cfg_day_same_month THEN
        LEAST(month_start + (cfg_day_same_month - 1) * INTERVAL '1 day', month_last)::date
      ELSE
        LEAST(next_month_start + (cfg_day_same_month - 1) * INTERVAL '1 day', next_month_last)::date
    END AS fecha_limite_cliente
  FROM calc_due
),
marcas_validos AS (
  SELECT
    request_number,
    task_id_key,
    CASE WHEN p_hoy <= fecha_limite_cliente THEN 1 ELSE 0 END AS en_plazo_cliente
  FROM due_date
),
marcas_cliente AS (
  SELECT * FROM marcas_validos
  UNION ALL
  SELECT * FROM otros
),

-- monto pendiente (no reembolso)
monto_por_request AS (
  SELECT er.request_number, COALESCE(er.amount, 0)::numeric AS monto_total
  FROM expense_requests er
  JOIN req_pendientes_sin_reembolso rpsr ON rpsr.request_number = er.request_number
),

-- reembolsos elegibles (solo si task SAP completado y is_reembolso=true y lo cerró ese usuario)
sap_cierres AS (
  SELECT
    e.request_number,
    e.usuario_asignado_id AS sap_closed_by,
    e.id,
    e.end_date
  FROM expense_request_events e
  WHERE lower(btrim(COALESCE(e.task_name,''))) = 'registro rg en sistema contable sap'
    AND e.end_date IS NOT NULL
),
sap_owner AS (
  SELECT DISTINCT ON (s.request_number)
         s.request_number,
         s.sap_closed_by
  FROM sap_cierres s
  ORDER BY s.request_number, s.id DESC
),
eligibles_reembolso AS (
  SELECT er.request_number, so.sap_closed_by
  FROM expense_requests er
  JOIN sap_owner so ON so.request_number = er.request_number
  WHERE COALESCE(er.is_reembolso, false) = true
    AND (p_usuario_id IS NULL OR so.sap_closed_by = p_usuario_id)
),
detalle_por_request AS (
  SELECT
    rc.request_number,
    SUM(COALESCE(rd.respaldo_importe, 0))::numeric AS total_detalle
  FROM rendicion_cabecera rc
  JOIN eligibles_reembolso el ON el.request_number = rc.request_number
  JOIN rendicion_detalle rd ON rd.rendicion_cabecera_id = rc.id
  WHERE rd.parent_tipo = 'informe-rendicion'
    AND rd.status = 'A'
  GROUP BY rc.request_number
),
reembolso_por_request AS (
  SELECT
    er.request_number,
    GREATEST((COALESCE(dpr.total_detalle, 0) - COALESCE(er.amount, 0))::numeric, 0) AS monto_reembolso
  FROM expense_requests er
  JOIN eligibles_reembolso el ON el.request_number = er.request_number
  LEFT JOIN detalle_por_request dpr ON dpr.request_number = er.request_number
),

-- contadores
ultima_pend AS (
  SELECT DISTINCT ON (request_number, task_id_key)
         request_number, task_id_key, compliance_calc AS compliance_norm, flow_state_norm
  FROM pendientes_calc
  WHERE compliance_calc IS NOT NULL
  ORDER BY request_number, task_id_key, id DESC
),
contadores AS (
  SELECT
    COUNT(*)                                                    AS cnt_pendientes,
    COUNT(*) FILTER (WHERE compliance_norm = 'plazo en tiempo') AS cnt_en_plazo,
    COUNT(*) FILTER (WHERE compliance_norm = 'plazo vencido')   AS cnt_vencidos,
    COUNT(*) FILTER (WHERE flow_state_norm IN ('observed'))     AS cnt_rechazados
  FROM ultima_pend
),

-- agregados
agg1 AS (
  SELECT
    COUNT(*) AS total_considerados,
    COUNT(*) FILTER (WHERE compliance_norm = 'plazo en tiempo') AS en_plazo
  FROM ultima_compliance
),
agg2 AS (
  SELECT
    COUNT(*) AS total_considerados,
    COALESCE(SUM(en_plazo_cliente), 0) AS en_plazo_cnt
  FROM marcas_cliente
),
agg3 AS (
  SELECT ROUND(COALESCE(SUM(monto_total), 0)::numeric, 2) AS monto_pendiente
  FROM monto_por_request
),
agg4 AS (
  SELECT ROUND(COALESCE(SUM(monto_reembolso), 0)::numeric, 2) AS total_reembolso
  FROM reembolso_por_request
),
agg5 AS (
  SELECT COUNT(*) AS cnt_reembolso_pendiente
  FROM reembolso_por_request
  WHERE monto_reembolso > 0
),

-- vencidos calculando días hábiles desde la fecha LPZ
vencidos AS (
  SELECT
    pc.id,
    pc.request_number,
    pc.task_name_norm,
    pc.deadline_dt_lpz AS deadline_dt,
    CASE
      WHEN pc.deadline_dt_lpz IS NULL OR p_hoy <= pc.deadline_dt_lpz THEN 0
      ELSE (
        SELECT COUNT(*)
        FROM generate_series(pc.deadline_dt_lpz + 1, p_hoy, interval '1 day') AS g(d)
        WHERE EXTRACT(DOW FROM g.d) NOT IN (0,6)
      )
    END AS dias_habiles_vencidos
  FROM pendientes_calc pc
  WHERE pc.compliance_calc = 'plazo vencido'
),
top_vencida AS (
  SELECT
    v.request_number        AS max_vencida_request_number,
    v.task_name_norm        AS max_vencida_task_name,
    v.deadline_dt           AS max_vencida_deadline,
    v.dias_habiles_vencidos AS max_vencida_dias
  FROM vencidos v
  ORDER BY v.dias_habiles_vencidos DESC, v.id DESC
  LIMIT 1
),
agg6 AS (
  SELECT COALESCE(MAX(dias_habiles_vencidos), 0) AS max_dias_vencidos
  FROM vencidos
)

SELECT
  CASE WHEN agg1.total_considerados = 0 THEN 0
       ELSE ROUND(100.0 * agg1.en_plazo::numeric / agg1.total_considerados, 2) END AS kpi_pct,
  CASE WHEN agg2.total_considerados = 0 THEN 0
       ELSE ROUND(100.0 * agg2.en_plazo_cnt::numeric / agg2.total_considerados, 2) END AS kpi_cliente_pct,
  agg3.monto_pendiente AS kpi_monto_pendiente,
  agg4.total_reembolso AS kpi_reembolso_pendiente,
  contadores.cnt_pendientes,
  contadores.cnt_en_plazo,
  contadores.cnt_vencidos,
  contadores.cnt_rechazados,
  agg5.cnt_reembolso_pendiente,
  agg6.max_dias_vencidos,
  COALESCE(tv.max_vencida_request_number, '') AS max_vencida_request_number,
  COALESCE(tv.max_vencida_task_name, '')      AS max_vencida_task_name,
  tv.max_vencida_deadline                      AS max_vencida_deadline,
  COALESCE(tv.max_vencida_dias, 0)            AS max_vencida_dias
FROM agg1
CROSS JOIN agg2
CROSS JOIN agg3
CROSS JOIN agg4
CROSS JOIN contadores
CROSS JOIN agg5
CROSS JOIN agg6
LEFT JOIN top_vencida tv ON TRUE;
$function$;
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
-- Eliminar versión nueva (5 parámetros)
DROP FUNCTION IF EXISTS public.fn_rendicion_kpi_resumen(
  integer,
  date,
  text[],
  date,
  date
);

-- Restaurar versión original (3 parámetros)
CREATE OR REPLACE FUNCTION public.fn_rendicion_kpi_resumen(
  p_usuario_id   integer DEFAULT NULL,
  p_hoy          date    DEFAULT current_date,
  p_task_names   text[]  DEFAULT NULL
)
RETURNS TABLE (
  kpi_pct numeric,
  kpi_cliente_pct numeric,
  kpi_monto_pendiente numeric,
  kpi_reembolso_pendiente numeric,
  cnt_pendientes integer,
  cnt_en_plazo integer,
  cnt_vencidos integer,
  cnt_rechazados integer,
  cnt_reembolso_pendiente integer,
  max_dias_vencidos integer,
  max_vencida_request_number text,
  max_vencida_task_name text,
  max_vencida_deadline date,
  max_vencida_dias integer
)
LANGUAGE sql
STABLE
AS $function$
WITH
tasks AS (
  SELECT lower(btrim(t)) AS task_name_norm
  FROM unnest(p_task_names) AS t
),

-- Base: forzamos la zona a America/La_Paz para que no se mueva a UTC
base AS (
  SELECT
    ere.id,
    ere.usuario_asignado_id,
    ere.request_number,
    COALESCE(ere.task_id, -1)                          AS task_id_key,
    lower(btrim(COALESCE(ere.action_event, '')))       AS action_event_norm,
    lower(btrim(COALESCE(ere.compliance_status, '')))  AS compliance_norm_persist,
    lower(btrim(COALESCE(ere.task_name, '')))          AS task_name_norm,
    lower(btrim(COALESCE(ere.flow_state, '')))         AS flow_state_norm,
    ere.end_date,
    ere.created_date::date                             AS created_dt,
    (ere.deadline_status AT TIME ZONE 'America/La_Paz')       AS deadline_ts_lpz,
    (ere.deadline_status AT TIME ZONE 'America/La_Paz')::date AS deadline_dt_lpz
  FROM expense_request_events ere
  WHERE ere.task_id IS NOT NULL
    AND (p_usuario_id IS NULL OR ere.usuario_asignado_id = p_usuario_id)
    AND (
      p_task_names IS NULL
      OR EXISTS (
        SELECT 1
        FROM tasks t
        WHERE t.task_name_norm = lower(btrim(COALESCE(ere.task_name,'')))
      )
    )
),

-- Recalcular compliance contra p_hoy usando fecha LPZ
pendientes_calc AS (
  SELECT
    b.*,
    CASE
      WHEN b.end_date IS NOT NULL OR b.action_event_norm <> '' THEN NULL
      WHEN b.deadline_dt_lpz IS NULL THEN 'plazo en tiempo'
      WHEN (b.deadline_dt_lpz < p_hoy) THEN 'plazo vencido'
      ELSE 'plazo en tiempo'
    END AS compliance_calc
  FROM base b
),

ultima_compliance AS (
  SELECT DISTINCT ON (request_number, task_id_key)
         request_number, task_id_key, compliance_calc AS compliance_norm
  FROM pendientes_calc
  WHERE compliance_calc IS NOT NULL
  ORDER BY request_number, task_id_key, id DESC
),

pendientes_cliente AS (
  SELECT * FROM pendientes_calc
  WHERE compliance_calc IS NOT NULL
),
ultima_cliente AS (
  SELECT DISTINCT ON (request_number, task_id_key)
         request_number, task_id_key, created_dt
  FROM pendientes_cliente
  ORDER BY request_number, task_id_key, id DESC
),
req_pendientes AS (
  SELECT DISTINCT request_number FROM ultima_cliente
),

-- excluir reembolsos del monto pendiente
req_pendientes_sin_reembolso AS (
  SELECT rp.request_number
  FROM req_pendientes rp
  JOIN expense_requests er ON er.request_number = rp.request_number
  WHERE COALESCE(er.is_reembolso, false) = false
),

-- KPI por cliente
con_cliente AS (
  SELECT
    u.request_number,
    u.task_id_key,
    u.created_dt,
    er.client_id,
    sc.cfg_dia_mes_rendition AS cfg_day_raw
  FROM ultima_cliente u
  LEFT JOIN expense_requests er ON er.request_number = u.request_number
  LEFT JOIN sap_customers sc    ON sc.id = er.client_id
),
otros AS (
  SELECT request_number, task_id_key, 1 AS en_plazo_cliente
  FROM con_cliente
  WHERE cfg_day_raw IS NULL OR cfg_day_raw = 0
),
validos AS (
  SELECT * FROM con_cliente WHERE cfg_day_raw > 0
),
calc_due AS (
  SELECT
    v.*,
    LEAST(
      v.cfg_day_raw,
      EXTRACT(DAY FROM (date_trunc('month', v.created_dt)::date + INTERVAL '1 month - 1 day'))
    )::int AS cfg_day_same_month,
    date_trunc('month', v.created_dt)::date                        AS month_start,
    (date_trunc('month', v.created_dt) + INTERVAL '1 month')::date AS next_month_start,
    (date_trunc('month', v.created_dt)::date + INTERVAL '1 month - 1 day')::date AS month_last,
    (date_trunc('month', v.created_dt) + INTERVAL '2 month - 1 day')::date       AS next_month_last
  FROM validos v
),
due_date AS (
  SELECT
    *,
    CASE
      WHEN EXTRACT(DAY FROM created_dt)::int <= cfg_day_same_month THEN
        LEAST(month_start + (cfg_day_same_month - 1) * INTERVAL '1 day', month_last)::date
      ELSE
        LEAST(next_month_start + (cfg_day_same_month - 1) * INTERVAL '1 day', next_month_last)::date
    END AS fecha_limite_cliente
  FROM calc_due
),
marcas_validos AS (
  SELECT
    request_number,
    task_id_key,
    CASE WHEN p_hoy <= fecha_limite_cliente THEN 1 ELSE 0 END AS en_plazo_cliente
  FROM due_date
),
marcas_cliente AS (
  SELECT * FROM marcas_validos
  UNION ALL
  SELECT * FROM otros
),

-- monto pendiente (no reembolso)
monto_por_request AS (
  SELECT er.request_number, COALESCE(er.amount, 0)::numeric AS monto_total
  FROM expense_requests er
  JOIN req_pendientes_sin_reembolso rpsr ON rpsr.request_number = er.request_number
),

-- reembolsos elegibles (solo si task SAP completado y is_reembolso=true y lo cerró ese usuario)
sap_cierres AS (
  SELECT
    e.request_number,
    e.usuario_asignado_id AS sap_closed_by,
    e.id,
    e.end_date
  FROM expense_request_events e
  WHERE lower(btrim(COALESCE(e.task_name,''))) = 'registro rg en sistema contable sap'
    AND e.end_date IS NOT NULL
),
sap_owner AS (
  SELECT DISTINCT ON (s.request_number)
         s.request_number,
         s.sap_closed_by
  FROM sap_cierres s
  ORDER BY s.request_number, s.id DESC
),
eligibles_reembolso AS (
  SELECT er.request_number, so.sap_closed_by
  FROM expense_requests er
  JOIN sap_owner so ON so.request_number = er.request_number
  WHERE COALESCE(er.is_reembolso, false) = true
    AND (p_usuario_id IS NULL OR so.sap_closed_by = p_usuario_id)
),
detalle_por_request AS (
  SELECT
    rc.request_number,
    SUM(COALESCE(rd.respaldo_importe, 0))::numeric AS total_detalle
  FROM rendicion_cabecera rc
  JOIN eligibles_reembolso el ON el.request_number = rc.request_number
  JOIN rendicion_detalle rd ON rd.rendicion_cabecera_id = rc.id
  WHERE rd.parent_tipo = 'informe-rendicion'
    AND rd.status = 'A'
  GROUP BY rc.request_number
),
reembolso_por_request AS (
  SELECT
    er.request_number,
    GREATEST((COALESCE(dpr.total_detalle, 0) - COALESCE(er.amount, 0))::numeric, 0) AS monto_reembolso
  FROM expense_requests er
  JOIN eligibles_reembolso el ON el.request_number = er.request_number
  LEFT JOIN detalle_por_request dpr ON dpr.request_number = er.request_number
),

-- contadores
ultima_pend AS (
  SELECT DISTINCT ON (request_number, task_id_key)
         request_number, task_id_key, compliance_calc AS compliance_norm, flow_state_norm
  FROM pendientes_calc
  WHERE compliance_calc IS NOT NULL
  ORDER BY request_number, task_id_key, id DESC
),
contadores AS (
  SELECT
    COUNT(*)                                                    AS cnt_pendientes,
    COUNT(*) FILTER (WHERE compliance_norm = 'plazo en tiempo') AS cnt_en_plazo,
    COUNT(*) FILTER (WHERE compliance_norm = 'plazo vencido')   AS cnt_vencidos,
    COUNT(*) FILTER (WHERE flow_state_norm IN ('observed'))     AS cnt_rechazados
  FROM ultima_pend
),

-- agregados
agg1 AS (
  SELECT
    COUNT(*) AS total_considerados,
    COUNT(*) FILTER (WHERE compliance_norm = 'plazo en tiempo') AS en_plazo
  FROM ultima_compliance
),
agg2 AS (
  SELECT
    COUNT(*) AS total_considerados,
    COALESCE(SUM(en_plazo_cliente), 0) AS en_plazo_cnt
  FROM marcas_cliente
),
agg3 AS (
  SELECT ROUND(COALESCE(SUM(monto_total), 0)::numeric, 2) AS monto_pendiente
  FROM monto_por_request
),
agg4 AS (
  SELECT ROUND(COALESCE(SUM(monto_reembolso), 0)::numeric, 2) AS total_reembolso
  FROM reembolso_por_request
),
agg5 AS (
  SELECT COUNT(*) AS cnt_reembolso_pendiente
  FROM reembolso_por_request
  WHERE monto_reembolso > 0
),

-- vencidos calculando días hábiles desde la fecha LPZ
vencidos AS (
  SELECT
    pc.id,
    pc.request_number,
    pc.task_name_norm,
    pc.deadline_dt_lpz AS deadline_dt,
    CASE
      WHEN pc.deadline_dt_lpz IS NULL OR p_hoy <= pc.deadline_dt_lpz THEN 0
      ELSE (
        SELECT COUNT(*)
        FROM generate_series(pc.deadline_dt_lpz + 1, p_hoy, interval '1 day') AS g(d)
        WHERE EXTRACT(DOW FROM g.d) NOT IN (0,6)
      )
    END AS dias_habiles_vencidos
  FROM pendientes_calc pc
  WHERE pc.compliance_calc = 'plazo vencido'
),
top_vencida AS (
  SELECT
    v.request_number        AS max_vencida_request_number,
    v.task_name_norm        AS max_vencida_task_name,
    v.deadline_dt           AS max_vencida_deadline,
    v.dias_habiles_vencidos AS max_vencida_dias
  FROM vencidos v
  ORDER BY v.dias_habiles_vencidos DESC, v.id DESC
  LIMIT 1
),
agg6 AS (
  SELECT COALESCE(MAX(dias_habiles_vencidos), 0) AS max_dias_vencidos
  FROM vencidos
)

SELECT
  CASE WHEN agg1.total_considerados = 0 THEN 0
       ELSE ROUND(100.0 * agg1.en_plazo::numeric / agg1.total_considerados, 2) END AS kpi_pct,
  CASE WHEN agg2.total_considerados = 0 THEN 0
       ELSE ROUND(100.0 * agg2.en_plazo_cnt::numeric / agg2.total_considerados, 2) END AS kpi_cliente_pct,
  agg3.monto_pendiente AS kpi_monto_pendiente,
  agg4.total_reembolso AS kpi_reembolso_pendiente,
  contadores.cnt_pendientes,
  contadores.cnt_en_plazo,
  contadores.cnt_vencidos,
  contadores.cnt_rechazados,
  agg5.cnt_reembolso_pendiente,
  agg6.max_dias_vencidos,
  COALESCE(tv.max_vencida_request_number, '') AS max_vencida_request_number,
  COALESCE(tv.max_vencida_task_name, '')      AS max_vencida_task_name,
  tv.max_vencida_deadline                      AS max_vencida_deadline,
  COALESCE(tv.max_vencida_dias, 0)            AS max_vencida_dias
FROM agg1
CROSS JOIN agg2
CROSS JOIN agg3
CROSS JOIN agg4
CROSS JOIN contadores
CROSS JOIN agg5
CROSS JOIN agg6
LEFT JOIN top_vencida tv ON TRUE;
$function$;
-- +goose StatementEnd
