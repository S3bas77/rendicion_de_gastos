-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS subareas (
    id SERIAL PRIMARY KEY,

    id_subarea_sap VARCHAR(30) NULL,
    id_subarea_tm  VARCHAR(10) NULL,
    subarea_name   VARCHAR(150) NULL,

    id_area INTEGER NOT NULL,
    estado VARCHAR(1) NOT NULL DEFAULT 'A'
        CHECK (estado IN ('A','I')),

    user_created VARCHAR(50) NOT NULL,
    date_created TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_updated VARCHAR(50),
    date_updated TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_subareas_area
        FOREIGN KEY (id_area) REFERENCES practical_areas(id),

    CONSTRAINT uq_subareas_tm UNIQUE (id_subarea_tm)
);

-- Trigger para actualizar la fecha de actualización
CREATE TRIGGER trg_subareas_date_updated
BEFORE UPDATE ON public.subareas
FOR EACH ROW
EXECUTE FUNCTION set_date_updated();


-- Inserts para poblar la tabla subareas
INSERT INTO subareas (id_area, id_subarea_sap, id_subarea_tm, subarea_name, estado, user_created)
VALUES
((SELECT id FROM practical_areas WHERE area_code = 'AR01'), 'AR01-01', '11', 'Sociedades y empresas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR01'), 'AR01-02', '12', 'Procesos AEMP', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR01'), 'AR01-03', '13', 'Reorg. Empresarial/Patrimonial', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR01'), 'AR01-04', '14', 'Cumplo Todo (AEMP)', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR01'), 'AR01-05', '15', 'Contratos comerciales', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR01'), 'AR01-06', '16', 'Informes Legales y consultas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR01'), '', '114', 'S. L. M. sin límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR01'), '', '123', 'Representación legal', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR01'), '', '125', 'Domicilio legal', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR02'), 'AR02-01', '37', 'Consultas en materia civil', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR02'), 'AR02-02', '38', 'Contratos Civiles', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR02'), '', '120', 'S.L.M. sin límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR02'), '', '128', 'Serv. Procesal civil mensual', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR04'), 'AR04-01', '1', 'Arbitraje comercial', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR04'), 'AR04-02', '2', 'Arbitraje Inversiones', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR05'), 'AR05-01', '86', 'Outsourcing integral', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR05'), 'AR05-02', '87', 'Outsourcing tesorería', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR05'), 'AR05-03', '88', 'Outsourcing Planillas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR05'), 'AR05-04', '89', 'Outsourcing Riof', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR06'), 'AR06-01', '29', 'Autorizado carta de invitacion', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR06'), 'AR06-02', '30', 'Permanencia Transitoria', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR06'), 'AR06-03', '31', 'Permanencia Temporal', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR06'), 'AR06-04', '32', 'Residencia Mercosur', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR06'), 'AR06-05', '33', 'Permanencia Indefinida', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR06'), 'AR06-06', '34', 'Carnet de Extranjero', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR06'), 'AR06-07', '35', 'Licencia de conducir', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR06'), 'AR06-08', '36', 'Otros Servicios Migratorios', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR07'), 'AR07-01', '79', 'Agronegocios', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), 'AR08-01', '17', 'Asesoria consultas laborales', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), 'AR08-02', '18', 'Proceso Judicial Laboral', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), 'AR08-03', '19', 'Desvinculaciones', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), 'AR08-04', '20', 'Reestructuración laboral', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), 'AR08-05', '21', 'Proceso Admin. Laboral', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), 'AR08-06', '22', 'Contratos laborales', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), 'AR08-07', '23', 'Consultas seguridad social', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), 'AR08-08', '24', 'Reglamento y política interna', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), 'AR08-09', '25', 'Trámites Min, de Trabajo', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), 'AR08-10', '26', 'Seguimiento fiscalizaciones', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), 'AR08-11', '27', 'Servicio legal mensual con límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), 'AR08-12', '28', 'Servicio legal mensual sin límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), '', '115', 'S. L. M. sin límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR08'), '', '126', 'Domicilio legal', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR09'), 'AR09-01', '48', 'Asesoria consultas tributarias', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR09'), 'AR09-02', '49', 'Seguimiento procesos de fiscalizaciones', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR09'), 'AR09-03', '50', 'Acompañamiento a trámites ante la Administarción Tributaria', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR09'), 'AR09-04', '51', 'Proceso tributario - impugnación', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR09'), 'AR09-05', '52', 'Servicio legal mensual con límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR09'), 'AR09-06', '53', 'Servicio legal mensual sin límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR16'), 'AR16-01', '74', 'Informes Legales y consultas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR16'), 'AR16-02', '75', 'Contratos bancarios y financieros', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR18'), 'AR18-01', '78', 'DERECHO ADUANERO & COMERCIO INTERNACIONAL', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR19'), 'AR19-01', '80', 'COMPLIANCE', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR20'), 'AR20-01', '61', 'Consultas en materia de contratación pública', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR20'), 'AR20-02', '62', 'Recursos administrativos', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR20'), 'AR20-03', '63', 'Asesoria ejecución de contrato', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR20'), 'AR20-04', '64', 'Asesoria en licitaciones', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR20'), 'AR20-05', '65', 'Trámites contratación pública', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR20'), '', '113', 'S. L. M. sin límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR20'), '', '122', 'Representación legal', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR21'), 'AR21-01', '66', 'Consultas en materia derecho administrativo', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR21'), 'AR21-02', '67', 'Seguimiento procesos', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR21'), 'AR21-03', '68', 'Trámites administrativos', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR22'), 'AR22-01', '81', 'DERECHO CONSTITUCIONAL', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR23'), 'AR23-01', '82', 'DERECHO DE LA COMPETENCIA', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR24'), 'AR24-01', '59', 'Consultas en materia derecho inmobiliario', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR24'), 'AR24-02', '60', 'Trámites inmobiliarios', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR25'), 'AR25-01', '54', 'Asesoria consultas Energía y recursos naturales', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR25'), 'AR25-02', '55', 'Seguimiento procesos de fiscalizaciones', 'A','migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR25'), 'AR25-03', '56', 'Procesos en materia de energía y recursos naturales', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR25'), 'AR25-04', '57', 'Servicio legal mensual con límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR25'), 'AR25-05', '58', 'Servicio legal mensual sin límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR26'), 'AR26-01', '83', 'Consultas FINTECH Y NUEVAS TECNOLOGÍAS', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR27'), 'AR27-01', '39', 'Proceso Ordinario', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR27'), 'AR27-02', '40', 'Acciones constitucionales', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR27'), 'AR27-03', '41', 'Informes Legales y consultas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR27'), 'AR27-04', '42', 'Proceso Ejecutivo y Coactivo', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR27'), 'AR27-05', '43', 'Serv. procesal civil mensual', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR27'), '', '121', 'S. L. M. sin límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR28'), 'AR28-01', '76', 'M&A', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR29'), 'AR29-01', '72', 'Informes Legales y consultas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR29'), 'AR29-02', '73', 'Procesos Penales', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-01', '93', 'Agotamiento', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-02', '94', 'Inscripción', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-03', '95', 'Tenencia', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-04', '96', 'Aprobación', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-05', '97', 'Cambios', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-06', '98', 'Cancelación', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-07', '99', 'Certificado', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-08', '100', 'Homologación', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-09', '101', 'Renovación', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-10', '102', 'Modificación', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-11', '103', 'Trámites administrativos', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-12', '104', 'Reclamos y Recursos admin.', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-13', '105', 'Reinscripción', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-14', '106', 'Informes Legales y consultas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), 'AR31-15', '107', 'Revisión', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR31'), '', '117', 'S. L. M. sin límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR32'), 'AR32-01', '44', 'Reaseguradores y corredores extranjeros', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR32'), 'AR32-02', '45', 'Informes Legales y consultas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR32'), 'AR32-03', '46', 'Servicio legal mensual con límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR32'), 'AR32-04', '47', 'Servicio legal mensual sin límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR33'), 'AR33-01', '3', 'Representación Legal', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR33'), 'AR33-02', '4', 'Domicilio Legal', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR33'), 'AR33-03', '5', 'Síndico', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR33'), 'AR33-04', '6', 'Director', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR33'), 'AR33-05', '7', 'Mantenimiento de sociedad', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR33'), 'AR33-06', '8', 'Custodia de pagarés', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR33'), 'AR33-07', '9', 'Servicio legal mensual con límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR33'), 'AR33-08', '10', 'Servicio legal mensual sin límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR33'), 'AR33-08', '119', 'Servicio legal mensual sin límites de horas', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR34'), 'AR34-01', '84', 'STARTUPS Y CAPITAL DE RIESGO', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR35'), 'AR35-01', '77', 'TELECOMUNICACIONES', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR36'), 'AR36-01', '85', 'PROP. INTELECTUAL E INDUSTRIAL', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR37'), 'AR37-01', '69', 'Asesoria consultas Derecho Ambiental', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR37'), 'AR37-02', '70', 'Seguimiento procesos de fiscalizaciones', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR37'), 'AR37-03', '71', 'Procesos en materia de Derecho Ambiental', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR38'), 'AR38-01', '90', 'Busqueda de personal', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR38'), 'AR38-02', '91', 'Estudio Precio Transferencia', 'A', 'migration'),
((SELECT id FROM practical_areas WHERE area_code = 'AR38'), 'AR38-03', '92', 'Otros Servicios de Consultoría', 'A', 'migration');


-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd