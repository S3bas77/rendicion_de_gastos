-- +goose Up
-- +goose StatementBegin

-- 0) Quita la vista si existe (evita conflictos de tipos)
DROP VIEW IF EXISTS vw_expense_aprobacion_resumen_tipo_kpi_global;

-- 1) Función con el NOMBRE solicitado
-- DROP FUNCTION public.fn_expense_resumen_tipo_kpi_global(int4, _text);

-- DROP FUNCTION public.fn_expense_resumen_tipo_kpi_global(int4, _text);

CREATE OR REPLACE FUNCTION public.fn_expense_resumen_tipo_kpi_global(
    p_usuario_id   integer DEFAULT NULL::integer,
    p_flow_states  text[]  DEFAULT ARRAY[
        'Revision y aprobacion Direccion'::text,
        'Revision y Aprobacion - Ant Corp'::text
    ]
)
RETURNS TABLE(
    usuario_asignado_id          integer,
    expense_type                 character varying,
    pendientes                   integer,
    en_plazo                     integer,
    vencidos                     integer,
    rechazadas                   integer,
    cumplimiento_aprobacion_pct  numeric
)
LANGUAGE sql
STABLE
AS
$function$
WITH states AS (
    -- Normaliza los estados entrantes (uno por fila)
    SELECT DISTINCT
           regexp_replace(
               translate(s, chr(160)||chr(8239)||chr(8199)||chr(8201), '    '),
               '\s+',' ','g'
           ) AS state_norm
    FROM unnest(p_flow_states) AS u(s)
),
base AS (
    SELECT
        ere.usuario_asignado_id,
        ere.request_number,
        COALESCE(ere.action_event,'')      AS action_event,
        COALESCE(ere.compliance_status,'') AS compliance_status,
        ere.end_date,
        -- Normaliza task_name (NBSP/espacios finos → espacio simple)
        regexp_replace(
          translate(COALESCE(ere.task_name,''), chr(160)||chr(8239)||chr(8199)||chr(8201), '    '),
          '\s+',' ','g'
        ) AS flow_state_norm,
        er.expense_type
    FROM expense_request_events ere
    JOIN expense_requests er
      ON er.request_number = ere.request_number
    WHERE ere.task_id > 0
      AND er.expense_type IN ('NoReembolsable','Reembolsable')
      AND (p_usuario_id IS NULL OR ere.usuario_asignado_id = p_usuario_id)
),

-- === Clasificación por solicitud y TIPO (para panel por tipo) ===
por_solicitud_tipo AS (
    SELECT
        b.usuario_asignado_id,
        b.expense_type,
        b.request_number,

        -- PENDIENTE (set madre)
        BOOL_OR(
          b.end_date IS NULL
          AND b.flow_state_norm IN (SELECT state_norm FROM states)
        ) AS has_pendiente,

        -- EN PLAZO (subset de pendiente)
        BOOL_OR(
          b.end_date IS NULL
          AND b.action_event = ''
          AND b.compliance_status = 'Plazo en tiempo'
          AND b.flow_state_norm IN (SELECT state_norm FROM states)
        ) AS has_en_plazo_pend,

        -- VENCIDA (subset de pendiente)
        BOOL_OR(
          b.end_date IS NULL
          AND b.compliance_status <> 'Plazo en tiempo'
          AND b.flow_state_norm IN (SELECT state_norm FROM states)
        ) AS has_vencida_pend,

        -- RECHAZADA
        BOOL_OR(
          b.action_event = 'observed'
          AND b.flow_state_norm IN (SELECT state_norm FROM states)
        ) AS has_rechazada
    FROM base b
    GROUP BY b.usuario_asignado_id, b.expense_type, b.request_number
),

conteos_tipo AS (
    SELECT
        usuario_asignado_id,
        expense_type,
        COUNT(*) FILTER (WHERE has_pendiente)      AS pendientes,
        COUNT(*) FILTER (WHERE has_en_plazo_pend)  AS en_plazo,
        COUNT(*) FILTER (WHERE has_vencida_pend)   AS vencidos,
        COUNT(*) FILTER (WHERE has_rechazada)      AS rechazadas
    FROM por_solicitud_tipo
    GROUP BY usuario_asignado_id, expense_type
),

-- === Clasificación GLOBAL (para KPI de % cumplimiento de aprobaciones) ===
por_solicitud_global AS (
    SELECT
        b.usuario_asignado_id,
        b.request_number,
        BOOL_OR(
          b.action_event='completed'
          AND b.compliance_status='Plazo en tiempo'
          AND b.flow_state_norm IN (SELECT state_norm FROM states)
        ) AS has_completed_en_plazo,
        BOOL_OR(
          b.action_event='completed'
          AND b.compliance_status<>'Plazo en tiempo'
          AND b.flow_state_norm IN (SELECT state_norm FROM states)
        ) AS has_completed_fuera_plazo
    FROM base b
    GROUP BY b.usuario_asignado_id, b.request_number
),

kpi_global AS (
    SELECT
        usuario_asignado_id,
        COUNT(*) FILTER (WHERE has_completed_en_plazo OR has_completed_fuera_plazo) AS aprobadas_totales,
        COUNT(*) FILTER (WHERE has_completed_en_plazo)                               AS aprobadas_en_plazo
    FROM por_solicitud_global
    GROUP BY usuario_asignado_id
),

-- Mezcla conteos con info de aprobadas, por usuario y tipo
detalle AS (
    SELECT
        t.usuario_asignado_id,
        t.expense_type::varchar(20) AS expense_type,
        t.pendientes,
        t.en_plazo,
        t.vencidos,
        t.rechazadas,
        COALESCE(g.aprobadas_totales, 0)    AS aprobadas_totales,
        COALESCE(g.aprobadas_en_plazo, 0)   AS aprobadas_en_plazo
    FROM conteos_tipo t
    LEFT JOIN kpi_global g USING (usuario_asignado_id)
)

-- Si p_usuario_id NO es NULL => se agrupa por ese usuario (comportamiento normal)
-- Si p_usuario_id ES NULL => se agrega todo y se devuelve 1 fila por expense_type
SELECT
    CASE
        WHEN p_usuario_id IS NULL THEN NULL
        ELSE usuario_asignado_id
    END AS usuario_asignado_id,
    expense_type,
    SUM(pendientes) AS pendientes,
    SUM(en_plazo)   AS en_plazo,
    SUM(vencidos)   AS vencidos,
    SUM(rechazadas) AS rechazadas,
    CASE
        WHEN SUM(aprobadas_totales) = 0 THEN 0
        ELSE ROUND(100.0 * SUM(aprobadas_en_plazo)::numeric / NULLIF(SUM(aprobadas_totales),0), 2)
    END AS cumplimiento_aprobacion_pct
FROM detalle
GROUP BY
    CASE
        WHEN p_usuario_id IS NULL THEN NULL
        ELSE usuario_asignado_id
    END,
    expense_type
ORDER BY 1, 2;
$function$;


-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP VIEW IF EXISTS vw_expense_aprobacion_resumen_tipo_kpi_global;
DROP FUNCTION IF EXISTS fn_expense_resumen_tipo_kpi_global(int, text[]);
-- +goose StatementEnd
