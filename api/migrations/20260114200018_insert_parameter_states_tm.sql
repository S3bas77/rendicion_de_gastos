-- +goose Up
-- +goose StatementBegin
INSERT INTO parametros
  (grupo, codigo, descripcion, valor, tipo, editable, estado, user_created)
VALUES
('SYNC', 'tm_project_states', 'Estados TM permitidos para sincronización de proyectos', 'active,billed,approved', 'string', 'true', 'A', 'admin');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM parametros
WHERE grupo = 'SYNC'
  AND codigo = 'tm_project_states';
-- +goose StatementEnd
