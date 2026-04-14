-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS practical_areas
(
	id SERIAL PRIMARY KEY,
	business_unit_id integer NOT NULL,
	area_code varchar(50) NULL,
	area_name varchar(50) NULL,
	service_id integer NULL,
	status char(1) NOT NULL   DEFAULT 'A',
	user_created varchar(50) NULL,
	date_created TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
	user_updated varchar(50) NULL,
	date_updated TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
INSERT INTO public.practical_areas (
    business_unit_id,
    area_code,
    area_name,
    service_id,
    status,
    user_created
)
VALUES
(1, 'AR01', 'Corporativo / Der. Comercial',              NULL, 'A', 'seed'),
(1, 'AR02', 'Der. Civil',                                 NULL, 'A', 'seed'),
(1, 'AR03', 'Der. Penal',                                 NULL, 'A', 'seed'),
(1, 'AR04', 'Arbitraje',                                  NULL, 'A', 'seed'),
(1, 'AR05', 'Outsourcing',                                NULL, 'A', 'seed'),
(1, 'AR06', 'Der. Migratorio',                            NULL, 'A', 'seed'),
(1, 'AR07', 'Agronegocios',                               NULL, 'A', 'seed'),
(1, 'AR08', 'Der. Laboral y Seg. Soc.',                   NULL, 'A', 'seed'),
(1, 'AR09', 'Der. Tributario & Plan. Fiscal',             NULL, 'A', 'seed'),
(1, 'AR10', 'Regulatorio',                                NULL, 'A', 'seed'),
(1, 'AR11', 'Servicios marcarios PI',                     NULL, 'A', 'seed'),
(1, 'AR12', 'Recursos Humanos',                           NULL, 'A', 'seed'),
(1, 'AR13', 'Marketing',                                  NULL, 'A', 'seed'),
(1, 'AR14', 'Administrativo',                             NULL, 'A', 'seed'),
(1, 'AR15', 'Back Office',                                NULL, 'A', 'seed'),
(1, 'AR16', 'Banca & Finanzas',                           NULL, 'A', 'seed'),
(1, 'AR17', 'Der. Comercial',                             NULL, 'A', 'seed'),
(1, 'AR18', 'Der. Aduanero & Comercio Int.',              NULL, 'A', 'seed'),
(1, 'AR19', 'Compliance',                                 NULL, 'A', 'seed'),
(1, 'AR20', 'Contratación Pública',                       NULL, 'A', 'seed'),
(1, 'AR21', 'Der. Administrativo',                        NULL, 'A', 'seed'),
(1, 'AR22', 'Der. Constitucional',                        NULL, 'A', 'seed'),
(1, 'AR23', 'Der. de la Competencia',                     NULL, 'A', 'seed'),
(1, 'AR24', 'Der. Inmobiliario',                          NULL, 'A', 'seed'),
(1, 'AR25', 'Energía y Recursos Naturales',               NULL, 'A', 'seed'),
(1, 'AR26', 'Fintech & Nuevas Tecnologías',               NULL, 'A', 'seed'),
(1, 'AR27', 'Litigios',                                   NULL, 'A', 'seed'),
(1, 'AR28', 'M&A',                                        NULL, 'A', 'seed'),
(1, 'AR29', 'Penal & Económico',                          NULL, 'A', 'seed'),
(1, 'AR30', 'Procesal Civil',                             NULL, 'A', 'seed'),
(1, 'AR31', 'Registros Sanitarios-Regul.',                NULL, 'A', 'seed'),
(1, 'AR32', 'Seguros y Reaseguros',                       NULL, 'A', 'seed'),
(1, 'AR33', 'Servicios Legales Mensuales',                NULL, 'A', 'seed'),
(1, 'AR34', 'Startups y Capital de Riesgo',               NULL, 'A', 'seed'),
(1, 'AR35', 'Telecomunicaciones',                         NULL, 'A', 'seed'),
(1, 'AR36', 'Prop. Intelectual e Ind.',                   NULL, 'A', 'seed'),
(1, 'AR37', 'Der. Ambiental',                             NULL, 'A', 'seed'),
(1, 'AR38', 'MBN CONSULTORIA',                            NULL, 'A', 'seed'),
(1, 'EM01', '',                                            NULL, 'A', 'seed'),
(1, 'EM02', '',                                            NULL, 'A', 'seed'),
(1, 'EM03', '',                                            NULL, 'A', 'seed'),
(1, 'NREG', '',                                            NULL, 'A', 'seed');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS practical_areas;
-- +goose StatementEnd
