-- +goose Up
-- +goose StatementBegin

INSERT INTO parametros(grupo, codigo, descripcion, valor, tipo, editable, estado, user_created)
	VALUES ('BUSINESS_ID_PROJECT','business_id_project','ID de unidades de negocio que manejan proyectos','2,6,8','string','true','A','admin')
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
