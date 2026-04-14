-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS priority
(
	id SERIAL PRIMARY KEY,
	level varchar(30) NULL
);
INSERT INTO priority (level)
VALUES
    ('Baja'),
    ('Media'),
    ('Alta');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS priority;

-- +goose StatementEnd
