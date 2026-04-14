-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS business_units
(
	id SERIAL PRIMARY KEY,
    serie_sap varchar(200) NOT NULL ,
	company_name varchar(200) NOT NULL,
	branch_id integer NOT NULL,
	company_db text NOT NULL,
	user_name varchar(50) NOT NULL,
	password varchar(255) NOT NULL,
	end_point text NOT NULL,
	status char(1) NOT NULL   DEFAULT 'A',
	user_created varchar(50) NULL,
	date_created timestamptz  NOT NULL DEFAULT CURRENT_TIMESTAMP,
	user_updated varchar(50) NULL,
	date_updated timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO business_units (
    serie_sap, company_name, branch_id, company_db,user_name,password,end_point, status, user_created
)
VALUES
    ('DSB=139,LIQ=126', 'SAP B1 EMBA SRL PRUEBA', 1, 'PRB_TMEMBASRL','manager','xuUXLLbZgKI43GcFuMgqzKCrpGa7ArnQzwb88MDVwMhqXY4zxtUejw==','https://200.105.166.26:50000', 'I', 'system'),
	('DSB=139,LIQ=126','SAP B1 EMBA SRL',1,'SBOEMBASRL','manager','xuUXLLbZgKI43GcFuMgqzKCrpGa7ArnQzwb88MDVwMhqXY4zxtUejw==','https://200.105.166.26:50000','A','system'),
	 ('DSB=139,LIQ=126','TM PRUEBA',1,'TM','integraciones@emba.bo','tVximuF9p/cVKfT9KlbP29E2MVjd1sOOHYc4RtsYKYWzgbT3aPuQt9jpvSP6','https://tmgraphqlapi.com','I','system'),
	 ('DSB=139,LIQ=126','TM',1,'TM','integraciones@emba.bo','tVximuF9p/cVKfT9KlbP29E2MVjd1sOOHYc4RtsYKYWzgbT3aPuQt9jpvSP6','https://apinewtm.com','A','system'),
     ('DSB=139,LIQ=126', 'SAP B1 EMBA NEGOCIOS', 1, 'SBOEMBANEG', 'manager', 'xuUXLLbZgKI43GcFuMgqzKCrpGa7ArnQzwb88MDVwMhqXY4zxtUejw==', 'https://200.105.166.26:50000', 'A', 'system'),
     ('DSB=139,LIQ=126', 'SAP B1 EMBA', 1, 'SBOEMBAPROD', 'manager', 'xuUXLLbZgKI43GcFuMgqzKCrpGa7ArnQzwb88MDVwMhqXY4zxtUejw==', 'https://200.105.166.26:50000', 'A', 'system'),
     ('DSB=139,LIQ=126', 'SAP B1 MB Litigios SRL', 1, 'SBOMBLITIGIOS', 'manager', 'xuUXLLbZgKI43GcFuMgqzKCrpGa7ArnQzwb88MDVwMhqXY4zxtUejw==', 'https://200.105.166.26:50000', 'A', 'system'),
     ('DSB=139,LIQ=126', 'SAP B1 MB Servicios Regulatorios SRL', 1, 'SBOMBREGULATORIOS', 'manager', 'xuUXLLbZgKI43GcFuMgqzKCrpGa7ArnQzwb88MDVwMhqXY4zxtUejw==', 'https://200.105.166.26:50000', 'A', 'system');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS business_units;

-- +goose StatementEnd
