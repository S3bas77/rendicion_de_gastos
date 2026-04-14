-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS flow_definitions (
	id SERIAL PRIMARY KEY,
    code_mod VARCHAR(10),
	title VARCHAR(100) NOT NULL,
	description VARCHAR(255) NOT NULL,
	icon VARCHAR(30) NOT NULL,
    container_id VARCHAR(255) NOT NULL,
    process_id VARCHAR(255) NOT NULL,
    status         VARCHAR(1)      NOT NULL DEFAULT 'A',-- A=Activo | I=Inactivo
    user_created        VARCHAR(50) NOT NULL,
    date_created        TIMESTAMPTZ    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_updated        VARCHAR(50),
    date_updated        TIMESTAMPTZ    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Datos de prueba

INSERT INTO flow_definitions (code_mod,title, description, icon, container_id, process_id, status, user_created, date_created,user_updated,date_updated)
VALUES ('GG','Gastos', 'Solicitud de Anticipos y rendicion de gastos', 'pi pi-money-bill', 'Solicitud_Anticipo_Rendicion_Gastos_1.0.0-SNAPSHOT', 'Solicitud_Anticipo_Rendicion_Gastos.SolicitudAnticipoRendicionGastos', 'A','system', CURRENT_TIMESTAMP,'system', CURRENT_TIMESTAMP);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS flow_definitions;
-- +goose StatementEnd
