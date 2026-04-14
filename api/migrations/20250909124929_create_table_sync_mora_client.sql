-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS public.sync_clients_mora (
    id           int4       NULL,
    pk_redis     text       PRIMARY KEY,         -- clave primaria (por ej. "517|FACTURA|--")
    card_code    text        NOT NULL,
    card_name    text        NOT NULL,
    description  text        NOT NULL,     -- "FACTURA", "PAGO RECIBIDO", etc.
    doc_sub_type text        NULL,                     -- "--" u otros subtipos
    cant_tipo    integer     NOT NULL,     -- 6, 1, etc.
    cant_dias    numeric(12,2) NOT NULL,   -- 618.00, etc.
    saldo        numeric(18,2) NOT NULL,   -- 18096.00, -4176.00, etc.
    created_at   timestamptz  NOT NULL DEFAULT now(),
    business_unit_id int4 NULL,
    sync_updated_at timestamptz DEFAULT now() NOT NULL
);

INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:1000:PAGO RECIBIDO', '1000', 'TOMOSUR S.R.L.', 'PAGO RECIBIDO', '', 1, 1.00, -1808.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:101:PAGO RECIBIDO', '101', 'INMARCA S.A.', 'PAGO RECIBIDO', '', 4, 616.00, -19171.14, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:236:PAGO RECIBIDO', '236', 'SPC Impresores S.A.', 'PAGO RECIBIDO', '', 1, 619.00, -1056.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:120:PAGO RECIBIDO', '120', 'PEDIDOSYA SERVICIOS S.A.', 'PAGO RECIBIDO', '', 2, 149.00, -6077.63, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:404:PAGO RECIBIDO', '404', 'Copelme SA', 'PAGO RECIBIDO', '', 6, 222.00, -2231.02, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:398:PAGO RECIBIDO', '398', 'COMERCIALIZADORA IMMUNOTEC BOLIVIA S.A.', 'PAGO RECIBIDO', '', 5, 203.00, -4130.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:571:PAGO RECIBIDO', '571', 'PLASTIFORTE SRL', 'PAGO RECIBIDO', '', 1, 90.00, -19.80, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:569:PAGO RECIBIDO', '569', 'VICENTE SCAVONE & CIA S.A.E. SUCURSAL BOLIVIA', 'PAGO RECIBIDO', '', 2, 57.00, -0.36, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:128:PAGO RECIBIDO', '128', 'TEXTILES LAFAYETTE BOLIVIA S.A.', 'PAGO RECIBIDO', '', 8, 232.00, -5130.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:430:PAGO RECIBIDO', '430', 'TECNOLOGÍA COLABORATIVA EXPORT S.R.L.', 'PAGO RECIBIDO', '', 1, 289.00, -55.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:1155:PAGO RECIBIDO', '1155', 'Pagsmile Bolivia S.R.L.', 'PAGO RECIBIDO', '', 5, 64.00, -6765.34, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:343:PAGO RECIBIDO', '343', 'INDUSTRIAS VENADO S.A.', 'PAGO RECIBIDO', '', 6, 245.00, -12350.40, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:252:PAGO RECIBIDO', '252', 'Banco Nacional de Bolivia S.A.', 'PAGO RECIBIDO', '', 11, 619.00, -10184.40, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:908:PAGO RECIBIDO', '908', 'CAMBRIDGE COLLEGE S.R.L.', 'PAGO RECIBIDO', '', 1, 198.00, -1000.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:975:OTRO', '975', 'Prefabricados y Montajes del Noroeste S.A.', 'OTRO', NULL, 0, 194.00, -10106.03, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:130:PAGO RECIBIDO', '130', 'VESTAS MEDITERRANEAN A/S SUCURSAL BOLIVIA', 'PAGO RECIBIDO', '', 2, 407.00, -19834.66, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:239:PAGO RECIBIDO', '239', 'AGROGRAIN LIMITED SUCURSAL URUGUAY', 'PAGO RECIBIDO', '', 8, 222.00, -226939.92, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:1021:PAGO RECIBIDO', '1021', 'Nacional Adita Cash', 'PAGO RECIBIDO', '', 1, 277.00, -335.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:617:PAGO RECIBIDO', '617', 'WESTLAND CONSTRUCTION BOLIVIA S.R.L.', 'PAGO RECIBIDO', '', 1, 77.00, -0.20, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:971:OTRO', '971', 'ROGHUR S.A.', 'OTRO', NULL, 0, 20.00, 150.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:814:PAGO RECIBIDO', '814', 'Farmex S.R.L.', 'PAGO RECIBIDO', '', 9, 358.00, -12080.65, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:333:PAGO RECIBIDO', '333', 'AUTOSTAR', 'PAGO RECIBIDO', '', 1, 619.00, -34800.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:126:PAGO RECIBIDO', '126', 'SOLARIS BOLIVIA SRL', 'PAGO RECIBIDO', '', 2, 573.00, -13.60, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:507:PAGO RECIBIDO', '507', 'DEMERGE BOLIVIA SRL', 'PAGO RECIBIDO', '', 2, 453.00, -25173.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:581:PAGO RECIBIDO', '581', 'Industrias Saladillo S.A. (Argentina)', 'PAGO RECIBIDO', '', 1, 330.00, -3903.35, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:894:PAGO RECIBIDO', '894', 'SERVICIOS DE ALQUILERES PHOENIXTOWER S.A.', 'PAGO RECIBIDO', '', 1, 33.00, -82324.20, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:530:PAGO RECIBIDO', '530', 'INVERSIONES TL S.A.', 'PAGO RECIBIDO', '', 2, 261.00, -2783.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:918:PAGO RECIBIDO', '918', 'AON CONSULTING BOLIVIA S.R.L.', 'PAGO RECIBIDO', '', 3, 229.00, -7470.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:596:PAGO RECIBIDO', '596', 'Grupo Gadea', 'PAGO RECIBIDO', '', 5, 619.00, -7137.50, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:910:PAGO RECIBIDO', '910', 'ACCENTURE S.A.', 'PAGO RECIBIDO', '', 1, 163.00, -1144.02, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:525:PAGO RECIBIDO', '525', 'RIDETECH BOL S.R.L.', 'PAGO RECIBIDO', '', 3, 589.00, -13628.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:110:PAGO RECIBIDO', '110', 'KUMON INSTITUTO DE EDUCAÇÃO LTDA.', 'PAGO RECIBIDO', '', 9, 303.00, -20899.79, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:486:PAGO RECIBIDO', '486', 'SAWALIFE SRL', 'PAGO RECIBIDO', '', 1, 337.00, -300.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:367:OTRO', '367', 'SACYR INDUSTRIAL BOLIVIA SIB SRL', 'OTRO', NULL, 0, 436.00, 10440.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:1014:PAGO RECIBIDO', '1014', 'Magraing Bolivia S.R.L.', 'PAGO RECIBIDO', '', 4, 307.00, -126313.02, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:249:PAGO RECIBIDO', '249', 'PECOM SERVICIOS ENERGIA S.A. (SUCURSAL BOLIVIA)', 'PAGO RECIBIDO', '', 1, 131.00, -19.54, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:322:PAGO RECIBIDO', '322', 'COPAGAZ DISTRIBUIDORA DE GAS S.A.', 'PAGO RECIBIDO', '', 1, 607.00, -47256.31, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:596:OTRO', '596', 'Grupo Gadea', 'OTRO', '--', 1, 619.00, -8712.50, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:981:PAGO RECIBIDO', '981', 'Vouga Abogados S.S.', 'PAGO RECIBIDO', '', 1, 307.00, -3210.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:165:PAGO RECIBIDO', '165', 'CRAMER BOLIVIA S.A.', 'PAGO RECIBIDO', '', 1, 162.00, -525.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:188:PAGO RECIBIDO', '188', 'SIEMENS ENERGY S.A.', 'PAGO RECIBIDO', '', 3, 593.00, -5880.76, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:614:OTRO', '614', 'MB Academy', 'OTRO', NULL, 0, 406.00, 2042.19, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:292:PAGO RECIBIDO', '292', 'INVITAR S.R.L.', 'PAGO RECIBIDO', '', 1, 20.00, -0.50, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:1105:PAGO RECIBIDO', '1105', 'Total Biotecnologia Indústria e Comércio SA emba', 'PAGO RECIBIDO', '', 2, 229.00, -7004.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:1197:NOTA DEBITO', '1197', 'ALTIZUCAR S.R.L.', 'NOTA DEBITO', 'DN', 1, 9.00, 571.50, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:344:PAGO RECIBIDO', '344', 'PAGOS SRL', 'PAGO RECIBIDO', '', 1, 619.00, -20.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:129:OTRO', '129', 'VALORIZA SERVICIOS MEDIOAMBIENTALES BOLIVIA S.R.L.', 'OTRO', NULL, 0, 436.00, 17400.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '8:1147:NOTA DEBITO', '1147', 'SPI AMERICAS', 'NOTA DEBITO', 'DN', 1, 120.00, 1737.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(136, '2:1189:FACTURA', '1189', 'TopSkin Dermocosmeticos', 'FACTURA', '--', 2, 27.00, 5000.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(558, '2:587:FACTURA', '587', 'DEVELOOP SRL', 'FACTURA', '--', 1, 30.00, 6960.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(10, '2:1049:FACTURA', '1049', 'MARKETING PROMOCIONAL S.R.L. (GRUPO LUCKY)', 'FACTURA', '--', 2, 54.00, 4000.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(404, '2:398:FACTURA', '398', 'COMERCIALIZADORA IMMUNOTEC BOLIVIA S.A.', 'FACTURA', '--', 13, 79.00, 36468.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(19, '2:101:FACTURA', '101', 'INMARCA S.A.', 'FACTURA', '--', 1, 21.00, 8000.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(409, '2:404:FACTURA', '404', 'Copelme SA', 'FACTURA', '--', 6, 334.00, 53456.78, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(812, '2:137:FACTURA', '137', 'FLUOR DANIEL SOUTH AMERICA LIMITED (SUC. BOLIVIA)', 'FACTURA', '--', 2, 30.00, 14400.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(797, '2:153:FACTURA', '153', 'BRINK''S BOLIVIA S.A.', 'FACTURA', '--', 1, 48.00, 14790.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(751, '2:983:FACTURA', '983', 'DONGHWAN KO', 'FACTURA', '--', 1, 63.00, 3480.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(538, '2:571:FACTURA', '571', 'PLASTIFORTE SRL', 'FACTURA', '--', 1, 29.00, 4300.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(302, '2:314:FACTURA', '314', 'ESCUELAS RADIOFONICAS FIDES', 'FACTURA', '--', 1, 22.00, 40000.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(338, '2:347:FACTURA', '347', 'EMPRESA DE COMUNICACIÓN SOCIAL EL DEBER S.A.', 'FACTURA', '--', 9, 233.00, 129473.34, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(243, '2:236:FACTURA', '236', 'SPC Impresores S.A.', 'FACTURA', '--', 1, 30.00, 4000.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(696, '2:908:FACTURA', '908', 'CAMBRIDGE COLLEGE S.R.L.', 'FACTURA', '--', 1, 6.00, 10440.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(738, '2:958:FACTURA', '958', 'CERVECERÍA BOLIVIANA NACIONAL S.A.', 'FACTURA', '--', 1, 61.00, 2500.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(300, '2:312:FACTURA', '312', 'Bunge North America, Inc', 'FACTURA', '--', 1, 2.00, 3480.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:904:PAGO RECIBIDO', '904', 'SCALAOPM BOLIVIA S.R.L.', 'PAGO RECIBIDO', '', 1, 562.00, -2071.29, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:455:PAGO RECIBIDO', '455', 'GRUPO MARCHET - Natalia Rivero', 'PAGO RECIBIDO', '', 1, 208.00, -3948.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(79, '2:1117:FACTURA', '1117', 'World Bank Group', 'FACTURA', '--', 1, 8.00, 9048.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(109, '2:1155:FACTURA', '1155', 'Pagsmile Bolivia S.R.L.', 'FACTURA', '--', 2, 1.00, 3480.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:1194:FACTURA', '1194', 'DAFIRUZ TRADING S.A.', 'FACTURA', '--', 1, 6.00, 20000.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(207, '2:192:FACTURA', '192', 'TotalEnergies EP Bolivie Sucursal Bolivia', 'FACTURA', '--', 2, 22.00, 5425.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(170, '2:128:FACTURA', '128', 'TEXTILES LAFAYETTE BOLIVIA S.A.', 'FACTURA', '--', 1, 30.00, 2088.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:576:PAGO RECIBIDO', '576', 'BLP Abogados S.A.', 'PAGO RECIBIDO', '', 1, 14.00, -60.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(241, '2:217:FACTURA', '217', 'NATIONAL OILWELL VARCO DE BOLIVIA S.R.L.', 'FACTURA', '--', 1, -46.00, 7200.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(813, '2:508:FACTURA', '508', 'FOIANINISALUD MEDICINAPREPAGA S.A', 'FACTURA', '--', 1, 14.00, 10440.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(339, '2:343:FACTURA', '343', 'INDUSTRIAS VENADO S.A.', 'FACTURA', '--', 21, 62.00, 88141.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(406, '2:392:FACTURA', '392', 'AUMENTUMTECH BOLIVIA SRL', 'FACTURA', '--', 1, 2.00, 3480.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(763, '2:452:FACTURA', '452', 'Perfumería Francesa (Bolivia)', 'FACTURA', '--', 5, 30.00, 22968.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(723, '2:96:FACTURA', '96', 'EXTERRAN BOLIVIA SRL', 'FACTURA', '--', 5, 32.00, 29201.06, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(840, '2:1012:FACTURA', '1012', 'THYSSENKRUPP POLYSIUS IBÉRICA S.A. SUCURSAL BOLIVIA', 'FACTURA', '--', 2, 1.00, 13456.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(356, '2:369:FACTURA', '369', 'MUGEBUSCH', 'FACTURA', '--', 2, 619.00, 8952.30, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(375, '2:375:FACTURA', '375', 'MORENO BALDIVIESO SRL', 'FACTURA', '--', 1, 92.00, 3750.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(699, '2:90:FACTURA', '90', 'CORPORACION ANDINA DE FOMENTO', 'FACTURA', '--', 2, 12.00, 14616.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(681, '2:814:FACTURA', '814', 'Farmex S.R.L.', 'FACTURA', '--', 1, 28.00, 4454.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(833, '2:617:FACTURA', '617', 'WESTLAND CONSTRUCTION BOLIVIA S.R.L.', 'FACTURA', '--', 2, 30.00, 17365.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(559, '2:595:FACTURA', '595', 'EFICIENCIA INDUSTRIAL BOLIVIA S.R.L.', 'FACTURA', '--', 2, 29.00, 28230.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(59, '2:1091:FACTURA', '1091', 'SINOHYDRO CORPORATION LIMITED SUCURSAL BOLIVIA', 'FACTURA', '--', 1, 16.00, 90675.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(93, '2:1135:FACTURA', '1135', 'CORPORACIÓN MATHIESEN S.A.', 'FACTURA', '--', 1, 22.00, 9200.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(160, '2:145:FACTURA', '145', 'NACIONAL SEGUROS VIDA Y SALUD S.A.', 'FACTURA', '--', 1, 8.00, 14000.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(167, '2:126:FACTURA', '126', 'SOLARIS BOLIVIA SRL', 'FACTURA', '--', 2, 28.00, 20810.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(786, '2:239:FACTURA', '239', 'AGROGRAIN LIMITED SUCURSAL URUGUAY', 'FACTURA', '--', 1, 8.00, 64032.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(497, '2:507:FACTURA', '507', 'DEMERGE BOLIVIA SRL', 'FACTURA', '--', 2, 30.00, 16000.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(238, '2:216:FACTURA', '216', 'EMBAJADA AMERICANA EN BOLIVIA', 'FACTURA', '--', 3, 5.00, 11480.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(26, '2:1010:FACTURA', '1010', 'ONG FIE', 'FACTURA', '--', 1, 7.00, 1113.60, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(811, '2:490:FACTURA', '490', 'ENTRAVISION BOLIVIA S.R.L.', 'FACTURA', '--', 2, 16.00, 10788.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(418, '2:433:FACTURA', '433', 'INDUSTRIAS CERAMICAS PAZ LTDA.', 'FACTURA', '--', 15, 619.00, 24370.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(346, '2:325:FACTURA', '325', 'SMI ENVASES INDUSTRIAS BOLIVIA SA', 'FACTURA', '--', 1, -1.00, 1680.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(121, '2:1171:FACTURA', '1171', 'Panorama Hospitality Group', 'FACTURA', '--', 1, 19.00, 5000.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(441, '2:449:FACTURA', '449', 'FOROEMP SRL', 'FACTURA', '--', 1, 29.00, 9048.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(705, '2:906:FACTURA', '906', 'PROMOCIONES ESTRATÉGICAS S.R.L. (GRUPO LUCKY)', 'FACTURA', '--', 2, 30.00, 20000.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(104, '2:1152:FACTURA', '1152', 'CIAMSA', 'FACTURA', '--', 5, 9.00, 6179.05, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(162, '2:135:FACTURA', '135', 'PAN AMERICAN SILVER BOLIVIA S.A.', 'FACTURA', '--', 1, 12.00, 8874.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(737, '2:957:FACTURA', '957', 'Industrias Alimenticias Colombina de Bolivia S.A.', 'FACTURA', '--', 6, 30.00, 24735.60, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(77, '2:1114:FACTURA', '1114', 'ANDECORP S.R.L.', 'FACTURA', '--', 3, 208.00, 13920.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(746, '2:971:FACTURA', '971', 'ROGHUR S.A.', 'FACTURA', '--', 1, 29.00, 16000.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(714, '2:918:FACTURA', '918', 'AON CONSULTING BOLIVIA S.R.L.', 'FACTURA', '--', 4, 113.00, 13920.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(12, '2:1053:FACTURA', '1053', 'CERTIFICADORA DIGITAL CERTIFIRMA S.A.', 'FACTURA', '--', 7, 174.00, 16834.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(708, '2:894:FACTURA', '894', 'SERVICIOS DE ALQUILERES PHOENIXTOWER S.A.', 'FACTURA', '--', 7, 39.00, 128891.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(511, '2:530:FACTURA', '530', 'INVERSIONES TL S.A.', 'FACTURA', '--', 2, 1.00, 3480.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(7, '2:1044:FACTURA', '1044', 'ANDY''S TIENDAS INTELIGENTES S.R.L.', 'FACTURA', '--', 1, 2.00, 9000.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(780, '2:910:FACTURA', '910', 'ACCENTURE S.A.', 'FACTURA', '--', 7, 208.00, 136416.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(370, '2:376:FACTURA', '376', 'Credinform', 'FACTURA', '--', 1, 14.00, 1839.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(28, '2:1014:FACTURA', '1014', 'Magraing Bolivia S.R.L.', 'FACTURA', '--', 5, 33.00, 38800.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(828, '2:533:FACTURA', '533', 'TECTONIQ BOLIVIA SRL', 'FACTURA', '--', 1, 5.00, 20000.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(816, '2:187:FACTURA', '187', 'INDUSTRIAS AJEBOLIVIA S.A.', 'FACTURA', '--', 5, 79.00, 10424.13, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(769, '2:979:FACTURA', '979', 'LG Electronics lnc..Chile Ltda.', 'FACTURA', '--', 5, 393.00, 14639.40, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(826, '2:525:FACTURA', '525', 'RIDETECH BOL S.R.L.', 'FACTURA', '--', 3, 44.00, 6612.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(138, '2:119:FACTURA', '119', 'OPERADORA CARIBEÑA SRL', 'FACTURA', '--', 1, 23.00, 42000.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(355, '2:367:FACTURA', '367', 'SACYR INDUSTRIAL BOLIVIA SIB SRL', 'FACTURA', '--', 2, 30.00, 16704.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(825, '2:118:FACTURA', '118', 'NACIONAL SEGUROS PATRIMONIALES Y FIANZAS S.A.', 'FACTURA', '--', 2, 8.00, 48800.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(499, '2:537:FACTURA', '537', 'Embajada de Suiza', 'FACTURA', '--', 6, 69.00, 3756.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(100, '2:1145:FACTURA', '1145', 'CLINICA ODONTOLÓGICA MANZANO ROCHA', 'FACTURA', '--', 1, 2.00, 4872.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(561, '2:592:FACTURA', '592', 'ENERFLEX SERVICES BOLIVIA S.R.L.', 'FACTURA', '--', 6, 28.00, 64262.74, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(509, '2:531:FACTURA', '531', 'SGS Argentina S.A.', 'FACTURA', '--', 1, 619.00, 21673.44, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(542, '2:544:FACTURA', '544', 'TECH.EBIZ BOL S.R.L.', 'FACTURA', '--', 1, 44.00, 1740.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(796, '2:389:FACTURA', '389', 'BOLÍVAR ADMINISTRACIÓN, INVERSIONES y SERVICIOS ASOCIADOS S.R.L. (BAISA S.R.L.),', 'FACTURA', '--', 2, 54.00, 83520.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(502, '2:528:FACTURA', '528', 'Industrias Feniziam Bolivia S.A.', 'FACTURA', '--', 2, 54.00, 1149.42, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(831, '2:129:FACTURA', '129', 'VALORIZA SERVICIOS MEDIOAMBIENTALES BOLIVIA S.R.L.', 'FACTURA', '--', 4, 54.00, 26912.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(33, '2:1024:FACTURA', '1024', 'Distribuidora Internacional Medwell S.A.', 'FACTURA', '--', 1, 153.00, 1879.20, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(81, '2:1120:FACTURA', '1120', 'SOCIEDAD BOLIVIANA DE CEMENTO S.A.', 'FACTURA', '--', 3, 37.00, 181000.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(647, '2:744:FACTURA', '744', 'AGENCIA DE MARKETINGPROMOCIONAL LUCKY BOLIVIA S.A.', 'FACTURA', '--', 4, 33.00, 16035.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(827, '2:245:FACTURA', '245', 'SAMSUNG E&A BOLIVIA S.A.', 'FACTURA', '--', 1, 21.00, 3000.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(707, '2:904:FACTURA', '904', 'SCALAOPM BOLIVIA S.R.L.', 'FACTURA', '--', 1, 2.00, 4000.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(98, '2:1142:FACTURA', '1142', 'Kreamac SRL', 'FACTURA', '--', 1, -2.00, 4524.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(49, '2:1075:FACTURA', '1075', 'Towerbank International, Inc.', 'FACTURA', '--', 2, 112.00, 29190.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(137, '2:1190:FACTURA', '1190', 'AVLA PERÚ COMPAÑÍA DE SEGUROS SA', 'FACTURA', '--', 1, 20.00, 10440.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(794, '2:76:FACTURA', '76', 'BANCO DO BRASIL S.A. SUC. BOLIVIA', 'FACTURA', '--', 1, 5.00, 14616.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(695, '5:913:FACTURA', '913', 'AGENCIA DE MARKETING LUCKY BOLIVIA S.A.', 'FACTURA', '--', 2, 619.00, 15514.00, '2025-09-09 16:19:02.520', 5, '2025-09-09 16:19:02.538');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(144, '6:136:FACTURA', '136', 'PRODUCTORA Y COMERCIALIZADORA DE CAFÉ AGRICAFE S.A.', 'FACTURA', '--', 1, 23.00, 5568.00, '2025-09-09 16:20:06.968', 6, '2025-09-09 16:20:07.025');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(185, '6:175:FACTURA', '175', 'COMPAÑIA INTERNACIONAL DE SERVICIOS Y REPRESENTACIONES LTDA', 'FACTURA', '--', 1, 619.00, 8091.00, '2025-09-09 16:20:06.968', 6, '2025-09-09 16:20:07.025');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(841, '6:186:FACTURA', '186', 'HALLIBURTON LATIN AMERICA S.R.L. (Sucursal Bolivia).', 'FACTURA', '--', 4, 62.00, 31320.00, '2025-09-09 16:20:06.968', 6, '2025-09-09 16:20:07.025');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(692, '6:897:FACTURA', '897', 'IPSOS APOYO OPINION Y MERCADO S.A.', 'FACTURA', '--', 1, 619.00, 1050.00, '2025-09-09 16:20:06.968', 6, '2025-09-09 16:20:07.025');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(711, '6:914:FACTURA', '914', 'GABRIEL PATENT AND TRADEMARK OFFICE S.R.L.', 'FACTURA', '--', 1, 619.00, 14019.34, '2025-09-09 16:20:06.968', 6, '2025-09-09 16:20:07.025');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(226, '7:224:FACTURA', '224', 'RICHLINE GROUP, INC.', 'FACTURA', '--', 1, 619.00, 97440.00, '2025-09-09 16:21:03.950', 7, '2025-09-09 16:21:04.007');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(577, '7:629:FACTURA', '629', 'AON CORPORATION', 'FACTURA', '--', 1, 619.00, 118320.00, '2025-09-09 16:21:03.950', 7, '2025-09-09 16:21:04.007');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(710, '7:912:FACTURA', '912', 'CARLA PATRICIA CHAVEZ VALENCIA', 'FACTURA', '--', 1, 619.00, 19488.00, '2025-09-09 16:21:03.950', 7, '2025-09-09 16:21:04.007');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(726, '7:920:FACTURA', '920', 'CLIENTE GENERICO', 'FACTURA', '--', 1, 588.00, 750.00, '2025-09-09 16:21:03.950', 7, '2025-09-09 16:21:04.007');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(409, '2:404:NOTA DEBITO', '404', 'Copelme SA', 'NOTA DEBITO', 'DN', 2, 21.00, 2606.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(531, '2:560:NOTA DEBITO', '560', 'INDUSTRIAS FACRULESA S.A. (GRUPO VENADO)', 'NOTA DEBITO', 'DN', 2, 16.00, 682.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(540, '2:569:NOTA DEBITO', '569', 'VICENTE SCAVONE & CIA S.A.E. SUCURSAL BOLIVIA', 'NOTA DEBITO', 'DN', 3, 20.00, 330.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(795, '2:252:NOTA DEBITO', '252', 'Banco Nacional de Bolivia S.A.', 'NOTA DEBITO', 'DN', 2, 12.00, 1344.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(528, '2:541:NOTA DEBITO', '541', 'GRUPO EMPRESARIAL DE INVERSIONES NACIONAL VIDA S.A.', 'NOTA DEBITO', 'DN', 2, 21.00, 1773.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(139, '2:120:NOTA DEBITO', '120', 'PEDIDOSYA SERVICIOS S.A.', 'NOTA DEBITO', 'DN', 2, 21.00, 250.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(6, '2:1041:NOTA DEBITO', '1041', 'TOTALBIO BOLIVIA S.R.L.', 'NOTA DEBITO', 'DN', 2, 16.00, 546.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(812, '2:137:NOTA DEBITO', '137', 'FLUOR DANIEL SOUTH AMERICA LIMITED (SUC. BOLIVIA)', 'NOTA DEBITO', 'DN', 1, 41.00, 175.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(338, '2:347:NOTA DEBITO', '347', 'EMPRESA DE COMUNICACIÓN SOCIAL EL DEBER S.A.', 'NOTA DEBITO', 'DN', 3, 106.00, 2081.50, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(696, '2:908:NOTA DEBITO', '908', 'CAMBRIDGE COLLEGE S.R.L.', 'NOTA DEBITO', 'DN', 1, 20.00, 1150.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(797, '2:153:NOTA DEBITO', '153', 'BRINK''S BOLIVIA S.A.', 'NOTA DEBITO', 'DN', 6, 72.00, 20830.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(52, '2:1078:NOTA DEBITO', '1078', 'Ria Ventures', 'NOTA DEBITO', 'DN', 3, 48.00, 1850.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(92, '2:1133:NOTA DEBITO', '1133', 'CRONIMET', 'NOTA DEBITO', 'DN', 1, 19.00, 30.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(813, '2:508:NOTA DEBITO', '508', 'FOIANINISALUD MEDICINAPREPAGA S.A', 'NOTA DEBITO', 'DN', 1, 22.00, 485.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(108, '2:114:NOTA DEBITO', '114', 'MEDIAFILMS SRL', 'NOTA DEBITO', 'DN', 1, 16.00, 700.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(705, '2:906:NOTA DEBITO', '906', 'PROMOCIONES ESTRATÉGICAS S.R.L. (GRUPO LUCKY)', 'NOTA DEBITO', 'DN', 2, 48.00, 766.50, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(375, '2:375:NOTA DEBITO', '375', 'MORENO BALDIVIESO SRL', 'NOTA DEBITO', 'DN', 1, 21.00, 5159.17, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(559, '2:595:NOTA DEBITO', '595', 'EFICIENCIA INDUSTRIAL BOLIVIA S.R.L.', 'NOTA DEBITO', 'DN', 3, 20.00, 2056.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(775, '2:999:NOTA DEBITO', '999', 'IMEMED IMPORTACIONES EXPORTACIONES', 'NOTA DEBITO', 'DN', 1, 13.00, 83.80, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(832, '2:562:NOTA DEBITO', '562', 'VEMASSA (GRUPO VENADO)', 'NOTA DEBITO', 'DN', 1, 16.00, 50.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(93, '2:1135:NOTA DEBITO', '1135', 'CORPORACIÓN MATHIESEN S.A.', 'NOTA DEBITO', 'DN', 4, 20.00, 2764.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(162, '2:135:NOTA DEBITO', '135', 'PAN AMERICAN SILVER BOLIVIA S.A.', 'NOTA DEBITO', 'DN', 2, 19.00, 240.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(477, '2:473:NOTA DEBITO', '473', 'Maria Elcy Elvira Pereira de Antelo - Paulo Savoca', 'NOTA DEBITO', 'DN', 1, 260.00, 712.00, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(77, '2:1114:NOTA DEBITO', '1114', 'ANDECORP S.R.L.', 'NOTA DEBITO', 'DN', 3, 197.00, 1851.50, '2025-09-09 16:18:12.193', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(737, '2:957:NOTA DEBITO', '957', 'Industrias Alimenticias Colombina de Bolivia S.A.', 'NOTA DEBITO', 'DN', 2, 16.00, 1085.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(833, '2:617:NOTA DEBITO', '617', 'WESTLAND CONSTRUCTION BOLIVIA S.R.L.', 'NOTA DEBITO', 'DN', 1, 19.00, 455.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(786, '2:239:NOTA DEBITO', '239', 'AGROGRAIN LIMITED SUCURSAL URUGUAY', 'NOTA DEBITO', 'DN', 2, 77.00, 1270.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(497, '2:507:NOTA DEBITO', '507', 'DEMERGE BOLIVIA SRL', 'NOTA DEBITO', 'DN', 3, 103.00, 2606.50, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(826, '2:525:NOTA DEBITO', '525', 'RIDETECH BOL S.R.L.', 'NOTA DEBITO', 'DN', 3, 20.00, 297.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(828, '2:533:NOTA DEBITO', '533', 'TECTONIQ BOLIVIA SRL', 'NOTA DEBITO', 'DN', 2, 15.00, 535.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(205, '2:188:NOTA DEBITO', '188', 'SIEMENS ENERGY S.A.', 'NOTA DEBITO', 'DN', 4, 44.00, 5522.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(708, '2:894:NOTA DEBITO', '894', 'SERVICIOS DE ALQUILERES PHOENIXTOWER S.A.', 'NOTA DEBITO', 'DN', 4, 6.00, 27579.40, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(28, '2:1014:NOTA DEBITO', '1014', 'Magraing Bolivia S.R.L.', 'NOTA DEBITO', 'DN', 1, 13.00, 57.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(783, '2:893:NOTA DEBITO', '893', 'ADMINISTRACIÓN & ESTRUCTURAS PHOENIXTORRES II S.A.', 'NOTA DEBITO', 'DN', 5, 35.00, 9562.50, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(7, '2:1044:NOTA DEBITO', '1044', 'ANDY''S TIENDAS INTELIGENTES S.R.L.', 'NOTA DEBITO', 'DN', 2, 50.00, 1491.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(816, '2:187:NOTA DEBITO', '187', 'INDUSTRIAS AJEBOLIVIA S.A.', 'NOTA DEBITO', 'DN', 6, 77.00, 2762.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(138, '2:119:NOTA DEBITO', '119', 'OPERADORA CARIBEÑA SRL', 'NOTA DEBITO', 'DN', 1, 16.00, 195.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(530, '2:553:NOTA DEBITO', '553', 'INDUSTRIA CRUCEÑA DE CERÁMICAS LIMITADA - INCERCRUZ Ltda.', 'NOTA DEBITO', 'DN', 3, 135.00, 465.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(837, '2:952:NOTA DEBITO', '952', 'María Inmaculada Pintos Vázquez Figueroa', 'NOTA DEBITO', 'DN', 1, 106.00, 46.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(780, '2:910:NOTA DEBITO', '910', 'ACCENTURE S.A.', 'NOTA DEBITO', 'DN', 2, -45.00, 1675.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(98, '2:1142:NOTA DEBITO', '1142', 'Kreamac SRL', 'NOTA DEBITO', 'DN', 2, -12.00, 1526.22, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(647, '2:744:NOTA DEBITO', '744', 'AGENCIA DE MARKETINGPROMOCIONAL LUCKY BOLIVIA S.A.', 'NOTA DEBITO', 'DN', 3, 48.00, 1811.50, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(114, '2:1161:NOTA DEBITO', '1161', 'BEERTOWN', 'NOTA DEBITO', 'DN', 1, 13.00, 140.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(84, '2:1123:NOTA DEBITO', '1123', 'Expandia Solutions S.R.L.', 'NOTA DEBITO', 'DN', 1, 19.00, 65.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(87, '2:1128:NOTA DEBITO', '1128', 'Virginia Casilda Guzmán Vela', 'NOTA DEBITO', 'DN', 1, 20.00, 416.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(344, '2:344:NOTA DEBITO', '344', 'PAGOS SRL', 'NOTA DEBITO', 'DN', 7, 590.00, 2152.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(796, '2:389:NOTA DEBITO', '389', 'BOLÍVAR ADMINISTRACIÓN, INVERSIONES y SERVICIOS ASOCIADOS S.R.L. (BAISA S.R.L.),', 'NOTA DEBITO', 'DN', 2, -12.00, 770.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(113, '2:1160:NOTA DEBITO', '1160', 'Bolívar 1925 S.R.L.', 'NOTA DEBITO', 'DN', 1, -19.00, 54.10, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(779, '2:99:NOTA DEBITO', '99', 'IMASA BOLIVIA S.R.L.', 'NOTA DEBITO', 'DN', 1, 16.00, 385.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(610, '2:627:NOTA DEBITO', '627', 'SERVECO', 'NOTA DEBITO', 'DN', 2, 50.00, 1438.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(1, '2:1033:NOTA DEBITO', '1033', 'CONSER', 'NOTA DEBITO', 'DN', 1, 16.00, 437.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(561, '2:592:NOTA DEBITO', '592', 'ENERFLEX SERVICES BOLIVIA S.R.L.', 'NOTA DEBITO', 'DN', 2, 22.00, 650.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(542, '2:544:NOTA DEBITO', '544', 'TECH.EBIZ BOL S.R.L.', 'NOTA DEBITO', 'DN', 2, 20.00, 171.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(306, '2:292:NOTA DEBITO', '292', 'INVITAR S.R.L.', 'NOTA DEBITO', 'DN', 1, 20.00, 220.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(502, '2:528:NOTA DEBITO', '528', 'Industrias Feniziam Bolivia S.A.', 'NOTA DEBITO', 'DN', 2, 48.00, 260.00, '2025-09-09 16:18:12.212', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(241, '2:217:NOTA DEBITO', '217', 'NATIONAL OILWELL VARCO DE BOLIVIA S.R.L.', 'NOTA DEBITO', 'DN', 1, -41.00, 1640.00, '2025-09-09 16:18:12.212', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(109, '2:1155:NOTA DEBITO', '1155', 'Pagsmile Bolivia S.R.L.', 'NOTA DEBITO', 'DN', 1, 20.00, 65.00, '2025-09-09 16:18:12.212', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(339, '2:343:NOTA DEBITO', '343', 'INDUSTRIAS VENADO S.A.', 'NOTA DEBITO', 'DN', 6, 48.00, 6759.00, '2025-09-09 16:18:12.212', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(404, '2:398:NOTA DEBITO', '398', 'COMERCIALIZADORA IMMUNOTEC BOLIVIA S.A.', 'NOTA DEBITO', 'DN', 8, 75.00, 7437.50, '2025-09-09 16:18:12.212', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(776, '2:1000:NOTA DEBITO', '1000', 'TOMOSUR S.R.L.', 'NOTA DEBITO', 'DN', 1, 19.00, 345.00, '2025-09-09 16:18:12.212', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(723, '2:96:NOTA DEBITO', '96', 'EXTERRAN BOLIVIA SRL', 'NOTA DEBITO', 'DN', 2, -20.00, 738.00, '2025-09-09 16:18:12.212', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(144, '6:136:NOTA DEBITO', '136', 'PRODUCTORA Y COMERCIALIZADORA DE CAFÉ AGRICAFE S.A.', 'NOTA DEBITO', 'DN', 2, 19.00, 2820.00, '2025-09-09 16:20:06.968', 6, '2025-09-09 16:20:07.025');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(113, '2:1160:FACTURA', '1160', 'Bolívar 1925 S.R.L.', 'FACTURA', '--', 1, 2.00, 55680.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(114, '2:1161:FACTURA', '1161', 'BEERTOWN', 'FACTURA', '--', 1, 29.00, 4400.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(470, '2:475:FACTURA', '475', 'CORPCREDIT SOLUCIONES TECNOLOGICAS S.A', 'FACTURA', '--', 4, 30.00, 13445.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(344, '2:344:FACTURA', '344', 'PAGOS SRL', 'FACTURA', '--', 5, 619.00, 22758.50, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:394:OTRO', '394', 'CONTACTMEDIA COMUNICACIONES S.A.', 'OTRO', NULL, 0, 163.00, 27807.92, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:744:PAGO RECIBIDO', '744', 'AGENCIA DE MARKETINGPROMOCIONAL LUCKY BOLIVIA S.A.', 'PAGO RECIBIDO', '', 2, 147.00, -100.02, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(73, '2:1105:FACTURA', '1105', 'Total Biotecnologia Indústria e Comércio SA emba', 'FACTURA', '--', 2, 29.00, 9744.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(779, '2:99:FACTURA', '99', 'IMASA BOLIVIA S.R.L.', 'FACTURA', '--', 8, 113.00, 53824.00, '2025-09-09 16:18:12.212', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(764, '2:451:FACTURA', '451', 'PRODUCTOS DE CUIDADO PERSONAL Y DE LA SALUD DE BOLIVIA S.R.L.', 'FACTURA', '--', 1, 1.00, 4176.00, '2025-09-09 16:18:12.212', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(139, '2:120:FACTURA', '120', 'PEDIDOSYA SERVICIOS S.A.', 'FACTURA', '--', 5, 33.00, 29665.60, '2025-09-09 16:18:12.212', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(347, '5:345:FACTURA', '345', 'TUVES TV SATELITAL BOLIVIA S.A.', 'FACTURA', '--', 5, 232.00, 66398.40, '2025-09-09 16:19:02.520', 5, '2025-09-09 16:19:02.538');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(442, '5:455:FACTURA', '455', 'GRUPO MARCHET - NATALIA RIVERO', 'FACTURA', '--', 1, 619.00, 3948.00, '2025-09-09 16:19:02.520', 5, '2025-09-09 16:19:02.538');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(492, '5:517:FACTURA', '517', 'FIBRAFILL', 'FACTURA', '--', 6, 619.00, 18096.00, '2025-09-09 16:19:02.520', 5, '2025-09-09 16:19:02.538');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(833, '5:617:FACTURA', '617', 'WESTLAND CONSTRUCTION BOLIVIA S.R.L.', 'FACTURA', '--', 1, 619.00, 6980.88, '2025-09-09 16:19:02.520', 5, '2025-09-09 16:19:02.538');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:129:PAGO RECIBIDO', '129', 'VALORIZA SERVICIOS MEDIOAMBIENTALES BOLIVIA S.R.L.', 'PAGO RECIBIDO', '', 3, 84.00, -100.04, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:565:PAGO RECIBIDO', '565', 'Biotrop Participações S.A.', 'PAGO RECIBIDO', '', 1, 364.00, -3210.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:585:PAGO RECIBIDO', '585', 'U.S. Department of Justice - Civil Division - Office of Foreign Litigation', 'PAGO RECIBIDO', '', 4, 131.00, -5198.63, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:99:OTRO', '99', 'IMASA BOLIVIA S.R.L.', 'OTRO', NULL, 0, 436.00, 17400.00, '2025-09-09 16:18:12.203', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '2:96:PAGO RECIBIDO', '96', 'EXTERRAN BOLIVIA SRL', 'PAGO RECIBIDO', '', 1, 216.00, -592.69, '2025-09-09 16:18:12.212', 2, '2025-09-09 16:18:12.265');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '5:110:PAGO RECIBIDO', '110', 'KUMON INSTITUTO DE EDUCAÇÃO LTDA.', 'PAGO RECIBIDO', '', 6, 356.00, -244883.54, '2025-09-09 16:19:02.520', 5, '2025-09-09 16:19:02.538');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '5:517:PAGO RECIBIDO', '517', 'FIBRAFILL', 'PAGO RECIBIDO', '', 1, 619.00, -4176.00, '2025-09-09 16:19:02.520', 5, '2025-09-09 16:19:02.538');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '5:530:OTRO', '530', 'INVERSIONES TL S.A.', 'OTRO', '--', 1, 619.00, -6551.88, '2025-09-09 16:19:02.520', 5, '2025-09-09 16:19:02.538');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '5:536:OTRO', '536', 'PRECISION SPA', 'OTRO', '--', 1, 619.00, -0.24, '2025-09-09 16:19:02.520', 5, '2025-09-09 16:19:02.538');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '6:1108:FACTURA', '1108', 'SANY COLOMBIA SAS', 'FACTURA', '--', 4, 238.00, 212628.00, '2025-09-09 16:20:06.968', 6, '2025-09-09 16:20:07.025');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '6:186:OTRO', '186', 'HALLIBURTON LATIN AMERICA S.R.L. (Sucursal Bolivia).', 'OTRO', NULL, 0, 10.00, -130.00, '2025-09-09 16:20:06.968', 6, '2025-09-09 16:20:07.025');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '7:118:OTRO', '118', 'NACIONAL SEGUROS PATRIMONIALES Y FIANZAS S.A.', 'OTRO', '--', 1, 619.00, -3500.00, '2025-09-09 16:21:03.950', 7, '2025-09-09 16:21:04.007');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '7:221:PAGO RECIBIDO', '221', 'CORSAN CORVIAM CONSTRUCCION S.A.', 'PAGO RECIBIDO', '', 1, 619.00, -28469.54, '2025-09-09 16:21:03.950', 7, '2025-09-09 16:21:04.007');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '7:407:OTRO', '407', 'FIDES MATER TELEVISION S.R.L', 'OTRO', '--', 1, 619.00, -192.00, '2025-09-09 16:21:03.950', 7, '2025-09-09 16:21:04.007');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '7:629:OTRO', '629', 'AON CORPORATION', 'OTRO', '--', 1, 619.00, -62640.00, '2025-09-09 16:21:03.950', 7, '2025-09-09 16:21:04.007');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '8:1066:FACTURA', '1066', 'Laboratorio Farmacéutico LAMOSAN CIA. LTDA.', 'FACTURA', '--', 1, 6.00, 2436.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '8:1066:NOTA DEBITO', '1066', 'Laboratorio Farmacéutico LAMOSAN CIA. LTDA.', 'NOTA DEBITO', 'DN', 1, 2.00, 2978.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '8:1079:FACTURA', '1079', 'LOGISTICS BUSINESS SERVICES S.R.L.', 'FACTURA', '--', 4, 6.00, 54636.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '8:1079:NOTA DEBITO', '1079', 'LOGISTICS BUSINESS SERVICES S.R.L.', 'NOTA DEBITO', 'DN', 3, 30.00, 7445.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '8:1139:NOTA DEBITO', '1139', 'Zeal Healthcare S.P.A.', 'NOTA DEBITO', 'DN', 3, 120.00, 9127.20, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(488, '7:512:FACTURA', '512', 'COSIN LTDA', 'FACTURA', '--', 1, 619.00, 20880.00, '2025-09-09 16:21:03.950', 7, '2025-09-09 16:21:04.007');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '8:398:OTRO', '398', 'COMERCIALIZADORA IMMUNOTEC BOLIVIA S.A.', 'OTRO', NULL, 0, 345.00, -943.36, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(NULL, '8:599:PAGO RECIBIDO', '599', '3M COMPANY', 'PAGO RECIBIDO', '', 1, 29.00, -4393.01, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(762, '8:341:FACTURA', '341', 'MEDTRONIC LOGISTICS LLC', 'FACTURA', '--', 14, 90.00, 327107.77, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(404, '8:398:FACTURA', '398', 'COMERCIALIZADORA IMMUNOTEC BOLIVIA S.A.', 'FACTURA', '--', 5, 78.00, 16704.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(759, '8:406:FACTURA', '406', 'ACTIVZBOLIVIA SRL', 'FACTURA', '--', 1, 1.00, 2088.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(764, '8:451:FACTURA', '451', 'PRODUCTOS DE CUIDADO PERSONAL Y DE LA SALUD DE BOLIVIA S.R.L.', 'FACTURA', '--', 7, 27.00, 13988.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(763, '8:452:FACTURA', '452', 'Perfumería Francesa (Bolivia)', 'FACTURA', '--', 6, 78.00, 12528.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(758, '8:599:FACTURA', '599', '3M COMPANY', 'FACTURA', '--', 30, 275.00, 256000.96, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(737, '8:957:FACTURA', '957', 'Industrias Alimenticias Colombina de Bolivia S.A.', 'FACTURA', '--', 1, 6.00, 3062.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(762, '8:341:NOTA DEBITO', '341', 'MEDTRONIC LOGISTICS LLC', 'NOTA DEBITO', 'DN', 7, 301.00, 10808.34, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(404, '8:398:NOTA DEBITO', '398', 'COMERCIALIZADORA IMMUNOTEC BOLIVIA S.A.', 'NOTA DEBITO', 'DN', 2, 30.00, 1265.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(759, '8:406:NOTA DEBITO', '406', 'ACTIVZBOLIVIA SRL', 'NOTA DEBITO', 'DN', 1, 7.00, 124.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(758, '8:599:NOTA DEBITO', '599', '3M COMPANY', 'NOTA DEBITO', 'DN', 5, 91.00, 13236.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(667, '8:836:NOTA DEBITO', '836', 'BLENASTOR', 'NOTA DEBITO', 'DN', 1, 261.00, 1384.40, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');
INSERT INTO public.sync_clients_mora
(id, pk_redis, card_code, card_name, description, doc_sub_type, cant_tipo, cant_dias, saldo, created_at, business_unit_id, sync_updated_at)
VALUES(737, '8:957:NOTA DEBITO', '957', 'Industrias Alimenticias Colombina de Bolivia S.A.', 'NOTA DEBITO', 'DN', 2, 30.00, 682.00, '2025-09-09 16:22:10.525', 8, '2025-09-09 16:22:10.592');

-- Índices útiles (opcionales)
CREATE INDEX IF NOT EXISTS idx_sync_clients_mora_card_code ON public.sync_clients_mora(card_code);
CREATE INDEX IF NOT EXISTS idx_sync_clients_mora_description ON public.sync_clients_mora(description);
CREATE INDEX IF NOT EXISTS idx_sync_clients_mora_bu_desc_ccode_updated
ON public.sync_clients_mora (business_unit_id, description, card_code, sync_updated_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS public.sync_clients_mora;
-- +goose StatementEnd
