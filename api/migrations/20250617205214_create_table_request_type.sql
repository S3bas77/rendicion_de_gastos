-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS request_type
(
	id SERIAL PRIMARY KEY,	
    name varchar(100) NULL,
	description varchar(100) NULL,
	status char(1) NULL,
	user_created varchar(50) NULL,
	date_created TIMESTAMPTZ  DEFAULT CURRENT_TIMESTAMP,
	user_updated varchar(50) NULL,
	date_updated TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
INSERT INTO
    request_type (
        name,
        description,
        status,
        user_created,
        date_created,
        user_updated,
        date_updated
    )
VALUES
('Fondo a rendir','','A','system',CURRENT_TIMESTAMP,NULL,CURRENT_TIMESTAMP);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS request_type;
-- +goose StatementEnd
