-- +goose Up
-- SQL en 'Up' se ejecuta al aplicar la migración

-- +goose StatementBegin
ALTER TABLE usuario
ADD COLUMN user_code_sap VARCHAR(50) NOT NULL DEFAULT '';  -- Ajusta el tipo de dato y restricciones según lo que necesites
-- +goose StatementEnd

-- +goose Down
-- SQL en 'Down' se ejecuta al revertir la migración

-- +goose StatementBegin
ALTER TABLE usuario
DROP COLUMN user_code_sap;
-- +goose StatementEnd
