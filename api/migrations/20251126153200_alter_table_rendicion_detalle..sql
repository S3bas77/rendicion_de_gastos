-- +goose Up
-- +goose StatementBegin
ALTER TABLE rendicion_detalle ADD code_project varchar(50) NULL;
ALTER TABLE rendicion_detalle ALTER COLUMN code_project SET STORAGE EXTENDED;

ALTER TABLE rendicion_detalle ADD code_region varchar(10) NULL;
ALTER TABLE rendicion_detalle ALTER COLUMN code_region SET STORAGE EXTENDED;

ALTER TABLE rendicion_detalle ADD code_area varchar(10) NULL;
ALTER TABLE rendicion_detalle ALTER COLUMN code_area SET STORAGE EXTENDED;

ALTER TABLE rendicion_detalle ADD code_center_cost varchar(60) NULL;
ALTER TABLE rendicion_detalle ALTER COLUMN code_center_cost SET STORAGE EXTENDED;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
