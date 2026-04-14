-- +goose Up
-- +goose StatementBegin
CREATE TABLE public.expense_request_logs (
                                             id SERIAL PRIMARY KEY,
                                             expense_request_id INT NOT NULL REFERENCES public.expense_requests(id) ON DELETE CASCADE,
                                             event_type VARCHAR(50),
                                             message TEXT,
                                             context JSONB,
                                             created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                             created_by VARCHAR(50)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Borramos la tabla si es necesario
DROP TABLE IF EXISTS public.expense_request_logs;
-- +goose StatementEnd
