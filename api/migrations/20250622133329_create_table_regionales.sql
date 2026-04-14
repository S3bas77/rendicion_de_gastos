-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS regionales (
        id SERIAL PRIMARY KEY,
        business_unit_id integer NOT NULL,
        code varchar(50) NOT NULL,
        name varchar(100) NOT NULL,
        description varchar(255) NOT NULL,
        status char(1) NOT NULL DEFAULT 'A',
        user_created varchar(50) NULL,
        date_created TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
        user_updated varchar(50) NULL,
        date_updated TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
    );

INSERT INTO regionales (
    business_unit_id,
    code,
    name,
    description,
    status,
    user_created
) VALUES
    (1, 'CC01', 'La Paz',      'Regional de La Paz',        'A', 'system'),
    (1, 'CC02', 'Santa Cruz',  'Regional de Santa Cruz',    'A', 'system'),
    (1, 'CC03', 'Tarija',      'Regional de Tarija',        'A', 'system'),
    (1, 'CC04', 'Cochabamba',  'Regional de Cochabamba',    'A', 'system'),
    (1, 'CC05', 'Sucre',       'Regional de Sucre',         'A', 'system');
  
    
    
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS regionales;
-- +goose StatementEnd