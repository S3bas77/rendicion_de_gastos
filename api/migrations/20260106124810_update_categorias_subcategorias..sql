-- +goose Up
-- +goose StatementBegin
TRUNCATE TABLE gasto_categoria RESTART IDENTITY CASCADE;

INSERT INTO gasto_categoria (
    name,
    status,
    user_created,
    date_created,
    user_updated,
    date_updated
) VALUES
    ('Activos',                             'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Legal - Costo Abogados',              'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Legal - Costo Material Directo',      'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Legal - Otros costos Directos',       'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Outsourcing - Costo Abogados',        'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Outsourcing - Costo Material Directo','A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Outsourcing - Otros costos Directos', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Regulatorios - Costo Abogados',       'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Regulatorio - Costo Material Directo','A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Regulatorios - Otros costos Directos','A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Gastos Laborales',                    'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Servicios Externos',                  'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Gastos Administrativos',              'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Otros Gastos Administrativos',        'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    ('Gastos de Marketing',                 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP);

ALTER TABLE gasto_subcategoria
DROP CONSTRAINT gasto_subcategoria_cuenta_contable_id_fkey,
DROP COLUMN cuenta_contable_id;

INSERT INTO gasto_subcategoria (
    gasto_categoria_id,
    name,
    cuenta_contable_nro,
    status,
    user_created,
    date_created,
    user_updated,
    date_updated
) VALUES
    -- Activos (1,1)
    (1, 'EMBA SRL - Bmsc MN Nro. 4010900602',               '111400001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'EMBA SRL - Bisa MN 6353170013',                    '111400002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'EMBA SRL - Bu Caja Ahorro 144066210',              '111400003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'EMBA SRL - Bcp MN 2015088316362',                  '111400004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'EMBA SRL - Bec MN - 1041347007',                   '111400005', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'EMBA SRL - Bnb MN 100-0323590',                    '111400006', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'MB-LITIGIOS - Bisa MN 564737-001-4',               '111400002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'MB REGUL - Bcp MN 201-5085069-3-64',               '111400001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'MB SC - Bnb MN -1000244135',                       '111400001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'MB SC - Bcp MN - 701-5043362-3-87',                '111400002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'MB NEG - Bcp 2015044370364',                       '111400004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'Gastos a Cuenta de Clientes  MN',                  '112100003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'Obras en Curso',                                   '122200002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'Muebles y Enseres',                                '122300001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'Vehiculos',                                        '122400001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'Equipos de Oficina',                               '122500001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'Equipos de Computacion',                           '122600001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'Activo Intangible',                                '123100001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (1, 'Gastos de Remodelacion Diferidos -  La Paz',       '123300001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Legal - Costo Abogados (2,2)
    (2, 'Honorarios profesionales - Consultoria',           '51110-012', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (2, 'Pasantias',                                        '51110-013', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Legal - Costo Material Directo (3,3)
    (3, 'Fotocopias, valorados y papeleria',                '51210-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (3, 'Otros materiales',                                 '51210-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Legal - Otros costos Directos (4,4)
    (4, 'Honorarios profesionales',                         '51310-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (4, 'Costo tramites clientes',                          '51310-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (4, 'Otros servicios externos',                         '51310-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (4, 'Viajes y transporte',                              '51310-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (4, 'Tramites migratorios',                             '51310-005', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (4, 'Otros costos directos',                            '51310-006', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (4, 'Transporte y movilidad',                           '51310-007', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Outsourcing - Costo Abogados (5,5)
    (5, 'Honorarios profesionales - Consultoria',           '51120-012', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (5, 'Pasantias',                                        '51120-013', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Outsourcing - Costo Material Directo (6,6)
    (6, 'Fotocopias, valorados y papeleria',                '51220-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (6, 'Otros materiales',                                 '51220-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Outsourcing - Otros costos Directos (7,7)
    (7, 'Honorarios profesionales',                         '51320-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (7, 'Costo tramites clientes',                          '51320-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (7, 'Otros servicios externos',                         '51320-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (7, 'Viajes y transporte',                              '51320-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (7, 'Tramites migratorios',                             '51320-005', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (7, 'Otros costos directos',                            '51320-006', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (7, 'Transporte y Movilidad',                           '51320-007', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Regulatorios - Costo Abogados (8,8)
    (8, 'Honorarios profesionales - Consultoria',           '51130-012', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (8, 'Pasantias',                                        '51130-013', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Regulatorio - Costo Material Directo (9,9)
    (9, 'Fotocopias, valorados y papeleria',                '51230-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (9, 'Otros materiales',                                 '51230-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Regulatorios - Otros costos Directos (10,10)
    (10, 'Honorarios profesionales',                       '51330-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (10, 'Costo tramites clientes',                        '51330-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (10, 'Otros servicios externos',                       '51330-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (10, 'Viajes y transporte',                            '51330-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (10, 'Tramites migratorios',                           '51330-005', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (10, 'Otros costos directos',                          '51330-006', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (10, 'Transporte y Movilidad',                         '51330-007', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Gastos Laborales (11,11)
    (11, 'Honorarios profesionales',                       '61150-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (11, 'Pasantias',                                      '61150-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (11, 'Capacitacion',                                   '61160-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (11, 'Eventos relaciondos al personal',                '61160-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (11, 'Publicaciones Requerimiento de Personal',        '61160-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (11, 'Otros gastos de personal',                       '61160-005', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Servicios Externos (12,12)
    (12, 'Trámites Legales',                               '61150-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (12, 'Otros servicios externos',                       '61150-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Gastos Administrativos (13,13)
    (13, 'Internet',                                       '61210-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Telefonía Local',                                '61210-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Telefonía Internacional',                        '61210-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Courier',                                        '61210-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Alquileres oficinas y parqueos',                 '61230-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Expensas y otros',                               '61230-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Almacenaje',                                     '61230-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Mantenimiento Oficinas',                         '61230-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Mantenimiento Equipos',                          '61230-005', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Refacciones y Reparaciones',                     '61230-006', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Mantenimiento Vehiculos',                        '61230-007', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Mantenimiento Software',                         '61230-008', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Material de Escritorio y Oficina',               '61410-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Papeleria en General',                           '61410-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Tonner, Tintas, Cintas y Suministros Impresoras','61410-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Tonner y Suministros Fotocopiadora',             '61410-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Fotocopias Formularios e Impresiones',           '61410-005', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Transporte y Gasolina',                          '61420-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Material de Limpieza',                           '61420-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Insumos de cafeteria',                           '61420-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Otros Suministros e Insumos',                    '61420-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Transporte Aereo',                               '61610-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Transporte Terrestre',                           '61610-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Hoteles y Hospedajes',                           '61610-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (13, 'Gastos de Alimentacion',                         '61610-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Otros Gastos Administrativos (14,14)
    (14, 'Seguros',                                        '61710-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (14, 'Comisiones bancarias',                           '61720-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (14, 'Otros gastos administrativos',                   '61720-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (14, 'Sistemas, Plataformas y licencias',              '61720-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),

    -- Gastos de Marketing (15,15)
    (15, 'Publicaciones en redes sociales',                '61510-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Publicidad en medios de prensa / material impreso','61510-002','A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Proveedores de imagen',                          '61510-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Presentes clientes',                             '61510-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Auspicios nacionales',                           '61510-005', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Eventos Nacionales',                             '61520-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Membresia Internacional',                        '61520-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Membresia Nacional',                             '61520-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Networks Internacionales',                       '61520-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Networks Nacionales',                            '61520-005', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Rankings Internacionales',                       '61520-006', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'MB Woman',                                       '61520-007', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Transporte Aereo',                               '61530-001', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Transporte Terrestre',                           '61530-002', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Hoteles y Hospedajes',                           '61530-003', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP),
    (15, 'Gastos de Alimentacion',                         '61530-004', 'A', 'admin', CURRENT_TIMESTAMP, 'admin', CURRENT_TIMESTAMP);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
