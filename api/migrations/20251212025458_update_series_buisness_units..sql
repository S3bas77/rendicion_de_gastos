-- +goose Up
-- +goose StatementBegin
UPDATE business_units
SET serie_sap='DSB=139,LIQ=126,INCPAY=138' WHERE company_name='TMEMBASRL';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
