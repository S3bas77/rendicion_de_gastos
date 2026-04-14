-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS roles_permisos (
    id             SERIAL PRIMARY KEY,
    rol_id        INTEGER NOT NULL REFERENCES roles(id),
    permiso_id     INTEGER NOT NULL REFERENCES permisos(id),
    estado         VARCHAR(1) NOT NULL DEFAULT 'A',
    user_created   VARCHAR(255) NOT NULL,
    date_created   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(rol_id, permiso_id)
);

-- Aquí asignas **todos** los permisos al rol 1
INSERT INTO roles_permisos (rol_id, permiso_id, estado, user_created)
SELECT 1, id, 'A', 'system'
FROM permisos
ON CONFLICT (rol_id, permiso_id) DO NOTHING;

INSERT INTO public.roles_permisos (rol_id,permiso_id,estado,user_created,date_created) VALUES
	 (5,4,'A','system','2025-11-07 14:09:49.486-04'),
	 (5,10,'A','system','2025-11-07 14:09:49.486-04'),
	 (4,11,'A','system','2025-11-07 14:10:17.079-04');
INSERT INTO public.roles_permisos (rol_id,permiso_id,estado,user_created,date_created) VALUES
	 (3,4,'A','system','2025-11-07 14:10:41.871-04'),
	 (3,10,'A','system','2025-11-07 14:10:41.871-04'),
	 (2,2,'A','system','2025-11-09 14:12:42.109-04'),
	 (2,3,'A','system','2025-11-09 14:12:42.109-04'),
	 (2,4,'A','system','2025-11-09 14:12:42.109-04'),
	 (2,15,'A','system','2025-11-09 14:12:42.109-04'),
	 (2,12,'A','system','2025-11-09 14:12:42.109-04'),
	 (2,7,'A','system','2025-11-09 14:12:42.109-04');
INSERT INTO public.roles_permisos (rol_id,permiso_id,estado,user_created,date_created) VALUES
	 (2,16,'A','system','2025-11-09 14:12:42.109-04'),
	 (2,8,'A','system','2025-11-09 14:12:42.109-04'),
	 (2,9,'A','system','2025-11-09 14:12:42.109-04');
INSERT INTO public.roles_permisos
(id, rol_id, permiso_id, estado, user_created, date_created)
VALUES(54, 6, 4, 'A', 'system', '2025-11-11 14:29:29.966');
INSERT INTO public.roles_permisos
(id, rol_id, permiso_id, estado, user_created, date_created)
VALUES(55, 6, 13, 'A', 'system', '2025-11-11 14:29:29.966');
INSERT INTO public.roles_permisos
(id, rol_id, permiso_id, estado, user_created, date_created)
VALUES(56, 6, 14, 'A', 'system', '2025-11-11 14:29:29.966');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS roles_permisos;
-- +goose StatementEnd
