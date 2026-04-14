-- +goose Up
CREATE TABLE IF NOT EXISTS auth_sources (
    id                   BIGSERIAL PRIMARY KEY,
    name                 TEXT        NOT NULL,   -- Ej: "SAP Login Prod"
    type                 TEXT        NOT NULL,          -- Ej: "rest", "graphql"
    url                  TEXT        NOT NULL,          -- Base URL (sin path)
    method               TEXT        NOT NULL,          -- POST, GET, etc.
    path                 TEXT        NOT NULL,          -- "/b1s/v1/Login"

    -- Guardaremos el CIPHERTEXT (AES-GCM) como TEXT
    headers              TEXT,                          -- ciphertext (enc:v1:...)
    body                 TEXT,                          -- ciphertext (enc:v1:...)

    cookie_name          TEXT,
    token_field          TEXT,
    expires_in_seconds   INTEGER,
    tls_insecure         BOOLEAN     NOT NULL DEFAULT FALSE,
    default_content_type TEXT,

    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO public.auth_sources
(id, "name", "type", url, "method", "path", headers, body, cookie_name, token_field, expires_in_seconds, tls_insecure, default_content_type, created_at, updated_at)
VALUES(4, 'TM', 'rest', 'https://apinewtm.com', 'POST', '/api/auth/token', 'enc:v1:3IMeewuj0O0xcwxZ:H51N66XsBUYD9LHk9CkMSkj7uS9IPP6YVukyHSYQo4In1e+ZQ3Yg2/jH68sIaHXHyR8DphaVW4ulE9KjNhvne5/rRJHKKY2pseTQU9dHHafpsMsRw9OBXSCzif3S3JHmlwlBnSiNb4ppuy4i19c+HuefrWiFJVYjM0A2o+IKpRVU4PIQKw/BaJpEByncoKhOxiq/MNmplVdQWHHzNTTovcfJcU7uDqU2FcNSj51w3udwCz7yPphbBcCRgxxL0CpbS1AuqBg4JyMq6Tp/ieopUrC1eLZzc+gne+Q1XA2XQGT9LBjnGgeOPZufLFNroababDwSW8+34C4saG1R8eNncp4fWLDzniIFgc9iGNrm7oE3', 'enc:v1:mHeVvSKNPmqGPqF5:1LCCnGUTvsO8spSteTQDjSM3FJVoCUAavvPxsVGIlUv+TNcwy+61tscVhBqMyfww36auBFyG1NUsi17RGXPejgi24s2rhswcaov15IyvKQ==', NULL, 'token', NULL, false, 'application/json', '2025-09-12 09:55:29.913', '2025-09-12 09:55:29.913');
INSERT INTO public.auth_sources
(id, "name", "type", url, "method", "path", headers, body, cookie_name, token_field, expires_in_seconds, tls_insecure, default_content_type, created_at, updated_at)
VALUES(3, 'TM_PRUEBA', 'rest', 'https://tmgraphqlapi.com', 'POST', '/api/auth/token', 'enc:v1:3IMeewuj0O0xcwxZ:H51N66XsBUYD9LHk9CkMSkj7uS9IPP6YVukyHSYQo4In1e+ZQ3Yg2/jH68sIaHXHyR8DphaVW4ulE9KjNhvne5/rRJHKKY2pseTQU9dHHafpsMsRw9OBXSCzif3S3JHmlwlBnSiNb4ppuy4i19c+HuefrWiFJVYjM0A2o+IKpRVU4PIQKw/BaJpEByncoKhOxiq/MNmplVdQWHHzNTTovcfJcU7uDqU2FcNSj51w3udwCz7yPphbBcCRgxxL0CpbS1AuqBg4JyMq6Tp/ieopUrC1eLZzc+gne+Q1XA2XQGT9LBjnGgeOPZufLFNroababDwSW8+34C4saG1R8eNncp4fWLDzniIFgc9iGNrm7oE3', 'enc:v1:mHeVvSKNPmqGPqF5:1LCCnGUTvsO8spSteTQDjSM3FJVoCUAavvPxsVGIlUv+TNcwy+61tscVhBqMyfww36auBFyG1NUsi17RGXPejgi24s2rhswcaov15IyvKQ==', NULL, 'token', NULL, false, 'application/json', '2025-09-12 09:55:29.913', '2025-09-12 09:55:29.913');
INSERT INTO public.auth_sources
(id, "name", "type", url, "method", "path", headers, body, cookie_name, token_field, expires_in_seconds, tls_insecure, default_content_type, created_at, updated_at)
VALUES(2, 'SBOEMBASRL', 'rest', 'https://200.105.166.26:50000', 'POST', '/b1s/v1/Login', 'enc:v1:1gbT0jyA41nOKPf+:BdePfEWur4h08DAiEhctJ+OFMze6ivy58Eo9Bt2zRp/z3tNcoo+dGOmVSzp9NFMzjWnHxzOlVXX38IUWzmvC/ZuVf7Nzb90nd/ZviJQcxA==', 'enc:v1:hx7iRrpVwEaHY1q/:vAu79hOaHEWvTukC0V55/35yPM7vrSWHoWPynE2qMP8L7NeVOr9FaQHmy/daeD0uk+XfVTOzPlnlBGdYNxhOU8IiXe6ChCSp5uG7h4a2PucmHfXX5w==', NULL, 'SessionId', NULL, true, NULL, '2025-09-12 10:01:03.465', '2025-09-12 10:32:07.465');
INSERT INTO public.auth_sources
(id, "name", "type", url, "method", "path", headers, body, cookie_name, token_field, expires_in_seconds, tls_insecure, default_content_type, created_at, updated_at)
VALUES(6, 'SBOEMBAPROD', 'rest', 'https://200.105.166.26:50000', 'POST', '/b1s/v1/Login', 'enc:v1:IgRYRYiSuhoEswJF:3FiS0hzqnB3Gr+lVWbj/qFL9SHDr88+ThuO6JcxNawAK2WeDlBPEHo4/7S+GW48cccaCGms3HcdpW4LCtS4eHOVKQqcoxhTkbDqnw1/dcA==', 'enc:v1:Yb/q/MsIO6B86+x1:H2Y8Be0nCr+4JAityOcnJ8C69v9iLSanpFSucOYSfCget6o+065XhjmaNtTKpYyn3dM83EwUVUV/Pmof3nwoWZ14tlZu1RfQeJYjRBDm1lQhXFYGiG0=', NULL, 'SessionId', NULL, true, NULL, '2025-09-12 10:02:47.809', '2025-09-12 10:33:19.068');
INSERT INTO public.auth_sources
(id, "name", "type", url, "method", "path", headers, body, cookie_name, token_field, expires_in_seconds, tls_insecure, default_content_type, created_at, updated_at)
VALUES(5, 'SBOEMBANEG', 'rest', 'https://200.105.166.26:50000', 'POST', '/b1s/v1/Login', 'enc:v1:Lqggt1tTZ5kzMMVr:gdGm9KWVddNU95ARDmH+8GOjPZaUG1nPfPvdlDhIiGAgxQ7Jwg38+BYGNWogqGU+AfnvfXssQ2JLS2GPp6YMf3N4sauaX1tzSXZxAyKdKg==', 'enc:v1:16OtP7dZCovsknAG:BpAcyo+FZ5pM+fe2Oxo3fH/OhUtXmrv5kAxf98WG9I1aBo4NGrW8c5fc4mNFWKetSgMGhLI/RArEikyCxnSYJKmV1SwWHhULr/DWyPAUEuLWF7/mVg==', NULL, 'SessionId', NULL, true, NULL, '2025-09-12 10:02:00.152', '2025-09-12 10:33:28.491');
INSERT INTO public.auth_sources
(id, "name", "type", url, "method", "path", headers, body, cookie_name, token_field, expires_in_seconds, tls_insecure, default_content_type, created_at, updated_at)
VALUES(7, 'SBOMBLITIGIOS', 'rest', 'https://200.105.166.26:50000', 'POST', '/b1s/v1/Login', 'enc:v1:XAdfxMnfJ6mwHHqL:ziK2GwZ2CcEUKnmD/bgQmcFjhKsq7snOiYVv9uSYZBPx95MAcgKahwUJ9zGrOEIcEH7iAr4/PQW8EuUZRZrb1pjJWN4x0kZ6Ib9PF+KG5w==', 'enc:v1:MQ4i1cPZp7GW09wl:RJCfA597pHKC+o5FKrHb87umCFL+s+PK0wq/dYzdlLegAwKa2uO3s2JMtLOzrsV1aeGzsRB95GtQD6HCKsEZQiqjJY6Ec1WPJYmqruFeMcD0gHhSxLKIBQ==', NULL, 'SessionId', NULL, true, NULL, '2025-09-12 10:25:27.503', '2025-09-12 10:33:37.530');
INSERT INTO public.auth_sources
(id, "name", "type", url, "method", "path", headers, body, cookie_name, token_field, expires_in_seconds, tls_insecure, default_content_type, created_at, updated_at)
VALUES(8, 'SBOMBREGULATORIOS', 'rest', 'https://200.105.166.26:50000', 'POST', '/b1s/v1/Login', 'enc:v1:w0ox0JusShJj38L0:X35KBi7uWQgA7KVcDl6apdYjL9bOoB7JeJbIz3OzOUwmjEd/B3GCCUl6iylqLLjCJRj1+MAJ1RgT7tcr9C/cpgGhaZsL2fzaUchB38Z8VQ==', 'enc:v1:B8c3mh2kAoEblroH:tbW9QnBQZrBppcvOARBL8I/K/8CDXZdunq2WankFx8YH2GROb7MIb+nVFr/pd1bpy8Y+0VwJ6Icy+6lDi4vNjbheN3IwOQBwV4mgyVnv5kPlkHIGuglFqz8hjIQ=', NULL, 'SessionId', NULL, true, NULL, '2025-09-12 10:25:42.862', '2025-09-12 10:33:46.681');

INSERT INTO public.auth_sources
(id, "name", "type", url, "method", "path", headers, body, cookie_name, token_field, expires_in_seconds, tls_insecure, default_content_type, created_at, updated_at)
VALUES(1, 'PRB_TMEMBASRL', 'rest', 'https://200.105.166.26:50000', 'POST', '/b1s/v1/Login', 'enc:v1:jVZ5dj+JEKPcgH/G:OBjsHwkkItEE/HjPYNYdryP0C13rfD5yGh9m+6IGVluZZt+c6/PUBXZ444IpQHKUQ8Nl1/OSLeaGD/ka2zb33867unu2ZOicOF7H98kWuw==', 'enc:v1:eqGNHCCAX41PQmA9:E7X6ogIxZQgnKM+izFbirzw9UH2ffchamc1Id5FOE5Fp2hforzI8xBMeFgvvs0czheEMsnAipeMRCtJ5tY3pObqChzgUyMTnAKs4eXv1yGxNqSb2pib2Qw==', NULL, 'SessionId', NULL, true, NULL, '2025-09-30 02:15:01.263', '2025-09-30 02:15:01.263');



CREATE TABLE IF NOT EXISTS auth_logs (
    id             BIGSERIAL PRIMARY KEY,
    source_id      BIGINT REFERENCES auth_sources(id) ON DELETE SET NULL,
    status_code    INTEGER,
    response_body  TEXT,
    error_message  TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_auth_sources_name ON auth_sources (name);

-- función + trigger para updated_at
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $BODY$
BEGIN
  NEW.updated_at := now();
  RETURN NEW;
END;
$BODY$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_auth_sources_updated_at ON auth_sources;
CREATE TRIGGER trg_auth_sources_updated_at
BEFORE UPDATE ON auth_sources
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trg_auth_sources_updated_at ON auth_sources;
DROP FUNCTION IF EXISTS set_updated_at();
-- +goose StatementEnd

DROP TABLE IF EXISTS auth_logs;
DROP TABLE IF EXISTS auth_sources;
