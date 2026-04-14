-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS public.bitacora_procesos (
                                                        id SERIAL PRIMARY KEY,
                                                        metodo_ejecutado VARCHAR(150) NOT NULL,
    fecha_ejecucion TIMESTAMP DEFAULT now(),
    resultado TEXT,
    total_afectados INT DEFAULT 0,
    estado VARCHAR(20) DEFAULT 'OK', -- OK / ERROR
    error_mensaje TEXT,
    ejecutado_por VARCHAR(50) DEFAULT 'system'
    );

-- Procedimiento: insertar_clientes_como_usuarios
CREATE OR REPLACE PROCEDURE insertar_clientes_como_usuarios(
    p_grupo_id INT,
    p_validez_anios INT DEFAULT 5
)
LANGUAGE plpgsql
AS $$
DECLARE
v_insertados INT := 0;
    v_asignados INT := 0;
    v_tmp INT := 0;
    v_metodo CONSTANT VARCHAR := 'insertar_clientes_como_usuarios';
    rec RECORD;
    v_username TEXT;
BEGIN
    -- Evita ejecución concurrente
    PERFORM pg_advisory_xact_lock(1);

    -- 🔹 Inserta clientes que aún no existen como usuarios
FOR rec IN
SELECT
    sc.customer_sap_code,
    sc.contact_email,
    sc.contact_name,
    LEFT(
    regexp_replace(lower(split_part(sc.contact_email, '@', 1)), '[^a-z0-9]+', '', 'g')
    || right(md5(sc.contact_email || sc.customer_sap_code::text), 4),
    15
    ) AS base_username
FROM sap_customers sc
WHERE sc.contact_email IS NOT NULL
  AND NOT EXISTS (
    SELECT 1
    FROM public.usuario u
    WHERE u.correo = sc.contact_email
   OR u.sap_codigo_empleado = sc.customer_sap_code
    )
    LOOP
BEGIN
            v_username := rec.base_username;

            -- Evita duplicado de username
            IF EXISTS (SELECT 1 FROM public.usuario WHERE username = v_username) THEN
                v_username := LEFT(v_username || lpad(floor(random()*1000)::int::text, 3, '0'), 15);
END IF;

INSERT INTO public.usuario (
    tipo,
    sap_codigo_empleado,
    username,
    pass,
    nombre_completo,
    correo,
    fecha_validez,
    ultimo_inicio,
    estado,
    user_created,
    business_unit_id
) VALUES (
             'cliente',
             rec.customer_sap_code,
             v_username,
             '$2a$10$lqAx4Du9klEi6EyEhPHCduW0M8ONdcCmt0dd1g3PBT0zMfvXDqdMu',
             rec.contact_name,
             rec.contact_email,
             now() + make_interval(years => p_validez_anios),
             now(),
             'I',
             'system',
             1
         )
    ON CONFLICT (username) DO NOTHING;

GET DIAGNOSTICS v_tmp = ROW_COUNT;
v_insertados := v_insertados + v_tmp;

            RAISE NOTICE '🧩 Insertado OK -> % (%): %', rec.contact_email, rec.customer_sap_code, v_username;

EXCEPTION WHEN OTHERS THEN
            RAISE NOTICE '⚠️ Error con cliente % (SAP %): %', rec.contact_email, rec.customer_sap_code, SQLERRM;

INSERT INTO public.bitacora_procesos (
    metodo_ejecutado,
    estado,
    error_mensaje,
    resultado
) VALUES (
             v_metodo,
             'ERROR-FILA',
             format('Cliente %s, SAP %s: %s', rec.contact_email, rec.customer_sap_code, SQLERRM),
             'Fallo individual, continuando...'
         );
END;
END LOOP;

    -- 🔹 Asignar grupo
INSERT INTO public.usuario_grupo (
    usuario_id,
    grupo_id,
    estado,
    user_created,
    date_created,
    user_updated,
    date_updated
)
SELECT
    u.id,
    p_grupo_id,
    'A',
    'system',
    now(),
    NULL,
    now()
FROM usuario u
WHERE u.tipo = 'cliente'
  AND NOT EXISTS (
    SELECT 1 FROM usuario_grupo ug
    WHERE ug.usuario_id = u.id
      AND ug.grupo_id = p_grupo_id
);

GET DIAGNOSTICS v_tmp = ROW_COUNT;
v_asignados := v_tmp;

    -- 🔹 Log final del proceso
INSERT INTO public.bitacora_procesos (
    metodo_ejecutado,
    resultado,
    total_afectados,
    estado,
    ejecutado_por
)
VALUES (
           v_metodo,
           format('Insertados: %s, Asignados grupo %s: %s', v_insertados, p_grupo_id, v_asignados),
           v_insertados + v_asignados,
           'OK',
           'system'
       );

RAISE NOTICE '✅ Clientes insertados: %, asignados grupo %: %', v_insertados, p_grupo_id, v_asignados;
END;
$$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP PROCEDURE IF EXISTS insertar_clientes_como_usuarios;
DROP TABLE IF EXISTS public.bitacora_procesos;
-- +goose StatementEnd
