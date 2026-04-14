-- +goose Up
-- +goose StatementBegin
CREATE TABLE public.expense_request_modifications (
                                                      id SERIAL PRIMARY KEY,
                                                      expense_request_id INT NOT NULL REFERENCES public.expense_requests(id) ON DELETE CASCADE,
                                                      modified_by VARCHAR(50) NOT NULL,
                                                      modified_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                                      field_modified TEXT NOT NULL,
                                                      previous_value TEXT,
                                                      new_value TEXT,
                                                      comment TEXT
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Borramos la tabla si es necesario
DROP TABLE IF EXISTS public.expense_request_modifications;
-- +goose StatementEnd
