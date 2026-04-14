-- +goose Up
ALTER TABLE public.rendicion_detalle
  ADD COLUMN IF NOT EXISTS cuenta_destino varchar(60) NULL,
  ADD COLUMN IF NOT EXISTS posicion_principal varchar(60) NULL;

CREATE INDEX IF NOT EXISTS idx_rendicion_detalle_cuenta_destino
  ON public.rendicion_detalle (cuenta_destino);

CREATE INDEX IF NOT EXISTS idx_rendicion_detalle_posicion_principal
  ON public.rendicion_detalle (posicion_principal);

-- +goose Down
DROP INDEX IF EXISTS public.idx_rendicion_detalle_cuenta_destino;
DROP INDEX IF EXISTS public.idx_rendicion_detalle_posicion_principal;

ALTER TABLE public.rendicion_detalle
  DROP COLUMN IF EXISTS cuenta_destino,
  DROP COLUMN IF EXISTS posicion_principal;
