-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS public.sync_proyectos (
    id                int4 NULL,
    -- Clave primaria (SAP)
    pk_redis          text PRIMARY KEY, 

    -- Campos generales y SAP
    code text,
    name text,
    valid_from TIMESTAMPTZ,
    valid_to TIMESTAMPTZ,
    active text,
    u_reembol text,
    u_factur text,
    u_moneda_tarifa text,
    u_tar_plana REAL,
    u_idioma text,
    u_y text,
    u_monto_fijo REAL,
    u_comentarios TEXT,
    u_estado SMALLINT,
    u_clien_code text,
    u_clien_nom text,
    u_forma_cobro text,
    u_fecha_creacion_p TIMESTAMPTZ,
    u_area_proyecto text,
    u_abogado_encargado text,
    u_tarifa REAL,
    u_horas_retainer REAL,
    u_regional text,
    u_embaidtm text,
    u_gasto_reembolsable text,
    u_incluye_iva text,
    u_moneda_proyecto text,
    u_soc_responsable text,
    u_tipo_honorario text,
    u_cod_anterior INTEGER,
    u_sucursal text,

    -- Campos TM
    id_tm text,
    display_name text,
    primary_external_code text,

    	-- Nuevos campos: responsible
	responsible_id int4,
	responsible_email text,
	responsible_fullname text,

	-- Nuevos campos: practiceArea
	practice_area_id int4,
	practice_area_code text,
	practice_area_name text,

    -- Meta
    id_business_units INTEGER,
    sync_updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    --Emisor
    issuer           text
);

CREATE INDEX IF NOT EXISTS idx_sync_u_embaidtm ON public.sync_proyectos(u_embaidtm);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_sync_u_embaidtm;
DROP TABLE IF EXISTS public.sync_proyectos;
-- +goose StatementEnd
