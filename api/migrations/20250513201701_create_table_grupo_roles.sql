-------------------------------------------------------------------
-- Migración: grupo_roles
-------------------------------------------------------------------
-- +goose Up
-- +goose StatementBegin
CREATE TABLE grupo_roles (
    id             SERIAL      PRIMARY KEY,
    grupo_id       INTEGER     NOT NULL REFERENCES grupos(id),
    rol_id        INTEGER     NOT NULL REFERENCES roles(id),
    estado         VARCHAR(1)  NOT NULL DEFAULT 'A',-- A=Activo | I=Inactivo
    user_created   VARCHAR(255)NOT NULL,
    date_created   TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_updated   VARCHAR(255),
    date_updated   TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(grupo_id, rol_id)
);

INSERT INTO grupo_roles (grupo_id, rol_id, estado, user_created)
VALUES
  (1, 1, 'A', 'system');
INSERT INTO public.grupo_roles
(id, grupo_id, rol_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(2, 2, 2, 'A', 'system', '2025-11-07 14:11:19.277', NULL, '2025-11-07 14:11:19.434');
INSERT INTO public.grupo_roles
(id, grupo_id, rol_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(3, 3, 3, 'A', 'system', '2025-11-07 14:11:26.546', NULL, '2025-11-07 14:11:26.697');
INSERT INTO public.grupo_roles
(id, grupo_id, rol_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(4, 4, 3, 'A', 'system', '2025-11-07 14:11:30.682', NULL, '2025-11-07 14:11:30.835');
INSERT INTO public.grupo_roles
(id, grupo_id, rol_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(5, 5, 3, 'A', 'system', '2025-11-07 14:11:34.811', NULL, '2025-11-07 14:11:34.959');
INSERT INTO public.grupo_roles
(id, grupo_id, rol_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(6, 6, 4, 'A', 'system', '2025-11-07 14:11:40.036', NULL, '2025-11-07 14:11:40.183');
INSERT INTO public.grupo_roles
(id, grupo_id, rol_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(7, 7, 6, 'A', 'system', '2025-11-07 14:11:46.753', NULL, '2025-11-07 14:11:46.899');
INSERT INTO public.grupo_roles
(id, grupo_id, rol_id, estado, user_created, date_created, user_updated, date_updated)
VALUES(8, 8, 5, 'A', 'system', '2025-11-07 14:11:50.906', NULL, '2025-11-07 14:11:51.063');

ALTER SEQUENCE public.grupo_roles_id_seq
	RESTART 9;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS grupo_roles;
-- +goose StatementEnd
