-- +goose Up
-- +goose StatementBegin
ALTER TABLE public.sync_proyectos
  ADD COLUMN IF NOT EXISTS estado_tm int2,
  ADD COLUMN IF NOT EXISTS descripcion_estado_tm text;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE public.sync_proyectos
  DROP COLUMN IF EXISTS descripcion_estado_tm,
  DROP COLUMN IF EXISTS estado_tm;
-- +goose StatementEnd
