-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS payment_type (
        id SERIAL PRIMARY KEY,
        sap_code varchar(60) NOT NULL,
        name varchar(60) NOT NULL,
        description varchar(100) NULL,
	    status char(1) NULL,
	    user_created varchar(50) NULL,
	    date_created TIMESTAMPTZ  DEFAULT CURRENT_TIMESTAMP,
	    user_updated varchar(50) NULL,
	    date_updated TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
    );

INSERT INTO
    payment_type (
        sap_code,
        name,
        description,
        status,
        user_created,
        date_created,
        user_updated,
        date_updated
    )
VALUES
('pmtBankTransfer','Transferencia','','A','system',CURRENT_TIMESTAMP,NULL,CURRENT_TIMESTAMP);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS payment_type;

-- +goose StatementEnd