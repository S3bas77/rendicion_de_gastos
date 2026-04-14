-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS expense_request_events (
        id SERIAL PRIMARY KEY,
        request_number varchar(50) NULL,
        task_id INTEGER NULL,
        task_name VARCHAR(255) NOT NULL,
        request_status_id integer NOT NULL,
        comment text NULL,
        --user_action text NULL,
        group_id integer NOT NULL REFERENCES grupos(id) ON DELETE CASCADE,
        usuario_asignado_id integer NOT NULL  REFERENCES usuario(id) ON DELETE CASCADE,
        flow_state varchar(100) NULL,
        compliance_status varchar(150) NULL,
        deadline_status TIMESTAMPTZ NULL,
        action_event varchar(30) NULL,
        created_date TIMESTAMPTZ NOT NULL,
        start_date TIMESTAMPTZ NULL,
        end_date TIMESTAMPTZ NULL,
        plazo_dias TEXT,
        register_date_presentation_mb TIMESTAMPTZ
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS expense_request_events;

-- +goose StatementEnd