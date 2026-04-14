-- 000XXX_param_posicion_principal_options.sql
-- +goose Up

-- Grupo sugerido: RENDICION_DETALLE
-- Código sugerido: POSICION_PRINCIPAL_OPTIONS
-- Valor: lista simple separada por comas (lo más portable)
INSERT INTO public.parametros (
  grupo,
  codigo,
  descripcion,
  valor,
  tipo,
  editable,
  estado,
  user_created
)
VALUES (
  'RENDICION_DETALLE',
  'POSICION_PRINCIPAL_OPTIONS',
  'Opciones permitidas para Posición principal en rendición detalle (lista)',
  '12-Otros Ingresos Recibidos',
  'LIST',
  'NO',
  'A',
  'system'
)
ON CONFLICT (id) DO NOTHING;

-- Si quieres que sea idempotente por (grupo,codigo), usa este patrón (requiere índice único):
-- Ver bloque opcional abajo.

-- +goose Down
DELETE FROM public.parametros
WHERE grupo = 'RENDICION_DETALLE'
  AND codigo = 'POSICION_PRINCIPAL_OPTIONS';
