-------------------------------------------------------------------
-- Migración: usuario (actualizada)
-------------------------------------------------------------------
-- +goose Up
-- +goose StatementBegin
CREATE TABLE usuario (
     id                  SERIAL      PRIMARY KEY,
     tipo                VARCHAR(50) NOT NULL DEFAULT 'system',
     sap_codigo_empleado VARCHAR(255),
     username            VARCHAR(255) NOT NULL UNIQUE,
     pass                VARCHAR(655) NOT NULL,
     nombre_completo     VARCHAR(255),
     correo              VARCHAR(255),
     fecha_validez       TIMESTAMPTZ    NOT NULL DEFAULT CURRENT_TIMESTAMP,
     ultimo_inicio       TIMESTAMPTZ,
     estado              VARCHAR(1)   NOT NULL DEFAULT 'A',
     user_created        VARCHAR(255) NOT NULL,
     date_created        TIMESTAMPTZ    NOT NULL DEFAULT CURRENT_TIMESTAMP,
     user_updated        VARCHAR(255),
     date_updated        TIMESTAMPTZ    NOT NULL DEFAULT CURRENT_TIMESTAMP,
     business_unit_id    INTEGER NOT NULL,
     must_change_password BOOLEAN DEFAULT TRUE
);
INSERT INTO usuario (tipo,sap_codigo_empleado,username,pass,nombre_completo,correo,fecha_validez,ultimo_inicio,estado,user_created,business_unit_id)
VALUES ('system','','admin','$2a$10$nq161ssEr0C/3sacurE2Gu7TE897duIxFsSRYIypZVGaCVjoxWM8C','Administrador','admin@company.bo','2030-01-01',CURRENT_TIMESTAMP,'A','system',1);
/*INSERT INTO public.usuario
(id, tipo, sap_codigo_empleado, username, pass, nombre_completo, correo, fecha_validez, ultimo_inicio, estado, user_created, date_created, user_updated, date_updated, business_unit_id, must_change_password)
VALUES(5, 'empleado', 'E9032202', 'saguilera', '$2a$10$nq161ssEr0C/3sacurE2Gu7TE897duIxFsSRYIypZVGaCVjoxWM8C', 'Sebastian Aguilera', 'limberth.flores@genalto.com.be', '2030-11-08 08:55:01.435', NULL, 'A', 'system', '2025-11-08 08:55:35.929', 'system', '2025-11-09 15:42:11.690', 1, false);
INSERT INTO public.usuario
(id, tipo, sap_codigo_empleado, username, pass, nombre_completo, correo, fecha_validez, ultimo_inicio, estado, user_created, date_created, user_updated, date_updated, business_unit_id, must_change_password)
VALUES(6, 'empleado', 'E3323319', 'hmarquez', '$2a$10$nq161ssEr0C/3sacurE2Gu7TE897duIxFsSRYIypZVGaCVjoxWM8C', 'MARQUEZ GUTIERREZ HUBERT PABLO', 'limberth.flores@genalto.com.ba', '2030-11-08 08:55:40.740', NULL, 'A', 'system', '2025-11-08 08:56:47.115', 'system', '2025-11-10 00:16:41.102', 1, false);
INSERT INTO public.usuario
(id, tipo, sap_codigo_empleado, username, pass, nombre_completo, correo, fecha_validez, ultimo_inicio, estado, user_created, date_created, user_updated, date_updated, business_unit_id, must_change_password)
VALUES(7, 'empleado', 'E3390066', 'jaramayo', '$2a$10$nq161ssEr0C/3sacurE2Gu7TE897duIxFsSRYIypZVGaCVjoxWM8C', 'JOSE PAUL ARAMAYO', 'limberthflores@gmail.com.te', '2030-11-08 08:57:38.632', NULL, 'A', 'system', '2025-11-08 08:58:16.422', 'system', '2025-11-09 15:34:25.824', 1, false);
INSERT INTO public.usuario
(id, tipo, sap_codigo_empleado, username, pass, nombre_completo, correo, fecha_validez, ultimo_inicio, estado, user_created, date_created, user_updated, date_updated, business_unit_id, must_change_password)
VALUES(8, 'empleado', 'E8278069', 'mrodriguez', '$2a$10$nq161ssEr0C/3sacurE2Gu7TE897duIxFsSRYIypZVGaCVjoxWM8C', 'RODRIGUEZ MAMANI MILANDIA', 'limberthflores@gmail.com.ar', '2030-11-08 08:59:03.854', NULL, 'A', 'system', '2025-11-08 08:59:33.907', 'system', '2025-11-09 23:16:51.948', 1, false);
INSERT INTO public.usuario
(id, tipo, sap_codigo_empleado, username, pass, nombre_completo, correo, fecha_validez, ultimo_inicio, estado, user_created, date_created, user_updated, date_updated, business_unit_id, must_change_password)
VALUES(9, 'empleado', 'E3360143', 'lmoreno', '$2a$10$nq161ssEr0C/3sacurE2Gu7TE897duIxFsSRYIypZVGaCVjoxWM8C', 'MORENO GUTIERREZ LUIS FERNANDO', 'limberthflores@gmail.com.sa', '2030-11-09 15:27:36.305', NULL, 'A', 'system', '2025-11-09 15:28:28.567', 'system', '2025-11-09 15:36:52.092', 1, false);
INSERT INTO public.usuario
(id, tipo, sap_codigo_empleado, username, pass, nombre_completo, correo, fecha_validez, ultimo_inicio, estado, user_created, date_created, user_updated, date_updated, business_unit_id, must_change_password)
VALUES(10, 'empleado', 'E3476187', 'tmercado', '$2a$10$nq161ssEr0C/3sacurE2Gu7TE897duIxFsSRYIypZVGaCVjoxWM8C', 'MERCADO CARRION TEDDY ALBERTO', 'limberth.flores@genalto.com.bo', '2030-11-10 00:17:53.968', NULL, 'A', 'system', '2025-11-10 00:18:33.998', NULL, '2025-11-10 00:20:08.563', 1, false);
INSERT INTO public.usuario
(id, tipo, sap_codigo_empleado, username, pass, nombre_completo, correo, fecha_validez, ultimo_inicio, estado, user_created, date_created, user_updated, date_updated, business_unit_id, must_change_password)
VALUES(3, 'empleado', 'E5846325', 'rcuellar', '$2a$10$nq161ssEr0C/3sacurE2Gu7TE897duIxFsSRYIypZVGaCVjoxWM8C', 'Rene Cuellar', 'test10@emba.com.bo.c', '2030-11-11 15:38:44.071', NULL, 'A', 'system', '2025-11-11 15:39:24.768', NULL, '2025-11-11 15:39:24.691', 1, false);

ALTER SEQUENCE public.usuario_id_seq
	START 51;
ALTER SEQUENCE public.usuario_id_seq
	RESTART 51;*/
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS usuario;
-- +goose StatementEnd
