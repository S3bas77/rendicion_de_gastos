-- +goose Up
-- Crear secuencia y tabla

DROP SEQUENCE IF EXISTS parametros_id_seq;
DROP TABLE IF EXISTS parametros CASCADE;

CREATE SEQUENCE parametros_id_seq INCREMENT 1 START 1;

CREATE TABLE parametros (
  id            integer      NOT NULL DEFAULT nextval('parametros_id_seq'::regclass),
  grupo         varchar(100),
  codigo        varchar(100),
  descripcion   varchar(500),
  valor         text,
  tipo          varchar(50),
  editable      varchar(50),
  setting_key   varchar(50),
  setting_value varchar(50),
  estado        VARCHAR(1)   NOT NULL DEFAULT 'A',
  user_created  VARCHAR(255) NOT NULL,
  date_created  TIMESTAMPTZ    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  user_updated  VARCHAR(255),
  date_updated  TIMESTAMPTZ,
  CONSTRAINT PK_parametros PRIMARY KEY (id)
);

-- Insertar datos iniciales

INSERT INTO parametros
  (grupo, codigo, descripcion, valor, tipo, editable, estado, user_created)
VALUES
('EMAIL', 'notify_days_before_expiration', 'Días antes de la expiración para notificar', '3', 'int', 'true', 'A', 'admin'),
-- JWT
( 'JWT', 'jwt_secret', 'Secreto para firmar el JWT', 'supersecreto123!', 'string', 'true', 'A', 'admin'),
( 'JWT', 'jwt_algorithm', 'Algoritmo para firmar el token', 'HS256', 'string', 'true', 'A', 'admin'),
('JWT', 'jwt_expiration_minutes', 'Tiempo de expiración del token de acceso en minutos', '100', 'int', 'true', 'A', 'admin'),
( 'JWT', 'jwt_refresh_expiration_minutes', 'Tiempo de expiración del refresh token en minutos', '10080', 'int', 'true', 'A', 'admin'),
( 'JWT', 'jwt_issuer', 'Emisor del token JWT', 'mi-app-api', 'string', 'true', 'A', 'admin'),
( 'JWT', 'jwt_audience', 'Audiencia del token JWT', 'usuarios-mi-app', 'string', 'true', 'A', 'admin'),

-- AUTH
( 'AUTH', 'admin_role_code', 'Código del rol con permisos de administrador', 'admin', 'string', 'false', 'A', 'admin'),
( 'AUTH', 'user_role_code', 'Código del rol para usuarios comunes', 'user', 'string', 'false', 'A', 'admin'),

-- CONFIG_CLIENT
('CONFIG_CLIENT', 'dias_mora_maxima_cliente', 'Cantidad máxima de días de mora permitidos para clientes', '60', 'string', 'true', 'A', 'admin'),
('CONFIG_CLIENT', 'limite_monto_gasto_cliente_bs', 'Monto límite de gastos por cliente en bolivianos', '1000', 'string', 'true', 'A', 'admin'),
('CONFIG_CLIENT', 'limite_monto_registro_gasto_cliente_bs', 'Monto máximo permitido para registrar un gasto como cliente', '1000', 'string', 'true', 'A', 'admin'),
('CONFIG_CLIENT', 'limite_gasto_solicitante_cliente_bs', 'Monto máximo de gasto permitido por solicitante en nombre de cliente', '1000', 'string', 'true', 'A', 'admin'),

-- CONFIG_EMPLOYE
('CONFIG_EMPLOYE', 'limite_gasto_solicitante_empleado_bs', 'Monto máximo de gasto permitido por empleado solicitante', '1000', 'string', 'true', 'A', 'admin'),

-- CONFIG_MB
('CONFIG_MB', 'dias_fecha_rendicion_sistema', 'Cantidad máxima de días para una rendicion de gastos',                       '60', 'string', 'true', 'A', 'admin'),
('CONFIG_MB', 'dias_mora_maxima_sistema', 'Cantidad máxima de días de mora permitidos en el sistema',                       '60', 'string', 'true', 'A', 'admin'),
('CONFIG_MB', 'limite_aprobacion_gasto_bs', 'Límite superior para aprobación automática de gastos',                         '5000', 'string', 'true', 'A', 'admin'),
('CONFIG_MB', 'dias_limite_registro_gasto', 'Número máximo de días para registrar un gasto desde su emisión',               '5', 'string', 'true', 'A', 'admin'),
('CONFIG_MB', 'monto_aprobacion_automatica_max_bs', 'Monto máximo para aprobación automática sin intervención de Gerencia', '2000', 'string', 'true', 'A', 'admin'),
('CONFIG_MB', 'plazo_dias_presentacion_rendicion', 'Plazo máximo en días para realizar una rendición',                      '1', 'string', 'true', 'A', 'admin'),


-- CONFIG_EXPENSE_TYPE
('CONFIG_EXPENSE_TYPE', 'expense_type_reembolsable', 'Tipo de gasto para cliente', 'Reembolsable', 'string', 'true', 'A', 'admin'),
('CONFIG_EXPENSE_TYPE', 'expense_type_no_reembolsable', 'Tipo de gasto para empleados', 'NoReembolsable', 'string', 'true', 'A', 'admin'),

-- CONFIG_PRIORITY
('CONFIG_PRIORITY', 'priority_low', 'Prioridad baja', 'Baja', 'string', 'true', 'A', 'admin'),
('CONFIG_PRIORITY', 'priority_medium', 'Prioridad media', 'Media', 'string', 'true', 'A', 'admin'),
('CONFIG_PRIORITY', 'priority_high', 'Prioridad alta', 'Alta', 'string', 'true', 'A', 'admin'),

-- CONFIG_CODE_FORM
('CONFIG_CODE_FORM', 'S', 'Formato de codigo para solicitud', '#UN#-#MODYY#-S-#SEQ#', 'string', 'true', 'A', 'admin'),
('CONFIG_CODE_FORM', 'R', 'Formato de codigo para rendiciones', '#UN#-#MODYY#-R-#SEQ#', 'string', 'true', 'A', 'admin'),

