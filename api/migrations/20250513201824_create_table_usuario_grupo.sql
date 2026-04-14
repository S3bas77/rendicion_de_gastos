-------------------------------------------------------------------
-- Migración: usuario_grupo
-------------------------------------------------------------------
-- +goose Up
-- +goose StatementBegin
CREATE TABLE usuario_grupo (
    id             SERIAL      PRIMARY KEY,
    usuario_id     INTEGER     NOT NULL REFERENCES usuario(id),
    grupo_id       INTEGER     NOT NULL REFERENCES grupos(id),
    estado         VARCHAR(1)  NOT NULL DEFAULT 'A',-- A=Activo | I=Inactivo
    user_created   VARCHAR(255)NOT NULL,
    date_created   TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_updated   VARCHAR(255),
    date_updated   TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(usuario_id, grupo_id)
);

INSERT INTO usuario_grupo (usuario_id, grupo_id, estado, user_created)
VALUES
  (1, 1, 'A', 'system');/*
INSERT INTO public.usuario_grupo
(id, usuario_id, grupo_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(2, 3, 4, 'A', 'system', '2025-11-11 15:55:13.556', NULL, '2025-11-11 15:55:13.379');
INSERT INTO public.usuario_grupo
(id, usuario_id, grupo_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(18, 5, 2, 'A', 'system', '2025-11-08 08:55:36.064', NULL, '2025-11-08 08:55:35.540');
INSERT INTO public.usuario_grupo
(id, usuario_id, grupo_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(19, 6, 2, 'A', 'system', '2025-11-08 08:56:47.239', NULL, '2025-11-08 08:56:46.730');
INSERT INTO public.usuario_grupo
(id, usuario_id, grupo_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(33, 9, 5, 'A', 'system', '2025-11-09 15:28:28.704', NULL, '2025-11-09 15:28:28.292');
INSERT INTO public.usuario_grupo
(id, usuario_id, grupo_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(34, 9, 2, 'A', 'system', '2025-11-09 15:28:28.705', NULL, '2025-11-09 15:28:28.298');
INSERT INTO public.usuario_grupo
(id, usuario_id, grupo_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(35, 7, 2, 'A', 'system', '2025-11-09 15:34:26.298', NULL, '2025-11-09 15:34:25.875');
INSERT INTO public.usuario_grupo
(id, usuario_id, grupo_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(36, 7, 3, 'A', 'system', '2025-11-09 15:34:26.298', NULL, '2025-11-09 15:34:25.883');
INSERT INTO public.usuario_grupo
(id, usuario_id, grupo_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(37, 8, 1, 'A', 'system', '2025-11-09 23:16:53.403', NULL, '2025-11-09 23:16:52.140');
INSERT INTO public.usuario_grupo
(id, usuario_id, grupo_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(38, 8, 6, 'A', 'system', '2025-11-09 23:16:53.403', NULL, '2025-11-09 23:16:52.148');
INSERT INTO public.usuario_grupo
(id, usuario_id, grupo_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(39, 8, 7, 'A', 'system', '2025-11-09 23:16:53.403', NULL, '2025-11-09 23:16:52.148');
INSERT INTO public.usuario_grupo
(id, usuario_id, grupo_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(40, 10, 2, 'A', 'system', '2025-11-10 00:18:34.304', NULL, '2025-11-10 00:18:32.935');*/


ALTER SEQUENCE public.usuario_grupo_id_seq
	START 51;
ALTER SEQUENCE public.usuario_grupo_id_seq
	RESTART 51;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS usuario_grupo;
-- +goose StatementEnd