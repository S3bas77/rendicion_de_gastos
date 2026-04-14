-- +goose Up
-- +goose StatementBegin
CREATE TABLE permisos (
    id SERIAL PRIMARY KEY,
    codigo       VARCHAR(255)    NOT NULL,
    nombre       VARCHAR(255)    NOT NULL,
    descripcion  VARCHAR(500),
    ruta         VARCHAR(100)    NOT NULL DEFAULT '/', 
    icono        VARCHAR(100)    NOT NULL DEFAULT 'pi pi-fw pi-id-card',
    id_padre     INTEGER,
    orden        INTEGER,
    tipo         VARCHAR(1)      NOT NULL DEFAULT 'M', -- M=Menu, A=Accion
    estado       VARCHAR(1)      NOT NULL DEFAULT 'A',-- A=Activo | I=Inactivo
    user_created VARCHAR(255)    NOT NULL,
    date_created TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_updated VARCHAR(255),
    date_updated TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- (1) Inserción de permisos de Roles y Permisos (ya existentes)…
INSERT INTO permisos (
    codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created
) VALUES
    ('adm','Administración','Listado y edición de roles','/roles','pi pi-fw pi-users',NULL,1,'M','A','system');

-- (2) Menús principales de la aplicación
INSERT INTO permisos (codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created) VALUES
    ('menu.inicio',               'Inicio',                  'Pantalla principal',              '/dashboard',           'pi pi-fw pi-home',       NULL, 1, 'M','A','system'),
    ('menu.panel-info',           'Panel de información',    'Visión general de indicadores',  '/panel-informacion',   'pi pi-fw pi-chart-line', NULL, 2, 'M','A','system'),
    ('menu.gastos',               'Gastos',                  'Gestión de gastos',               '/gastos',              'pi pi-fw pi-wallet',     NULL, 3, 'M','A','system'),
    ('menu.analisis-informes',    'Análisis e informes',     'Reportes y análisis',            '/analisis-informes',   'pi pi-fw pi-chart-bar',       NULL, 4, 'M','A','system'),
    ('menu.configuracion',        'Configuración',           'Ajustes del sistema',            '/configuracion',       'pi pi-fw pi-cog',        NULL, 5, 'M','A','system');

-- Gastos ▶ 8 submenús (con iconos PrimeIcons)
INSERT INTO permisos (codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created) VALUES
    ('gastos.solicitud-clientes',   'Fondos cliente',        'Registrar gasto reembolsable',      '/gastos/registro/gasto-cliente',    'pi pi-users',         (SELECT id FROM permisos WHERE codigo='menu.gastos'), 1, 'M','A','system'),
    ('gastos.solicitud-internos',   'Fondos internos',       'Registrar gasto no-reembolsable',    '/gastos/registro/gasto-interno',   'pi pi-briefcase',     (SELECT id FROM permisos WHERE codigo='menu.gastos'), 2,  'M','A','system'),
    ('gastos.solicitud-resumen',    'Resumen solicitudes',   'Registrar solicitud de gasto',       '/gastos/resumen-solicitudes','pi pi-list',          (SELECT id FROM permisos WHERE codigo='menu.gastos'), 3, 'M','A','system'),
    ('gastos.aprobaciones',         'Aprobaciones',          'Aprobar solicitudes de gasto',       '/gastos/aprobaciones',       'pi pi-check-square',  (SELECT id FROM permisos WHERE codigo='menu.gastos'), 4, 'M','A','system'),
    ('gastos.desembolsos',          'Desembolsos',           'Registro de desembolsos',            '/gastos/desembolsos',        'pi pi-wallet',        (SELECT id FROM permisos WHERE codigo='menu.gastos'), 5, 'M','A','system'),
    ('gastos.rendiciones',          'Rendiciones',           'Informes de rendición',              '/gastos/rendicion/informe-rendicion',  'pi pi-file',          (SELECT id FROM permisos WHERE codigo='menu.gastos'), 6, 'M','A','system'),
    ('gastos.conciliacion',         'Conciliación',          'Conciliación contable',              '/gastos/rendicion/conciliacion',       'pi pi-refresh',       (SELECT id FROM permisos WHERE codigo='menu.gastos'), 7, 'M','A','system'),
    ('gastos.liquidacion',          'Liquidación',           'Liquidar gastos',                    '/gastos/liquidacion',        'pi pi-credit-card',   (SELECT id FROM permisos WHERE codigo='menu.gastos'), 8, 'M','A','system');

-- Gastos ▶ 8 submenús (con iconos PrimeIcons)
INSERT INTO permisos (codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created) VALUES
   ('gastos.solicitud-clientes.aprobar',   'Habilita boton aprobar',      'pi pi-check-square', '',  '',    (SELECT id FROM permisos WHERE codigo='gastos.solicitud-clientes'),   1, 'A','A','system'),
    ('gastos.solicitud-internos.aprobar', 'Habilita boton aprobar',      'pi pi-check-square',  '',  '',    (SELECT id FROM permisos WHERE codigo='gastos.solicitud-internos'),   1, 'A','A','system');


-- Análisis e informes ▶ 3 submenús
INSERT INTO permisos (codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created) VALUES
   ('info.reporte-general',      'Reporte General',        'Reporte General',       '/reportes/general',      'pi pi-fw pi-chart-bar',     (SELECT id FROM permisos WHERE codigo='menu.analisis-informes'), 1, 'M','A','system'),
   ('info.solicitudes',         'Reporte de Solicitudes y Rendiciones', 'Reporte de Solicitudes',    '/reportes/solicitudes','pi pi-fw pi-chart-line',   (SELECT id FROM permisos WHERE codigo='menu.analisis-informes'), 2, 'M','A','system'),
   ('info.kpi',                 'Reporte de KPI',           'Reporte de KPI',  '/reportes/kpi',       'pi pi-fw pi-dollar',        (SELECT id FROM permisos WHERE codigo='menu.analisis-informes'), 3, 'M','A','system');

-- Configuración ▶ Seguridad ▶ Usuarios, Roles y Permisos
INSERT INTO permisos (codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created) VALUES
    ('conf.seguridad',                   'Seguridad',            'Gestión de seguridad',        '/configuracion/seguridad',          'pi pi-fw pi-shield',      (SELECT id FROM permisos WHERE codigo='menu.configuracion'), 1, 'M','A','system');
INSERT INTO permisos (codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created) VALUES
    ('conf.seguridad.usuarios',          'Usuarios',             'Gestión de usuarios',                 '/configuracion/seguridad/usuarios', 'pi pi-fw pi-user',        (SELECT id FROM permisos WHERE codigo='conf.seguridad'),     1, 'M','A','system'),
    ('conf.seguridad.roles-permisos',    'Roles y Permisos',     'Asignar/revocar permisos',            '/configuracion/seguridad/roles',    'pi pi-fw pi-shield', (SELECT id FROM permisos WHERE codigo='conf.seguridad'),     2, 'M','A','system'),
    ('conf.seguridad.grupos-roles',     'Grupo de roles',       'Asignar/revocar roles a los grupos',   '/configuracion/seguridad/grupos',    'pi pi-fw pi-users', (SELECT id FROM permisos WHERE codigo='conf.seguridad'),     2, 'M','A','system');
    -- ('conf.seguridad.permisos',         'Permisos y Menu',     'Gestion de permisos y menu',            '/configuracion/seguridad/permisos',    'pi pi-fw pi-list', (SELECT id FROM permisos WHERE codigo='conf.seguridad'),     2, 'M','A','system');

-- Configuración ▶ Maestros ▶ 11 submenús
INSERT INTO permisos (codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created) VALUES
    ('conf.maestros',            'Maestros',         'Catálogo maestro',                  '/configuracion/maestros',            'pi pi-fw pi-table',      (SELECT id FROM permisos WHERE codigo='menu.configuracion'), 2, 'M','A','system');
INSERT INTO permisos (codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created) VALUES   
    ('conf.maestros.clientes',    'Clientes',        'Gestión de clientes',              '/configuracion/maestros/clientes',    'pi pi-fw pi-users',      (SELECT id FROM permisos WHERE codigo='conf.maestros'),      1, 'M','A','system'),
    ('conf.maestros.empleados',   'Empleados',       'Gestión de empleados',             '/configuracion/maestros/empleados',   'pi pi-fw pi-id-card',    (SELECT id FROM permisos WHERE codigo='conf.maestros'),      2, 'M','A','system'),
    ('conf.maestros.proveedores', 'Proveedores SAP',     'Gestión de proveedores sap',           '/configuracion/maestros/proveedores','pi pi-fw pi-briefcase', (SELECT id FROM permisos WHERE codigo='conf.maestros'),     3, 'M','A','system'),
    -- ('conf.maestros.proyectos',   'Proyectos',       'Gestión de proyectos',             '/configuracion/maestros/proyectos',   'pi pi-fw pi-book',(SELECT id FROM permisos WHERE codigo='conf.maestros'),             5, 'M',     'A','system'),
    ('conf.maestros.unidad.negocio','Unidades de negocio',  'Gestión de unidades de negocio',   '/configuracion/maestros/unidad-negocio','pi pi-fw pi-sitemap',(SELECT id FROM permisos WHERE codigo='conf.maestros'),     6, 'M','A','system'),
    ('conf.maestros.unidad.negocio.cuentas.bancarias','Unidades de negocio Cuentas bancarias',  'Gestión de cuentas bancarias',   '/configuracion/maestros/cuentas-bancarias','pi pi-fw pi-credit-card',(SELECT id FROM permisos WHERE codigo='conf.maestros'),      7, 'M','A','system'),
    ('conf.maestros.unidad.areas',  'Áreas prácticas',  'Gestión de áreas prácticas',   '/configuracion/maestros/area',     'pi pi-fw pi-briefcase',(SELECT id FROM permisos WHERE codigo='conf.maestros'),      8, 'M','A','system'),
    ('conf.maestros.unidad.regional','Regional',        'Gestión de regiones',          '/configuracion/maestros/regional', 'pi pi-fw pi-briefcase',(SELECT id FROM permisos WHERE codigo='conf.maestros'),      9, 'M','A','system');

-- Configuración ▶ Categorización ▶ (Cuentas contables, Categoría, Subcategoría)
INSERT INTO permisos (codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created) VALUES
('conf.contabilidad',                   'Categorización',         'Categorización',                 '/configuracion/contabilidad',            'pi pi-fw pi-briefcase',(SELECT id FROM permisos WHERE codigo='menu.configuracion'), 5, 'M','A','system');
-- Hijos de Categorización
INSERT INTO permisos (codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created) VALUES
    --('conf.contabilidad.cuentas',           'Cuentas contables',    'Gestión de cuentas contables',          '/configuracion/contabilidad/cuentas',     'pi pi-fw pi-book', (SELECT id FROM permisos WHERE codigo='conf.contabilidad'), 1, 'M','A','system'),
    ('conf.contabilidad.categorias',        'Categoría de gastos',  'Gestión de categorías de gastos',       '/configuracion/contabilidad/categorias',  'pi pi-fw pi-tag',
        (SELECT id FROM permisos WHERE codigo='conf.contabilidad'), 1, 'M','A','system'),
    ('conf.contabilidad.subcategorias',     'Subcategoría de gastos','Gestión de subcategorías de gastos',   '/configuracion/contabilidad/subcategorias','pi pi-fw pi-tags',
        (SELECT id FROM permisos WHERE codigo='conf.contabilidad'), 2, 'M','A','system');


-- Configuración ▶ Parámetros Generales ▶ 4 submenús
INSERT INTO permisos (codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created) VALUES
('conf.param-gral',                'Parámetros Generales', 'Configuración global',            '/configuracion/parametros',            'pi pi-fw pi-sliders-h',   (SELECT id FROM permisos WHERE codigo='menu.configuracion'), 6, 'M','A','system');

--INSERT INTO permisos (codigo, nombre, descripcion, ruta, icono, id_padre, orden, tipo, estado, user_created) VALUES
--('conf.param-gral.cuentas',        'Cuentas Contables',    'Gestión de cuentas contables',    '/configuracion/parametros/general',    'pi pi-fw pi-book',        (SELECT id FROM permisos WHERE codigo='conf.param-gral'), 1, 'M','A','system'),

                                                                                                                 
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS permisos;
-- +goose StatementEnd
