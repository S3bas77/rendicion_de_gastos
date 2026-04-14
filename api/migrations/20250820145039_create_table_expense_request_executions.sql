-- +goose Up
-- +goose StatementBegin
CREATE TABLE public.expense_request_executions (
                                                   id SERIAL PRIMARY KEY,
                                                   expense_request_id INT NOT NULL REFERENCES public.expense_requests(id) ON DELETE CASCADE,
                                                   scheduled_at TIMESTAMP,
                                                   executed_at TIMESTAMP,
                                                   execution_type VARCHAR(20) DEFAULT 'manual', -- manual | programada
                                                   execution_status VARCHAR(30) DEFAULT 'pendiente', -- pendiente | en_proceso | exitoso | error
                                                   attempt_number INT DEFAULT 1,
                                                   response_sap TEXT,
                                                   transaction_code_sap VARCHAR(100),
                                                   registered BOOLEAN DEFAULT false,
                                                   created_by VARCHAR(50),
                                                   created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                                   updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);




CREATE INDEX idx_execution_type ON public.expense_request_executions (execution_type);
CREATE INDEX idx_scheduled_at ON public.expense_request_executions (scheduled_at);
CREATE INDEX idx_executed_at ON public.expense_request_executions (executed_at);
CREATE INDEX idx_status_and_type ON public.expense_request_executions (execution_status, execution_type);
CREATE INDEX idx_request_id ON public.expense_request_executions (expense_request_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Borramos la tabla si es necesario
DROP TABLE IF EXISTS public.expense_request_modifications;
-- +goose StatementEnd