-- SYNC
('SYNC','graphql_employee','Configuración de sincronización de empleados TM.','{
	"auth": {
		"method": "POST",
		"path": "/api/auth/token",
		"headers": {
			"Content-Type": "application/json",
			"User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36",
			"origin": "https://azure-function.timemanagerweb.com",
			"Accept": "application/json",
			"tenant-name": "emba"
		},
		"gql": true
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
			"tenant-name": "emba"
		},
		"graphql": {
			"query": "query ($limit: Int, $orderBy: String, $orderDesc: Boolean, $page: Int) {\n  Users(limit: $limit, order_by: $orderBy, order_dir: $orderDesc, page: $page) {\n    meta {\n      hasNextPage\n      hasPreviousPage\n      limit\n      next\n      page\n      pages\n      previous\n      total\n    }\n    users {\n      created_at\n      daysAllow\n      email\n      enabled\n      fullName\n      id\n      locale\n      shortName\n      superAdmin\n      updated_at\n      userType\n      username\n    }\n  }\n}",
			"root_field": "Users",
			"row_field": "users",
			"variables": {
				"limit": 100,
				"orderBy": "orderBy",
				"orderDesc": true,
				"page": 1
			},
			"pagination": {
				"enabled": true,
				"cursorField": "data.Users.meta.next",
				"hasNextField": "data.Users.meta.hasNextPage",
				"limitField": "limit",
				"cursorParam": "page"
			}
		}
	},
	"persistencia": {
		"table": "public.sync_bp_employee",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",
		"fields": {
			"pk_redis": "id",
                         "card_code": "id",
			"card_name": "fullName",
			"email_address": "email"
		},
		"static_fields": {
			"id_business_units": 0
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		},
		"stringify_fields": [
			"pk_redis",
                         "card_code"
		]
	}
}','string','true','A','admin'),
('SYNC','rest_employees','Configuración de sincronización de empleados SAP.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,FederalTaxID,Currency,CardType,GroupCode,Phone1,Cellular,EmailAddress,Industry,DebitorAccount,Properties1,Properties2,Properties3,U_ClienPadre,U_EMBAIDTM,Valid,Frozen",
				"$filter": "GroupCode eq 104"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_employee",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
                "primary_key_name": "pk_redis",                  
                "primary_key_concat": ["id_business_units", "card_code"], 
                "primary_key_separator": ":",
		"fields": {
			"card_code": "CardCode",
			"card_name": "CardName",
			"card_foreign_name": "CardForeignName",
			"federal_tax_id": "FederalTaxID",
			"currency": "Currency",
			"card_type": "CardType",
			"group_code": "GroupCode",
			"phone1": "Phone1",
			"cellular": "Cellular",
			"email_address": "EmailAddress",
			"industry": "Industry",
			"debitor_account": "DebitorAccount",
			"properties1": "Properties1",
			"properties2": "Properties2",
			"properties3": "Properties3",
			"u_clien_padre": "U_ClienPadre",
			"u_embaidtm": "U_EMBAIDTM",
			"valid": "Valid",
			"frozen": "Frozen"
		},
		"static_fields": {
			"id_business_units": 2
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','cron_config','Configuración cron de syncronización.','{
  "crons": [
    {
      "nombre": "sync_business_partners_sboembasrl",
      "unidad_negocio": {
        "company_name": "PROD",
        "company_db": "SBOEMBASRL"
      },
      "configuracion": {
        "ejecucion": "25 16 * * *",
        "proceso": [
            "parametros:rest_projects",
             "parametros:rest_clients",
             "parametros:rest_clients_mora",
             "parametros:rest_employees",
             "parametros:rest_suppliers"
        ],
        "enabled": true
      }
    },
    {
      "nombre": "sync_business_partners_sboembaneg",
      "unidad_negocio": {
        "company_name": "PROD",
        "company_db": "SBOEMBANEG"
      },
      "configuracion": {
        "ejecucion": "25 16 * * *",
        "proceso": [
            "parametros:rest_projects_sboembaneg",
             "parametros:rest_clients_sboembaneg",
             "parametros:rest_clients_mora_sboembaneg",
             "parametros:rest_employees_sboembaneg",
             "parametros:rest_suppliers_sboembaneg"
        ],
        "enabled": true
      }
    },
	{
      "nombre": "sync_business_partners_sboembaprod",
      "unidad_negocio": {
        "company_name": "PROD",
        "company_db": "SBOEMBAPROD"
      },
      "configuracion": {
        "ejecucion": "25 16 * * *",
        "proceso": [
            "parametros:rest_projects_sboembaprod",
             "parametros:rest_clients_sboembaprod",
             "parametros:rest_clients_mora_sboembaprod",
             "parametros:rest_employees_sboembaprod",
             "parametros:rest_suppliers_sboembaprod"
        ],
        "enabled": true
      }
    },
	{
      "nombre": "sync_business_partners_sbomblitigios",
      "unidad_negocio": {
        "company_name": "PROD",
        "company_db": "SBOMBLITIGIOS"
      },
      "configuracion": {
        "ejecucion": "25 16 * * *",
        "proceso": [
            "parametros:rest_projects_sbomblitigios",
             "parametros:rest_clients_sbomblitigios",
             "parametros:rest_clients_mora_sbomblitigios",
             "parametros:rest_employees_sbomblitigios",
             "parametros:rest_suppliers_sbomblitigios"
        ],
        "enabled": true
      }
    },
	{
      "nombre": "sync_business_partners_sbombregulatorios",
      "unidad_negocio": {
        "company_name": "PROD",
        "company_db": "SBOMBREGULATORIOS"
      },
      "configuracion": {
        "ejecucion": "25 16 * * *",
        "proceso": [
            "parametros:rest_projects_sbombregulatorios",
             "parametros:rest_clients_sbombregulatorios",
             "parametros:rest_clients_mora_sbombregulatorios",
             "parametros:rest_employees_sbombregulatorios",
             "parametros:rest_suppliers_sbombregulatorios"
        ],
        "enabled": true
      }
    },
    {
      "nombre": "sync_graphql",
      "unidad_negocio": {
        "company_name": "TM_PROD",
        "company_db": "TM"
      },
      "configuracion": {
        "ejecucion": "27 16 * * *",
        "proceso": [
           "parametros:graphql_projects",
           "parametros:graphql_clients",
           "parametros:graphql_employee"
        ],
        "enabled": true
      }
    }
  ]
}
','string','true','A','admin'),
('SYNC','clients_logs_enabled_triggers','Habilitar el registro de logs de los triggers.','true','string','true','A','admin'),
('SYNC','clients_target_bu','Unidad de negocio por defecto para obtener los valores.','2','int','true','A','admin'),
('SYNC','rest_clients','Configuración de sincronización de clientes SAP.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,U_EXX_FE_CodDocIden,FederalTaxID,Country,City,DebitorAccount,Valid,U_EMBAIDTM,Phone1,Cellular,Currency,EmailAddress",
				"$filter": "GroupCode eq 100 or GroupCode eq 103"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_clients",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
        "primary_key_name": "pk_redis",                  
        "primary_key_concat": ["business_unit_id", "card_code"], 
        "primary_key_separator": ":",
		"fields": {
                        "u_embaidtm": "U_EMBAIDTM",
			"card_code": "CardCode",
			"legal_name": "CardName",
			"trade_name": "CardForeignName",
			"id_doc_type": "U_EXX_FE_CodDocIden",
			"id_number": "FederalTaxID",
			"country": "Country",
			"city": "City",
			"debtor_account": "DebitorAccount",
			"status": "Valid",
                         "phone_number": "Phone1",
                         "cellular": "Cellular",
                         "email_address": "EmailAddress"
		},
		"static_fields": {
			"business_unit_id": 2
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','graphql_clients','Configuración de sincronización de clientes TM.','{
  "auth": {
    "gql": true,
    "method": "POST",
    "path": "/api/auth/token",
    "headers": {
      "Content-Type": "application/json",
      "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36",
      "origin": "https://azure-function.timemanagerweb.com",
      "Accept": "application/json",
      "tenant-name": "emba"
    }
  },
  "service": {
    "gql": true,
    "method": "POST",
    "path": "/graphql/",
    "headers": {
      "Content-Type": "application/json",
      "Accept": "application/json",
      "User-Agent": "Mozilla/5.0 (X11; Linux x86_64)",
      "origin": "https://azure-function.timemanagerweb.com",
      "tenant-name": "emba"
    },
    "graphql": {
      "query": "query ($limit: Int, $orderBy: String, $orderDesc: Boolean, $page: Int) {\n  CustomersMeta(limit: $limit, orderBy: $orderBy, orderDesc: $orderDesc, page: $page) {\n    meta {\n      hasNextPage\n      hasPreviousPage\n      limit\n      next\n      page\n      pages\n      previous\n      total\n    }\n    rows {\n      id\n      code\n      number\n      color\n      name\n      trade_name\n      displayName\n      email\n      phone\n      address\n      city\n      state\n      country\n      postal_code\n      nit\n      primary_external_code\n      status\n      statusMarking\n      billingLimitDate\n      recepctionLimitDate\n      dmsIntegration\n      cmrRequiredDocuments\n      cmrPayTms\n      enabled\n      created_at\n      updated_at\n      valueTax\n      withIva\n      paymentDays\n      national\n      enterpriseGroup\n      responsiblePartner {\n        id\n        username\n        email\n        fullName\n        shortName\n        locale\n        userType\n        superAdmin\n        enabled\n        created_at\n        updated_at\n        daysAllow\n      }\n      contacts {\n        id\n        displayName\n        externalCode\n        contactName\n        contactEmail\n        contactPhone\n        contactCellphone\n        contactPosition\n        address\n        city\n        country\n        sendBill\n        notes\n        createdAt\n        contactType { id contactType }\n      }\n    }\n  }\n}",
      "root_field": "CustomersMeta",
      "row_field": "rows",
      "variables": {
        "limit": 100,
        "orderBy": "orderBy",
        "orderDesc": true,
        "page": 1
      },
      "pagination": {
        "enabled": true,
        "cursorField": "data.CustomersMeta.meta.next",
        "hasNextField": "data.CustomersMeta.meta.hasNextPage",
        "limitField": "limit",
        "cursorParam": "page"
      }
    }
  },
  "persistencia": {
    "table": "public.sync_bp_clients",
    "update_by": {
      "u_embaidtm": "u_embaidtm",
      "card_code": "card_code"
    },
    "batch_size": 100,
    "campo_sync": "sync_updated_at",
    "primary_key": "id",
    "soft_delete": {
      "enabled": false,
      "field": "sync_updated_at"
    },
    "fields": {
      "u_embaidtm": "id",
      "card_code": "primary_external_code",
      "contact_name": "contacts[0].contactName",
      "contact_email": "contacts[0].contactEmail",
      "nit_tm": "nit"
    }
  }
}
','string','true','A','admin'),
('SYNC','employees_logs_enabled_triggers','Enciende/apaga el registro en la tabla de logs del trigger (sync_bp_employee_trg_log).','true','string','true','A','admin'),
('SYNC','employees_tm_bu_value','Identifica la unidad de negocio “TM” (las filas de staging con este BU se tratan como fuente TM y no como SAP).','0','int','true','A','admin'),
('SYNC','employees_sap_target_bu','BU SAP preferido para tomar los datos “fuente SAP”. Si no hay fila en ese BU, se usa fallback a la “mejor” disponible (más reciente entre las ≥ mínimo SAP).','2','int','true','A','admin'),
('SYNC','employees_sync_user','Usuario de auditoría que se guardará en user_created/user_updated en la tabla employees durante el UPSERT.','sync_trigger','string','true','A','admin'),
('SYNC','employees_sap_bu_min','Límite inferior de BU para considerar una fila como SAP. La búsqueda SAP se hace con id_business_units >= valor (excluyendo el TM).','2','int','true','A','admin'),
('SYNC','suppliers_target_bu','BU por defecto para suppliers','2','int','1','A','admin'),
('SYNC','suppliers_logs_enabled_triggers','Logs de trigger suppliers','true','bool','1','A','admin'),
('SYNC','projects_logs_enabled_triggers','Logs de trigger projets','true','bool','1','A','admin'),
('SYNC','projects_target_bu','BU por defecto para projects','2','bool','1','A','admin'),
('SYNC','rest_suppliers','Configuración de syncronización SAP proveedores.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,FederalTaxID,Currency,CardType,GroupCode,Phone1,Cellular,EmailAddress,Industry,DebitorAccount,Properties1,Properties2,Properties3,U_ClienPadre,U_EMBAIDTM,Valid,Frozen",
				"$filter": "GroupCode eq 101 or GroupCode eq 102"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_suppliers",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
                "primary_key_name": "pk_redis",                  
                "primary_key_concat": ["id_business_units", "card_code"], 
                "primary_key_separator": ":",
		"fields": {
			"card_code": "CardCode",
			"card_name": "CardName",
			"card_foreign_name": "CardForeignName",
			"federal_tax_id": "FederalTaxID",
			"currency": "Currency",
			"card_type": "CardType",
			"group_code": "GroupCode",
			"phone1": "Phone1",
			"cellular": "Cellular",
			"email_address": "EmailAddress",
			"industry": "Industry",
			"debitor_account": "DebitorAccount",
			"properties1": "Properties1",
			"properties2": "Properties2",
			"properties3": "Properties3",
			"u_clien_padre": "U_ClienPadre",
			"u_embaidtm": "U_EMBAIDTM",
			"valid": "Valid",
			"frozen": "Frozen"
		},
		"static_fields": {
			"id_business_units": 2
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','1','A','admin'),
('SYNC','rest_projects','Syncronización de configuración SAP proyectos','{
  "auth": {
    "gql": false,
    "method": "POST",
    "path": "/b1s/v1/Login",
    "headers": {
      "Content-Type": "application/json"
    },
    "rest": {
      "body": null
    },
    "graphql": null
  },
  "service": {
    "gql": false,
    "method": "GET",
    "path": "/b1s/v1/Projects",
    "headers": {
      "Content-Type": "application/json"
    },
    "rest": {
      "body": null,
      "query": {
        "$select": "Code,Name,ValidFrom,ValidTo,Active,U_Reembol, U_Factur, U_MonedaTarifa, U_TarPlana, U_Idioma, U_Y, U_MontoFijo, U_Comentarios, U_Estado, U_ClienCode, U_ClienNom, U_FormaCobro, U_FechaCreacionP, U_AreaProyecto, U_AbogadoEncargado, U_Tarifa, U_HorasRetainer, U_REGIONAL, U_EMBAIDTM, U_Gasto_Reembolsable, U_Incluye_IVA, U_MonedaProyecto, U_Soc_Responsable, U_Tipo_Honorario, U_CodAnterior, U_SUCURSAL"
      },
      "pagination": {
        "enabled": true,
        "skip": 0,
        "top": 20
      }
    },
    "graphql": null
  },
  "persistencia": {
    "table": "public.sync_proyectos",
    "batch_size": 100,
    "campo_sync": "sync_updated_at",
    "primary_key": "pk_redis",                       
    "primary_key_name": "pk_redis",                  
    "primary_key_concat": ["id_business_units", "code"], 
    "primary_key_separator": ":",
    "fields": {
      "code": "Code",
      "name": "Name",
      "valid_from": "ValidFrom",
      "valid_to": "ValidTo",
      "active": "Active",
      "u_reembol": "U_Reembol",
      "u_factur": "U_Factur",
      "u_moneda_tarifa": "U_MonedaTarifa",
      "u_tar_plana": "U_TarPlana",
      "u_idioma": "U_Idioma",
      "u_y": "U_Y",
      "u_monto_fijo": "U_MontoFijo",
      "u_comentarios": "U_Comentarios",
      "u_estado": "U_Estado",
      "u_clien_code": "U_ClienCode",
      "u_clien_nom": "U_ClienNom",
      "u_forma_cobro": "U_FormaCobro",
      "u_fecha_creacion_p": "U_FechaCreacionP",
      "u_area_proyecto": "U_AreaProyecto",
      "u_abogado_encargado": "U_AbogadoEncargado",
      "u_tarifa": "U_Tarifa",
      "u_horas_retainer": "U_HorasRetainer",
      "u_regional": "U_REGIONAL",
      "u_embaidtm": "U_EMBAIDTM",
      "u_gasto_reembolsable": "U_Gasto_Reembolsable",
      "u_incluye_iva": "U_Incluye_IVA",
      "u_moneda_proyecto": "U_MonedaProyecto",
      "u_soc_responsable": "U_Soc_Responsable",
      "u_tipo_honorario": "U_Tipo_Honorario",
      "u_cod_anterior": "U_CodAnterior",
      "u_sucursal": "U_SUCURSAL"
    },
    "static_fields": {
      "id_business_units": 2
    },
    "soft_delete": {
      "field": "sync_updated_at",
      "enabled": false
    }
  }
}','string','1','A','admin'),
('SYNC','graphql_projects','Configuración de syncronización TM proyectos','{
  "auth": {
    "gql": true,
    "method": "POST",
    "path": "/api/auth/token",
    "headers": {
      "Content-Type": "application/json",
      "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36",
      "origin": "https://azure-function.timemanagerweb.com",
      "Accept": "application/json",
      "tenant-name": "emba"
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
      "tenant-name": "emba"
    },
    "graphql": {
      "query": "query ($limit: Int, $orderBy: String, $orderDesc: Boolean, $page: Int) { BusinessMeta(limit: $limit, orderBy: $orderBy, orderDesc: $orderDesc, page: $page) { meta { hasNextPage hasPreviousPage limit next page pages previous total } rows { apply_procedures billable business_customer_code caseNumber closed_date confidential created_at discountAmount discountPercent displayName enableBusinessAllowedUsers expedient finishedDate fixRateValue fix_rate_value hourLimit hour_limit id internal_code isBillable limitAlert notes partialCharges partial_charges primary_external_code processing secondaryExternalCode secondary_external_code status statusMarking updated_at withIVA responsible { created_at daysAllow email enabled fullName id locale shortName superAdmin updated_at userType username } customer { id name primary_external_code company { id name } } practiceArea { id externalCode name } subArea { id description } } } }",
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
	  "id_subarea_tm": "subArea.id",
      "subarea_description": "subArea.description",
      "practice_area_code": "practiceArea.externalCode",
      "practice_area_name": "practiceArea.name"
    }
  }
}','string','1','A','admin'),
('EMAIL','EMAIL_LOGO_URL','URL del logo para emails','https://emba.com.bo/wp-content/uploads/2022/09/Group-207.png','STRING','S','A','admin'),
('EMAIL','EMAIL_LOGIN_URL','URL para botón de acceso','https://emba.myapps.bo','STRING','S','A','admin'),
('EMAIL','EMAIL_FOOTER_ADDRESS','Dirección para el pie del email','Av. Siempre Viva 123, La Paz','STRING','S','A','admin'),
('EMAIL','EMAIL_FOOTER_PHONE','Teléfono','(+591) 765-00000','STRING','S','A','admin'),
('EMAIL','EMAIL_FOOTER_EMAIL','Correo de contacto','soporte@tu-dominio.com','STRING','S','A','admin'),
('EMAIL','EMAIL_COLOR_HEADER_BG','Color de fondo header/footer','#cb131f','STRING','S','A','admin'),
('EMAIL','EMAIL_COLOR_ACCENT','Color acento (botón)','#cb131f','STRING','S','A','admin'),
('EMAIL','EMAIL_COLOR_FOOTER_TEXT','Color texto fuerte del footer','#ffffff','STRING','S','A','admin'),
('EMAIL','EMAIL_COLOR_FOOTER_MUTED','Color texto tenue del footer','#bfc6d1','STRING','S','A','admin'),
('EMAIL','EMAIL_COLOR_BODY_BG','Color de fondo general del email','#f4f6f8','STRING','S','A','admin'),
 (
    'JWT',                                     -- grupo
    'jwt_reset_secret',                        -- codigo
    'Clave secreta para firmar tokens de reset de contraseña', -- descripcion
    'D3f4u1tR3s3tS3cr3t!2025$Xx9',             -- valor (ejemplo, cámbialo por uno generado seguro)
    'STRING',                                  -- tipo
    'S',                                      -- editable (SI/NO según tu regla)
    'A',                                       -- estado (Activo)
    'system'                                   -- user_created
),
(
    'JWT',
    'jwt_reset_expiration_minutes',
    'Tiempo de expiración (minutos) para tokens de reset de contraseña',
    '30',                                      -- valor (ejemplo recomendado)
    'INTEGER',
    'S',
    'A',
    'system'
),
(
    'JWT',
    'password_reset_ttl_minutes',
    'TTL (min) del token de restablecimiento de contraseña',
    '30',                                      -- valor (ejemplo recomendado)
    'INTEGER',
    'S',
    'A',
    'system'
),
('JWT',
     'PASSWORD_RESET_URL',
     'URL base para el formulario de restablecimiento de contraseña',
     'https://emba.myapps.bo/reset-password',  -- cámbialo por tu dominio real
     'STRING',
     'S',
     'A',
     'system'),
('EMAIL', 'EMAIL_RESET_INTRO_TITLE', 'Título del correo de restablecimiento', 'Restablecer tu contraseña', 'STRING', 'S', 'A', 'system'),
('EMAIL', 'EMAIL_RESET_INTRO_TEXT', 'Texto introductorio del correo de restablecimiento', 'para continuar, haz clic en el siguiente botón.', 'STRING', 'S', 'A', 'system'),
('EMAIL', 'EMAIL_RESET_BUTTON_TEXT', 'Texto del botón de restablecimiento', 'Restablecer contraseña', 'STRING', 'S', 'A', 'system'),
('EMAIL', 'EMAIL_RESET_SECURITY_TEXT', 'Texto de seguridad en correo de restablecimiento', 'Si no solicitaste este cambio, ignora este mensaje.', 'STRING', 'S', 'A', 'system'),
('EMAIL', 'EMAIL_RESET_DISCLAIMER_TEXT', 'Texto legal/disclaimer en correo de restablecimiento', 'Este mensaje puede contener información confidencial. Si no eres el destinatario, elimina el correo y notifícanos.', 'STRING', 'S', 'A', 'system'),
('SYNC','rest_employees_sboembaneg','Configuración de sincronización de empleados SAP SBOEMBANEG.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,FederalTaxID,Currency,CardType,GroupCode,Phone1,Cellular,EmailAddress,Industry,DebitorAccount,Properties1,Properties2,Properties3,U_ClienPadre,U_EMBAIDTM,Valid,Frozen",
				"$filter": "GroupCode eq 104"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_employee",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
                "primary_key_name": "pk_redis",                  
                "primary_key_concat": ["id_business_units", "card_code"], 
                "primary_key_separator": ":",
		"fields": {
			"card_code": "CardCode",
			"card_name": "CardName",
			"card_foreign_name": "CardForeignName",
			"federal_tax_id": "FederalTaxID",
			"currency": "Currency",
			"card_type": "CardType",
			"group_code": "GroupCode",
			"phone1": "Phone1",
			"cellular": "Cellular",
			"email_address": "EmailAddress",
			"industry": "Industry",
			"debitor_account": "DebitorAccount",
			"properties1": "Properties1",
			"properties2": "Properties2",
			"properties3": "Properties3",
			"u_clien_padre": "U_ClienPadre",
			"u_embaidtm": "U_EMBAIDTM",
			"valid": "Valid",
			"frozen": "Frozen"
		},
		"static_fields": {
			"id_business_units": 5
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','rest_projects_sboembaneg','Configuración de sincronización de proyectos SAP SBOEMBANEG.','{
  "auth": {
    "gql": false,
    "method": "POST",
    "path": "/b1s/v1/Login",
    "headers": {
      "Content-Type": "application/json"
    },
    "rest": {
      "body": null
    },
    "graphql": null
  },
  "service": {
    "gql": false,
    "method": "GET",
    "path": "/b1s/v1/Projects",
    "headers": {
      "Content-Type": "application/json"
    },
    "rest": {
      "body": null,
      "query": {
        "$select": "Code,Name,ValidFrom,ValidTo,Active,U_Reembol, U_Factur, U_MonedaTarifa, U_TarPlana, U_Idioma, U_Y, U_MontoFijo, U_Comentarios, U_Estado, U_ClienCode, U_ClienNom, U_FormaCobro, U_FechaCreacionP, U_AreaProyecto, U_AbogadoEncargado, U_Tarifa, U_HorasRetainer, U_REGIONAL, U_EMBAIDTM, U_Gasto_Reembolsable, U_Incluye_IVA, U_MonedaProyecto, U_Soc_Responsable, U_Tipo_Honorario, U_CodAnterior, U_SUCURSAL"
      },
      "pagination": {
        "enabled": true,
        "skip": 0,
        "top": 20
      }
    },
    "graphql": null
  },
  "persistencia": {
    "table": "public.sync_proyectos",
    "batch_size": 100,
    "campo_sync": "sync_updated_at",
    "primary_key": "pk_redis",                       
    "primary_key_name": "pk_redis",                  
    "primary_key_concat": ["id_business_units", "code"], 
    "primary_key_separator": ":",
    "fields": {
      "code": "Code",
      "name": "Name",
      "valid_from": "ValidFrom",
      "valid_to": "ValidTo",
      "active": "Active",
      "u_reembol": "U_Reembol",
      "u_factur": "U_Factur",
      "u_moneda_tarifa": "U_MonedaTarifa",
      "u_tar_plana": "U_TarPlana",
      "u_idioma": "U_Idioma",
      "u_y": "U_Y",
      "u_monto_fijo": "U_MontoFijo",
      "u_comentarios": "U_Comentarios",
      "u_estado": "U_Estado",
      "u_clien_code": "U_ClienCode",
      "u_clien_nom": "U_ClienNom",
      "u_forma_cobro": "U_FormaCobro",
      "u_fecha_creacion_p": "U_FechaCreacionP",
      "u_area_proyecto": "U_AreaProyecto",
      "u_abogado_encargado": "U_AbogadoEncargado",
      "u_tarifa": "U_Tarifa",
      "u_horas_retainer": "U_HorasRetainer",
      "u_regional": "U_REGIONAL",
      "u_embaidtm": "U_EMBAIDTM",
      "u_gasto_reembolsable": "U_Gasto_Reembolsable",
      "u_incluye_iva": "U_Incluye_IVA",
      "u_moneda_proyecto": "U_MonedaProyecto",
      "u_soc_responsable": "U_Soc_Responsable",
      "u_tipo_honorario": "U_Tipo_Honorario",
      "u_cod_anterior": "U_CodAnterior",
      "u_sucursal": "U_SUCURSAL"
    },
    "static_fields": {
      "id_business_units": 5
    },
    "soft_delete": {
      "field": "sync_updated_at",
      "enabled": false
    }
  }
}','string','true','A','admin'),
('SYNC','rest_suppliers_sboembaneg','Configuración de sincronización de proveedores SAP SBOEMBANEG.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,FederalTaxID,Currency,CardType,GroupCode,Phone1,Cellular,EmailAddress,Industry,DebitorAccount,Properties1,Properties2,Properties3,U_ClienPadre,U_EMBAIDTM,Valid,Frozen",
				"$filter": "GroupCode eq 101 or GroupCode eq 102"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_suppliers",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
                "primary_key_name": "pk_redis",                  
                "primary_key_concat": ["id_business_units", "card_code"], 
                "primary_key_separator": ":",
		"fields": {
			"card_code": "CardCode",
			"card_name": "CardName",
			"card_foreign_name": "CardForeignName",
			"federal_tax_id": "FederalTaxID",
			"currency": "Currency",
			"card_type": "CardType",
			"group_code": "GroupCode",
			"phone1": "Phone1",
			"cellular": "Cellular",
			"email_address": "EmailAddress",
			"industry": "Industry",
			"debitor_account": "DebitorAccount",
			"properties1": "Properties1",
			"properties2": "Properties2",
			"properties3": "Properties3",
			"u_clien_padre": "U_ClienPadre",
			"u_embaidtm": "U_EMBAIDTM",
			"valid": "Valid",
			"frozen": "Frozen"
		},
		"static_fields": {
			"id_business_units": 5
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','rest_clients_sboembaneg','Configuración de sincronización de clientes SAP SBOEMBANEG.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,U_EXX_FE_CodDocIden,FederalTaxID,Country,City,DebitorAccount,Valid,U_EMBAIDTM,Phone1,Cellular,Currency,EmailAddress",
				"$filter": "GroupCode eq 100 or GroupCode eq 103"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_clients",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
        "primary_key_name": "pk_redis",                  
        "primary_key_concat": ["business_unit_id", "card_code"], 
        "primary_key_separator": ":",
		"fields": {
                        "u_embaidtm": "U_EMBAIDTM",
			"card_code": "CardCode",
			"legal_name": "CardName",
			"trade_name": "CardForeignName",
			"id_doc_type": "U_EXX_FE_CodDocIden",
			"id_number": "FederalTaxID",
			"country": "Country",
			"city": "City",
			"debtor_account": "DebitorAccount",
			"status": "Valid",
                         "phone_number": "Phone1",
                         "cellular": "Cellular",
                         "email_address": "EmailAddress"
		},
		"static_fields": {
			"business_unit_id": 5
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','rest_employees_sboembaprod','Configuración de sincronización de empleados SAP SBOEMBAPROD.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,FederalTaxID,Currency,CardType,GroupCode,Phone1,Cellular,EmailAddress,Industry,DebitorAccount,Properties1,Properties2,Properties3,U_ClienPadre,U_EMBAIDTM,Valid,Frozen",
				"$filter": "GroupCode eq 104"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_employee",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
                "primary_key_name": "pk_redis",                  
                "primary_key_concat": ["id_business_units", "card_code"], 
                "primary_key_separator": ":",
		"fields": {
			"card_code": "CardCode",
			"card_name": "CardName",
			"card_foreign_name": "CardForeignName",
			"federal_tax_id": "FederalTaxID",
			"currency": "Currency",
			"card_type": "CardType",
			"group_code": "GroupCode",
			"phone1": "Phone1",
			"cellular": "Cellular",
			"email_address": "EmailAddress",
			"industry": "Industry",
			"debitor_account": "DebitorAccount",
			"properties1": "Properties1",
			"properties2": "Properties2",
			"properties3": "Properties3",
			"u_clien_padre": "U_ClienPadre",
			"u_embaidtm": "U_EMBAIDTM",
			"valid": "Valid",
			"frozen": "Frozen"
		},
		"static_fields": {
			"id_business_units": 6
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','rest_projects_sboembaprod','Configuración de sincronización de proyectos SAP SBOEMBAPROD.','{
  "auth": {
    "gql": false,
    "method": "POST",
    "path": "/b1s/v1/Login",
    "headers": {
      "Content-Type": "application/json"
    },
    "rest": {
      "body": null
    },
    "graphql": null
  },
  "service": {
    "gql": false,
    "method": "GET",
    "path": "/b1s/v1/Projects",
    "headers": {
      "Content-Type": "application/json"
    },
    "rest": {
      "body": null,
      "query": {
        "$select": "Code,Name,ValidFrom,ValidTo,Active,U_Reembol, U_Factur, U_MonedaTarifa, U_TarPlana, U_Idioma, U_Y, U_MontoFijo, U_Comentarios, U_Estado, U_ClienCode, U_ClienNom, U_FormaCobro, U_FechaCreacionP, U_AreaProyecto, U_AbogadoEncargado, U_Tarifa, U_HorasRetainer, U_REGIONAL, U_EMBAIDTM, U_Gasto_Reembolsable, U_Incluye_IVA, U_MonedaProyecto, U_Soc_Responsable, U_Tipo_Honorario, U_CodAnterior, U_SUCURSAL"
      },
      "pagination": {
        "enabled": true,
        "skip": 0,
        "top": 20
      }
    },
    "graphql": null
  },
  "persistencia": {
    "table": "public.sync_proyectos",
    "batch_size": 100,
    "campo_sync": "sync_updated_at",
    "primary_key": "pk_redis",                       
    "primary_key_name": "pk_redis",                  
    "primary_key_concat": ["id_business_units", "code"], 
    "primary_key_separator": ":",
    "fields": {
      "code": "Code",
      "name": "Name",
      "valid_from": "ValidFrom",
      "valid_to": "ValidTo",
      "active": "Active",
      "u_reembol": "U_Reembol",
      "u_factur": "U_Factur",
      "u_moneda_tarifa": "U_MonedaTarifa",
      "u_tar_plana": "U_TarPlana",
      "u_idioma": "U_Idioma",
      "u_y": "U_Y",
      "u_monto_fijo": "U_MontoFijo",
      "u_comentarios": "U_Comentarios",
      "u_estado": "U_Estado",
      "u_clien_code": "U_ClienCode",
      "u_clien_nom": "U_ClienNom",
      "u_forma_cobro": "U_FormaCobro",
      "u_fecha_creacion_p": "U_FechaCreacionP",
      "u_area_proyecto": "U_AreaProyecto",
      "u_abogado_encargado": "U_AbogadoEncargado",
      "u_tarifa": "U_Tarifa",
      "u_horas_retainer": "U_HorasRetainer",
      "u_regional": "U_REGIONAL",
      "u_embaidtm": "U_EMBAIDTM",
      "u_gasto_reembolsable": "U_Gasto_Reembolsable",
      "u_incluye_iva": "U_Incluye_IVA",
      "u_moneda_proyecto": "U_MonedaProyecto",
      "u_soc_responsable": "U_Soc_Responsable",
      "u_tipo_honorario": "U_Tipo_Honorario",
      "u_cod_anterior": "U_CodAnterior",
      "u_sucursal": "U_SUCURSAL"
    },
    "static_fields": {
      "id_business_units": 6
    },
    "soft_delete": {
      "field": "sync_updated_at",
      "enabled": false
    }
  }
}','string','true','A','admin'),
('SYNC','rest_suppliers_sboembaprod','Configuración de sincronización de proveedores SAP SBOEMBAPROD.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,FederalTaxID,Currency,CardType,GroupCode,Phone1,Cellular,EmailAddress,Industry,DebitorAccount,Properties1,Properties2,Properties3,U_ClienPadre,U_EMBAIDTM,Valid,Frozen",
				"$filter": "GroupCode eq 101 or GroupCode eq 102"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_suppliers",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
                "primary_key_name": "pk_redis",                  
                "primary_key_concat": ["id_business_units", "card_code"], 
                "primary_key_separator": ":",
		"fields": {
			"card_code": "CardCode",
			"card_name": "CardName",
			"card_foreign_name": "CardForeignName",
			"federal_tax_id": "FederalTaxID",
			"currency": "Currency",
			"card_type": "CardType",
			"group_code": "GroupCode",
			"phone1": "Phone1",
			"cellular": "Cellular",
			"email_address": "EmailAddress",
			"industry": "Industry",
			"debitor_account": "DebitorAccount",
			"properties1": "Properties1",
			"properties2": "Properties2",
			"properties3": "Properties3",
			"u_clien_padre": "U_ClienPadre",
			"u_embaidtm": "U_EMBAIDTM",
			"valid": "Valid",
			"frozen": "Frozen"
		},
		"static_fields": {
			"id_business_units": 6
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','rest_clients_sboembaprod','Configuración de sincronización de clientes SAP SBOEMBAPROD.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,U_EXX_FE_CodDocIden,FederalTaxID,Country,City,DebitorAccount,Valid,U_EMBAIDTM,Phone1,Cellular,Currency,EmailAddress",
				"$filter": "GroupCode eq 100 or GroupCode eq 103"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_clients",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
        "primary_key_name": "pk_redis",                  
        "primary_key_concat": ["business_unit_id", "card_code"], 
        "primary_key_separator": ":",
		"fields": {
                        "u_embaidtm": "U_EMBAIDTM",
			"card_code": "CardCode",
			"legal_name": "CardName",
			"trade_name": "CardForeignName",
			"id_doc_type": "U_EXX_FE_CodDocIden",
			"id_number": "FederalTaxID",
			"country": "Country",
			"city": "City",
			"debtor_account": "DebitorAccount",
			"status": "Valid",
                         "phone_number": "Phone1",
                         "cellular": "Cellular",
                         "email_address": "EmailAddress"
		},
		"static_fields": {
			"business_unit_id": 6
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','rest_employees_sbomblitigios','Configuración de sincronización de empleados SAP SBOMBLITIGIOS.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,FederalTaxID,Currency,CardType,GroupCode,Phone1,Cellular,EmailAddress,Industry,DebitorAccount,Properties1,Properties2,Properties3,U_ClienPadre,U_EMBAIDTM,Valid,Frozen",
				"$filter": "GroupCode eq 104"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_employee",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
                "primary_key_name": "pk_redis",                  
                "primary_key_concat": ["id_business_units", "card_code"], 
                "primary_key_separator": ":",
		"fields": {
			"card_code": "CardCode",
			"card_name": "CardName",
			"card_foreign_name": "CardForeignName",
			"federal_tax_id": "FederalTaxID",
			"currency": "Currency",
			"card_type": "CardType",
			"group_code": "GroupCode",
			"phone1": "Phone1",
			"cellular": "Cellular",
			"email_address": "EmailAddress",
			"industry": "Industry",
			"debitor_account": "DebitorAccount",
			"properties1": "Properties1",
			"properties2": "Properties2",
			"properties3": "Properties3",
			"u_clien_padre": "U_ClienPadre",
			"u_embaidtm": "U_EMBAIDTM",
			"valid": "Valid",
			"frozen": "Frozen"
		},
		"static_fields": {
			"id_business_units": 7
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','rest_projects_sbomblitigios','Configuración de sincronización de proyectos SAP SBOMBLITIGIOS.','{
  "auth": {
    "gql": false,
    "method": "POST",
    "path": "/b1s/v1/Login",
    "headers": {
      "Content-Type": "application/json"
    },
    "rest": {
      "body": null
    },
    "graphql": null
  },
  "service": {
    "gql": false,
    "method": "GET",
    "path": "/b1s/v1/Projects",
    "headers": {
      "Content-Type": "application/json"
    },
    "rest": {
      "body": null,
      "query": {
        "$select": "Code,Name,ValidFrom,ValidTo,Active,U_Reembol, U_Factur, U_MonedaTarifa, U_TarPlana, U_Idioma, U_Y, U_MontoFijo, U_Comentarios, U_Estado, U_ClienCode, U_ClienNom, U_FormaCobro, U_FechaCreacionP, U_AreaProyecto, U_AbogadoEncargado, U_Tarifa, U_HorasRetainer, U_REGIONAL, U_EMBAIDTM, U_Gasto_Reembolsable, U_Incluye_IVA, U_MonedaProyecto, U_Soc_Responsable, U_Tipo_Honorario, U_CodAnterior, U_SUCURSAL"
      },
      "pagination": {
        "enabled": true,
        "skip": 0,
        "top": 20
      }
    },
    "graphql": null
  },
  "persistencia": {
    "table": "public.sync_proyectos",
    "batch_size": 100,
    "campo_sync": "sync_updated_at",
    "primary_key": "pk_redis",                       
    "primary_key_name": "pk_redis",                  
    "primary_key_concat": ["id_business_units", "code"], 
    "primary_key_separator": ":",
    "fields": {
      "code": "Code",
      "name": "Name",
      "valid_from": "ValidFrom",
      "valid_to": "ValidTo",
      "active": "Active",
      "u_reembol": "U_Reembol",
      "u_factur": "U_Factur",
      "u_moneda_tarifa": "U_MonedaTarifa",
      "u_tar_plana": "U_TarPlana",
      "u_idioma": "U_Idioma",
      "u_y": "U_Y",
      "u_monto_fijo": "U_MontoFijo",
      "u_comentarios": "U_Comentarios",
      "u_estado": "U_Estado",
      "u_clien_code": "U_ClienCode",
      "u_clien_nom": "U_ClienNom",
      "u_forma_cobro": "U_FormaCobro",
      "u_fecha_creacion_p": "U_FechaCreacionP",
      "u_area_proyecto": "U_AreaProyecto",
      "u_abogado_encargado": "U_AbogadoEncargado",
      "u_tarifa": "U_Tarifa",
      "u_horas_retainer": "U_HorasRetainer",
      "u_regional": "U_REGIONAL",
      "u_embaidtm": "U_EMBAIDTM",
      "u_gasto_reembolsable": "U_Gasto_Reembolsable",
      "u_incluye_iva": "U_Incluye_IVA",
      "u_moneda_proyecto": "U_MonedaProyecto",
      "u_soc_responsable": "U_Soc_Responsable",
      "u_tipo_honorario": "U_Tipo_Honorario",
      "u_cod_anterior": "U_CodAnterior",
      "u_sucursal": "U_SUCURSAL"
    },
    "static_fields": {
      "id_business_units": 7
    },
    "soft_delete": {
      "field": "sync_updated_at",
      "enabled": false
    }
  }
}','string','true','A','admin'),
('SYNC','rest_suppliers_sbomblitigios','Configuración de sincronización de proveedores SAP SBOMBLITIGIOS.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,FederalTaxID,Currency,CardType,GroupCode,Phone1,Cellular,EmailAddress,Industry,DebitorAccount,Properties1,Properties2,Properties3,U_ClienPadre,U_EMBAIDTM,Valid,Frozen",
				"$filter": "GroupCode eq 101 or GroupCode eq 102"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_suppliers",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
                "primary_key_name": "pk_redis",                  
                "primary_key_concat": ["id_business_units", "card_code"], 
                "primary_key_separator": ":",
		"fields": {
			"card_code": "CardCode",
			"card_name": "CardName",
			"card_foreign_name": "CardForeignName",
			"federal_tax_id": "FederalTaxID",
			"currency": "Currency",
			"card_type": "CardType",
			"group_code": "GroupCode",
			"phone1": "Phone1",
			"cellular": "Cellular",
			"email_address": "EmailAddress",
			"industry": "Industry",
			"debitor_account": "DebitorAccount",
			"properties1": "Properties1",
			"properties2": "Properties2",
			"properties3": "Properties3",
			"u_clien_padre": "U_ClienPadre",
			"u_embaidtm": "U_EMBAIDTM",
			"valid": "Valid",
			"frozen": "Frozen"
		},
		"static_fields": {
			"id_business_units": 7
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','rest_clients_sbomblitigios','Configuración de sincronización de clientes SAP SBOMBLITIGIOS.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,U_EXX_FE_CodDocIden,FederalTaxID,Country,City,DebitorAccount,Valid,U_EMBAIDTM,Phone1,Cellular,Currency,EmailAddress",
				"$filter": "GroupCode eq 100 or GroupCode eq 103"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_clients",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
        "primary_key_name": "pk_redis",                  
        "primary_key_concat": ["business_unit_id", "card_code"], 
        "primary_key_separator": ":",
		"fields": {
                        "u_embaidtm": "U_EMBAIDTM",
			"card_code": "CardCode",
			"legal_name": "CardName",
			"trade_name": "CardForeignName",
			"id_doc_type": "U_EXX_FE_CodDocIden",
			"id_number": "FederalTaxID",
			"country": "Country",
			"city": "City",
			"debtor_account": "DebitorAccount",
			"status": "Valid",
                         "phone_number": "Phone1",
                         "cellular": "Cellular",
                         "email_address": "EmailAddress"
		},
		"static_fields": {
			"business_unit_id": 7
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','rest_employees_sbombregulatorios','Configuración de sincronización de empleados SAP SBOMBREGULATORIOS.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,FederalTaxID,Currency,CardType,GroupCode,Phone1,Cellular,EmailAddress,Industry,DebitorAccount,Properties1,Properties2,Properties3,U_ClienPadre,U_EMBAIDTM,Valid,Frozen",
				"$filter": "GroupCode eq 104"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_employee",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
                "primary_key_name": "pk_redis",                  
                "primary_key_concat": ["id_business_units", "card_code"], 
                "primary_key_separator": ":",
		"fields": {
			"card_code": "CardCode",
			"card_name": "CardName",
			"card_foreign_name": "CardForeignName",
			"federal_tax_id": "FederalTaxID",
			"currency": "Currency",
			"card_type": "CardType",
			"group_code": "GroupCode",
			"phone1": "Phone1",
			"cellular": "Cellular",
			"email_address": "EmailAddress",
			"industry": "Industry",
			"debitor_account": "DebitorAccount",
			"properties1": "Properties1",
			"properties2": "Properties2",
			"properties3": "Properties3",
			"u_clien_padre": "U_ClienPadre",
			"u_embaidtm": "U_EMBAIDTM",
			"valid": "Valid",
			"frozen": "Frozen"
		},
		"static_fields": {
			"id_business_units": 8
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','rest_projects_sbombregulatorios','Configuración de sincronización de proyectos SAP SBOMBREGULATORIOS.','{
  "auth": {
    "gql": false,
    "method": "POST",
    "path": "/b1s/v1/Login",
    "headers": {
      "Content-Type": "application/json"
    },
    "rest": {
      "body": null
    },
    "graphql": null
  },
  "service": {
    "gql": false,
    "method": "GET",
    "path": "/b1s/v1/Projects",
    "headers": {
      "Content-Type": "application/json"
    },
    "rest": {
      "body": null,
      "query": {
        "$select": "Code,Name,ValidFrom,ValidTo,Active,U_Reembol, U_Factur, U_MonedaTarifa, U_TarPlana, U_Idioma, U_Y, U_MontoFijo, U_Comentarios, U_Estado, U_ClienCode, U_ClienNom, U_FormaCobro, U_FechaCreacionP, U_AreaProyecto, U_AbogadoEncargado, U_Tarifa, U_HorasRetainer, U_REGIONAL, U_EMBAIDTM, U_Gasto_Reembolsable, U_Incluye_IVA, U_MonedaProyecto, U_Soc_Responsable, U_Tipo_Honorario, U_CodAnterior, U_SUCURSAL"
      },
      "pagination": {
        "enabled": true,
        "skip": 0,
        "top": 20
      }
    },
    "graphql": null
  },
  "persistencia": {
    "table": "public.sync_proyectos",
    "batch_size": 100,
    "campo_sync": "sync_updated_at",
    "primary_key": "pk_redis",                       
    "primary_key_name": "pk_redis",                  
    "primary_key_concat": ["id_business_units", "code"], 
    "primary_key_separator": ":",
    "fields": {
      "code": "Code",
      "name": "Name",
      "valid_from": "ValidFrom",
      "valid_to": "ValidTo",
      "active": "Active",
      "u_reembol": "U_Reembol",
      "u_factur": "U_Factur",
      "u_moneda_tarifa": "U_MonedaTarifa",
      "u_tar_plana": "U_TarPlana",
      "u_idioma": "U_Idioma",
      "u_y": "U_Y",
      "u_monto_fijo": "U_MontoFijo",
      "u_comentarios": "U_Comentarios",
      "u_estado": "U_Estado",
      "u_clien_code": "U_ClienCode",
      "u_clien_nom": "U_ClienNom",
      "u_forma_cobro": "U_FormaCobro",
      "u_fecha_creacion_p": "U_FechaCreacionP",
      "u_area_proyecto": "U_AreaProyecto",
      "u_abogado_encargado": "U_AbogadoEncargado",
      "u_tarifa": "U_Tarifa",
      "u_horas_retainer": "U_HorasRetainer",
      "u_regional": "U_REGIONAL",
      "u_embaidtm": "U_EMBAIDTM",
      "u_gasto_reembolsable": "U_Gasto_Reembolsable",
      "u_incluye_iva": "U_Incluye_IVA",
      "u_moneda_proyecto": "U_MonedaProyecto",
      "u_soc_responsable": "U_Soc_Responsable",
      "u_tipo_honorario": "U_Tipo_Honorario",
      "u_cod_anterior": "U_CodAnterior",
      "u_sucursal": "U_SUCURSAL"
    },
    "static_fields": {
      "id_business_units": 8
    },
    "soft_delete": {
      "field": "sync_updated_at",
      "enabled": false
    }
  }
}','string','true','A','admin'),
('SYNC','rest_suppliers_sbombregulatorios','Configuración de sincronización de proveedores SAP SBOMBREGULATORIOS.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,FederalTaxID,Currency,CardType,GroupCode,Phone1,Cellular,EmailAddress,Industry,DebitorAccount,Properties1,Properties2,Properties3,U_ClienPadre,U_EMBAIDTM,Valid,Frozen",
				"$filter": "GroupCode eq 101 or GroupCode eq 102"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_suppliers",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
                "primary_key_name": "pk_redis",                  
                "primary_key_concat": ["id_business_units", "card_code"], 
                "primary_key_separator": ":",
		"fields": {
			"card_code": "CardCode",
			"card_name": "CardName",
			"card_foreign_name": "CardForeignName",
			"federal_tax_id": "FederalTaxID",
			"currency": "Currency",
			"card_type": "CardType",
			"group_code": "GroupCode",
			"phone1": "Phone1",
			"cellular": "Cellular",
			"email_address": "EmailAddress",
			"industry": "Industry",
			"debitor_account": "DebitorAccount",
			"properties1": "Properties1",
			"properties2": "Properties2",
			"properties3": "Properties3",
			"u_clien_padre": "U_ClienPadre",
			"u_embaidtm": "U_EMBAIDTM",
			"valid": "Valid",
			"frozen": "Frozen"
		},
		"static_fields": {
			"id_business_units": 8
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','rest_clients_sbombregulatorios','Configuración de sincronización de clientes SAP SBOMBREGULATORIOS.','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/BusinessPartners",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,CardForeignName,U_EXX_FE_CodDocIden,FederalTaxID,Country,City,DebitorAccount,Valid,U_EMBAIDTM,Phone1,Cellular,Currency,EmailAddress",
				"$filter": "GroupCode eq 100 or GroupCode eq 103"
			},
			"pagination": {
				"enabled": true,
				"skip": 0,
				"top": 20
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_bp_clients",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
        "primary_key_name": "pk_redis",                  
        "primary_key_concat": ["business_unit_id", "card_code"], 
        "primary_key_separator": ":",
		"fields": {
                        "u_embaidtm": "U_EMBAIDTM",
			"card_code": "CardCode",
			"legal_name": "CardName",
			"trade_name": "CardForeignName",
			"id_doc_type": "U_EXX_FE_CodDocIden",
			"id_number": "FederalTaxID",
			"country": "Country",
			"city": "City",
			"debtor_account": "DebitorAccount",
			"status": "Valid",
                         "phone_number": "Phone1",
                         "cellular": "Cellular",
                         "email_address": "EmailAddress"
		},
		"static_fields": {
			"business_unit_id": 8
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','true','A','admin'),
('SYNC','rest_clients_mora','Configuración de syncronización clientes mora SBOEMBASRL ','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/view.svc/MORACLIENTEB1SLQuery",
		"headers": {
			"Content-Type": "application/json", 
                         "Prefer": "odata.maxpagesize=9999999999"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,Description,DocSubType,CantTipo,CantDias,Saldo,id__"
			},
			"pagination": {
				"enabled": false,
				"skip": 0,
				"top": 300
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_clients_mora",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
        "primary_key_name": "pk_redis",                  
        "primary_key_concat": ["business_unit_id", "card_code", "description"], 
        "primary_key_separator": ":",
		"fields": {
            "card_code": "CardCode",
			"card_name": "CardName",
			"description": "Description",
			"doc_sub_type": "DocSubType",
			"cant_tipo": "CantTipo",
			"cant_dias": "CantDias",
			"saldo": "Saldo"
		},
		"static_fields": {
			"business_unit_id": 2
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','1','A','admin'),
('SYNC','rest_clients_mora_sboembaneg','Configuración de syncronización clientes mora SBOEMBANEG ','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/view.svc/MORACLIENTEB1SLQuery",
		"headers": {
			"Content-Type": "application/json", 
                         "Prefer": "odata.maxpagesize=9999999999"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,Description,DocSubType,CantTipo,CantDias,Saldo,id__"
			},
			"pagination": {
				"enabled": false,
				"skip": 0,
				"top": 300
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_clients_mora",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
        "primary_key_name": "pk_redis",                  
        "primary_key_concat": ["business_unit_id", "card_code", "description"], 
        "primary_key_separator": ":",
		"fields": {
            "card_code": "CardCode",
			"card_name": "CardName",
			"description": "Description",
			"doc_sub_type": "DocSubType",
			"cant_tipo": "CantTipo",
			"cant_dias": "CantDias",
			"saldo": "Saldo"
		},
		"static_fields": {
			"business_unit_id": 5
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','1','A','admin'),
('SYNC','rest_clients_mora_sboembaprod','Configuración de syncronización clientes mora SBOEMBAPROD ','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/view.svc/MORACLIENTEB1SLQuery",
		"headers": {
			"Content-Type": "application/json", 
                         "Prefer": "odata.maxpagesize=9999999999"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,Description,DocSubType,CantTipo,CantDias,Saldo,id__"
			},
			"pagination": {
				"enabled": false,
				"skip": 0,
				"top": 300
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_clients_mora",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
        "primary_key_name": "pk_redis",                  
        "primary_key_concat": ["business_unit_id", "card_code", "description"], 
        "primary_key_separator": ":",
		"fields": {
            "card_code": "CardCode",
			"card_name": "CardName",
			"description": "Description",
			"doc_sub_type": "DocSubType",
			"cant_tipo": "CantTipo",
			"cant_dias": "CantDias",
			"saldo": "Saldo"
		},
		"static_fields": {
			"business_unit_id": 6
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','1','A','admin'),
('SYNC','rest_clients_mora_sbomblitigios','Configuración de syncronización clientes mora SBOMBLITIGIOS ','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/view.svc/MORACLIENTEB1SLQuery",
		"headers": {
			"Content-Type": "application/json", 
                         "Prefer": "odata.maxpagesize=9999999999"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,Description,DocSubType,CantTipo,CantDias,Saldo,id__"
			},
			"pagination": {
				"enabled": false,
				"skip": 0,
				"top": 300
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_clients_mora",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
        "primary_key_name": "pk_redis",                  
        "primary_key_concat": ["business_unit_id", "card_code", "description"], 
        "primary_key_separator": ":",
		"fields": {
            "card_code": "CardCode",
			"card_name": "CardName",
			"description": "Description",
			"doc_sub_type": "DocSubType",
			"cant_tipo": "CantTipo",
			"cant_dias": "CantDias",
			"saldo": "Saldo"
		},
		"static_fields": {
			"business_unit_id": 7
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','1','A','admin'),
('SYNC','rest_clients_mora_sbombregulatorios','Configuración de syncronización clientes mora SBOMBREGULATORIOS ','{
	"auth": {
		"gql": false,
		"method": "POST",
		"path": "/b1s/v1/Login",
		"headers": {
			"Content-Type": "application/json"
		},
		"rest": {
			"body": null
		},
		"graphql": null
	},
	"service": {
		"gql": false,
		"method": "GET",
		"path": "/b1s/v1/view.svc/MORACLIENTEB1SLQuery",
		"headers": {
			"Content-Type": "application/json", 
                         "Prefer": "odata.maxpagesize=9999999999"
		},
		"rest": {
			"body": null,
			"query": {
				"$select": "CardCode,CardName,Description,DocSubType,CantTipo,CantDias,Saldo,id__"
			},
			"pagination": {
				"enabled": false,
				"skip": 0,
				"top": 300
			}
		},
		"graphql": null
	},
	"persistencia": {
		"table": "public.sync_clients_mora",
		"batch_size": 100,
		"campo_sync": "sync_updated_at",
		"primary_key": "pk_redis",                       
        "primary_key_name": "pk_redis",                  
        "primary_key_concat": ["business_unit_id", "card_code", "description"], 
        "primary_key_separator": ":",
		"fields": {
            "card_code": "CardCode",
			"card_name": "CardName",
			"description": "Description",
			"doc_sub_type": "DocSubType",
			"cant_tipo": "CantTipo",
			"cant_dias": "CantDias",
			"saldo": "Saldo"
		},
		"static_fields": {
			"business_unit_id": 8
		},
		"soft_delete": {
			"field": "sync_updated_at",
			"enabled": false
		}
	}
}','string','1','A','admin'),
('attachments','attachments_allowed_mime_types',
        'Tipos MIME permitidos para adjuntos',
        'application/pdf,image/png,image/jpeg',
        'string','1','A','system'),
('attachments','attachments_max_size_mb',
        'Tamaño máximo por archivo (MB)','10',
        'NUM','1','A','system'),
('attachments','attachments_max_files_per_request',
        'Cantidad máxima de archivos por solicitud','10',
        'NUM','1','A','system');

INSERT INTO public.parametros (
    grupo,
    codigo,
    descripcion,
    valor,
    tipo,
    editable,
    setting_key,
    setting_value,
    estado,
    user_created,
    date_created
)
VALUES (
    'CFG_RENDICION',
    'cfg_dia_mes_rendicion_empleado',
    'Día máximo del mes para que un EMPLEADO presente su rendición',
    '23',               -- ejemplo: día 10, cámbialo si corresponde
    'INT',
    'S',
    NULL,
    NULL,
    'A',
    'system',           -- o el usuario que quieras dejar como creador
    CURRENT_TIMESTAMP
);


INSERT INTO public.parametros (
    grupo,
    codigo,
    descripcion,
    valor,
    tipo,
    editable,
    setting_key,
    setting_value,
    estado,
    user_created,
    date_created
)
VALUES (
    'CFG_RENDICION',
    'cfg_dia_mes_rendicion_cliente',
    'Día máximo del mes para que un CLIENTE presente su rendición',
    '23',               -- ejemplo: día 15, cámbialo si corresponde
    'INT',
    'S',
    NULL,
    NULL,
    'A',
    'system',
    CURRENT_TIMESTAMP
);


update parametros  set setting_key='cron:reload', setting_value ='reload' where codigo ='cron_config';


-- +goose Down
-- Revertir cambios

DROP TABLE IF EXISTS parametros CASCADE;
DROP SEQUENCE IF EXISTS parametros_id_seq;


