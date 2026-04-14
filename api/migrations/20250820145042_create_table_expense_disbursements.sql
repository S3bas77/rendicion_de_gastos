-- +goose Up
-- +goose StatementBegin
CREATE TABLE public.expense_disbursements (
                                              id SERIAL PRIMARY KEY,
                                              expense_request_id INT NOT NULL REFERENCES public.expense_requests(id) ON DELETE CASCADE,
                                              disbursement_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                              scheduled_date TIMESTAMP,
                                              amount_disbursed NUMERIC(14,2) NOT NULL,
                                              currency_type VARCHAR(10),
                                              disbursement_method VARCHAR(50), -- SAP, transferencia, etc.
                                              sap_transaction_code VARCHAR(100),
                                              sap_response TEXT,
                                              status VARCHAR(30) DEFAULT 'pendiente', -- pendiente, procesado, error, anulado
                                              registered_in_sap BOOLEAN DEFAULT false,
                                              accounting_reference VARCHAR(100),
                                              bank_reference TEXT,
                                              user_responsible VARCHAR(50),
                                              created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                              updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Índices para mejorar la búsqueda
CREATE INDEX idx_disbursements_status ON public.expense_disbursements(status);
CREATE INDEX idx_disbursements_request_id ON public.expense_disbursements(expense_request_id);
CREATE INDEX idx_disbursements_registered_in_sap ON public.expense_disbursements(registered_in_sap);
CREATE INDEX idx_disbursements_scheduled_date ON public.expense_disbursements(scheduled_date);
CREATE INDEX idx_disbursements_created_at ON public.expense_disbursements(created_at);
CREATE INDEX idx_disbursements_amount ON public.expense_disbursements(amount_disbursed);
CREATE INDEX idx_disbursements_status_request_id ON public.expense_disbursements(status, expense_request_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Borramos la tabla si es necesario
DROP TABLE IF EXISTS public.expense_disbursements;
-- +goose StatementEnd
