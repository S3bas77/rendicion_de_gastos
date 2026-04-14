-- +goose Up
-- +goose StatementBegin
ALTER TABLE sync_proyectos
    ADD COLUMN id_subarea_tm VARCHAR(10),
    ADD COLUMN subarea_description  VARCHAR(100);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
