-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS currency_type
(
	id SERIAL PRIMARY KEY,	
    curr_code varchar(10) NOT NULL,
	curr_name varchar(30) NOT NULL,
	status char(1) NOT NULL   DEFAULT 'A',
	user_created varchar(50) NULL,
	date_created TIMESTAMPTZ  NOT NULL   DEFAULT CURRENT_TIMESTAMP,
	user_updated varchar(50) NULL,
	date_updated TIMESTAMPTZ  NOT NULL   DEFAULT CURRENT_TIMESTAMP
);
INSERT INTO currency_type (curr_code, curr_name, status, user_created)
VALUES
    ('BS', 'Boliviano', 'A', 'system'),
    ('$us.', 'US Dollar', 'A', 'system'),
    ('EUR', 'Euro', 'A', 'system');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS currency_type;
-- +goose StatementEnd
