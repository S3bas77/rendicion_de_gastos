-- +goose Up
-- +goose StatementBegin
CREATE TABLE
  IF NOT EXISTS estados_solicitudes (
    id SERIAL PRIMARY KEY,
    orden VARCHAR(30) NOT NULL,
    descripcion VARCHAR(255) NOT NULL,
    next VARCHAR(30) NOT NULL,
    status char(1) NOT NULL DEFAULT 'A',
    user_created VARCHAR(255) NOT NULL,
    date_created TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_updated VARCHAR(255),
    date_updated TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (orden, descripcion)
  );

INSERT INTO
  estados_solicitudes (orden, descripcion,next, status, user_created)
VALUES
  ('EDITING',               'En edición',           'REQUEST', 'A', 'system'),
  ('REQUEST',               'Solicitud',            'PENDING_APPROVAL', 'A', 'system'),
  ('PENDING_APPROVAL',      'Pendiente aprobación', 'PROCESSING_PAY','A', 'system'),
  ('PROCESSING_PAY',        'En proceso de pago',   'PENDING_REPORT','A', 'system'),
  ('PENDING_REPORT',        'Pendiente de rendir',  'REVIEW_REPORT', 'A', 'system'),
  ('REVIEW_REPORT',         'Rendición en revisión','PENDING_REIMBURSEMENT', 'A', 'system'),
  ('PENDING_REIMBURSEMENT', 'Pendiente reembolso',  'COMPLETED', 'A', 'system'),
  ('COMPLETED',             'Completado',           'COMPLETED', 'A', 'system'),
  ('REJECT',                'Rechazada',            'REJECT','A', 'system'),
  ('CANCEL',                'Cancelado',            'CANCEL', 'A', 'system');

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS estados_solicitudes;

-- +goose StatementEnd