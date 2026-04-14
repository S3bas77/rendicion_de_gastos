-- +goose Up
-- +goose StatementBegin
UPDATE public.parametros
SET
  descripcion   = 'Configuración de syncronización TM proyectos',
  valor         = '{
  "auth": {
    "gql": true,
    "method": "POST",
    "path": "/api/auth/token",
    "headers": {
      "Content-Type": "application/json",
      "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36",
      "origin": "https://azure-function.timemanagerweb.com",
      "Accept": "application/json",
      "tenant-name": "pruebas-dos"
    }
  },
  "service": {
    "gql": true,
    "method": "POST",
    "path": "/graphql/",
    "headers": {
      "Accept": "application/json",
      "Content-Type": "application/json",
      "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36",
      "origin": "https://azure-function.timemanagerweb.com",
      "tenant-name": "pruebas-dos"
    },
    "graphql": {
      "query": "query ($limit: Int, $orderBy: String, $orderDesc: Boolean, $page: Int) { BusinessMeta(limit: $limit, orderBy: $orderBy, orderDesc: $orderDesc, page: $page) { meta { hasNextPage hasPreviousPage limit next page pages previous total } rows { apply_procedures billable business_customer_code caseNumber closed_date confidential created_at discountAmount discountPercent displayName enableBusinessAllowedUsers expedient finishedDate fixRateValue fix_rate_value hourLimit hour_limit id internal_code isBillable limitAlert notes partialCharges partial_charges primary_external_code processing secondaryExternalCode secondary_external_code status statusMarking updated_at withIVA responsible { created_at daysAllow email enabled fullName id locale shortName superAdmin updated_at userType username } customer { id name primary_external_code company { id name } } practiceArea { id externalCode name } } } }",
      "root_field": "BusinessMeta",
      "row_field": "rows",
      "variables": {
        "limit": 100,
        "orderBy": "orderBy",
        "orderDesc": true,
        "page": 1
      },
      "pagination": {
        "enabled": true,
        "cursorField": "data.BusinessMeta.meta.next",
        "hasNextField": "data.BusinessMeta.meta.hasNextPage",
        "limitField": "variables.limit",
        "cursorParam": "page"
      }
    }
  },
  "persistencia": {
    "table": "public.sync_proyectos",
    "update_by": {
      "u_embaidtm": "id_tm",
      "code": "primary_external_code"
    },
    "batch_size": 100,
    "campo_sync": "sync_updated_at",
    "primary_key": "code",
    "soft_delete": {
      "enabled": false,
      "field": "sync_updated_at"
    },
    "static_fields": null,
    "fields": {
      "id_tm": "id",
      "display_name": "displayName",
      "primary_external_code": "primary_external_code",
      "responsible_id": "responsible.id",
      "responsible_email": "responsible.email",
      "responsible_fullname": "responsible.fullName",
      "practice_area_id": "practiceArea.id",
      "practice_area_code": "practiceArea.externalCode",
      "practice_area_name": "practiceArea.name",
      "estado_tm": "status",
      "descripcion_estado_tm": "statusMarking"
    }
  }
}',
  tipo          = 'string',
  editable      = '1',
  estado        = 'A',
  user_created  = 'admin'
WHERE grupo = 'SYNC'
  AND codigo = 'graphql_projects';
-- +goose StatementEnd