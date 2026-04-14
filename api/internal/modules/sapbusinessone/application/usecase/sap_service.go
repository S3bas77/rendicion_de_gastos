package usecase

import (
	"GoTest/internal/config"
	"GoTest/internal/logger"
	admModels "GoTest/internal/modules/adm/domain/models"
	admports "GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/modules/gastos/domain/models"
	portGastos "GoTest/internal/modules/gastos/domain/ports"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/modules/sapbusinessone/domain/dto"
	modelsSap "GoTest/internal/modules/sapbusinessone/domain/models"
	infrastructure "GoTest/internal/modules/sapbusinessone/infrastructure/external_api"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"
	"context"
	"errors"
	"math"

	"fmt"
	"strconv"
	"strings"
	"time"

	//infrastructure "GoTest/internal/modules/sapbusinessone/infrastructure/external_api"
	"encoding/json"
	"log"

	"github.com/sirupsen/logrus"
)

// EmailService define la interfaz para el envío de correos

type SapService struct {
	userport         admports.UsuarioPort
	solicitud        admports.RequestPort
	cliente          infrastructure.GenericClient
	desembolso       ports.DisbursementPort
	rendicion        portGastos.RendicionCabeceraPort
	rendicionDetalle portGastos.RendicionDetallePort
	ConfigProv       admports.RedisConfigProvider
	regionalPort     ports.RegionalesPort
	areaPort         ports.PracticalAreaPort
	subareaPort      ports.SubareasPort
}

func NewSapService(solicitud admports.RequestPort, cliente infrastructure.GenericClient, desembolso ports.DisbursementPort, rendicion portGastos.RendicionCabeceraPort,
	rendicionDetalle portGastos.RendicionDetallePort, redis admports.RedisConfigProvider, regionsPort ports.RegionalesPort, userport admports.UsuarioPort, areaPort ports.PracticalAreaPort, subareaPort ports.SubareasPort) *SapService {
	return &SapService{solicitud: solicitud, cliente: cliente, desembolso: desembolso, rendicion: rendicion, rendicionDetalle: rendicionDetalle,
		ConfigProv: redis, regionalPort: regionsPort, userport: userport, areaPort: areaPort, subareaPort: subareaPort}
}

func (s *SapService) JournalEntries(DocEntry string) (map[string]interface{}, error) {

	// Autenticación
	autenticacion, _, err := s.Authenticacion(uint(1))
	if err != nil {
		log.Printf("Error en autenticacion: %v", err)
		return nil, err
	}

	headers := autenticacion.Data.Headers
	url := autenticacion.Data.URL + config.GlobalConfig.SAP_JOURNAL_ENTRIES_PATH + "(" + DocEntry + ")"

	respMap, trace, err := s.cliente.DoRequest(
		"GET",
		url,
		headers,
		nil,
	)

	if err != nil {
		log.Printf("Error en request: %v", err)
		log.Printf("Respuesta cruda de SAP: %s", trace.Response)

		var responseError dto.ErrorResponse
		if err2 := stringToModel(trace.Response, &responseError); err2 != nil {
			return nil, fmt.Errorf("Error al deserializar respuesta de error: %v", err2)
		}

		return nil, fmt.Errorf("Error: %s", responseError.Error.Message.Value)
	}
	/* 	log.Printf("TRACE: %+v", trace)
	   	log.Printf("RESPUESTA MAP: %+v", respMap) */
	return respMap, nil
}
func (s *SapService) GetAccountingEntryNumber(transactionNumber string, solicitud admModels.ExpenseRequest) (map[string]interface{}, error) {

	businessUnitId, errBusinessId := s.getBusinessUnitId(solicitud)
	if errBusinessId != nil {
		return nil, errBusinessId
	}
	// Autenticación
	autenticacion, _, err := s.Authenticacion(uint(businessUnitId))
	if err != nil {
		log.Printf("Error en autenticacion: %v", err)
		return nil, err
	}

	headers := autenticacion.Data.Headers
	url := autenticacion.Data.URL + config.GlobalConfig.SAP_JOURNAL_ENTRIES_PATH + "(" + transactionNumber + ")" + "?$select=Number"

	respMap, trace, err := s.cliente.DoRequest(
		"GET",
		url,
		headers,
		nil,
	)

	if err != nil {
		//log.Printf("Error en request: %v", err)
		//log.Printf("Respuesta cruda de SAP: %s", trace.Response)

		var responseError dto.ErrorResponse
		if err2 := stringToModel(trace.Response, &responseError); err2 != nil {
			return nil, fmt.Errorf("Error al deserializar respuesta de error: %v", err2)
		}

		return nil, fmt.Errorf("Error: %s", responseError.Error.Message.Value)
	}
	//log.Printf("TRACE: %+v", trace)
	//log.Printf("RESPUESTA MAP: %+v", respMap)
	return respMap, nil
}

func (s *SapService) getParam(key, def string) string {
	if s.ConfigProv == nil {
		return def
	}
	v, _ := s.ConfigProv.GetString(key)
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	return v
}

// getIntParam: lee desde ConfigProv y lo convierte a int con fallback seguro
func (s *SapService) getIntParamWithRaw(key string, def int) (int, string, error) {
	raw := strings.TrimSpace(s.getParam(key, "")) // no forces default acá, así detectas "no existe"
	if raw == "" {
		return def, "", nil
	}

	n, err := strconv.Atoi(raw)
	if err != nil {
		return def, raw, fmt.Errorf("no es número: %w", err)
	}
	if n <= 0 {
		return def, raw, fmt.Errorf("valor inválido (<=0)")
	}

	return n, raw, nil
}

func (s *SapService) VendorPayment(ctx context.Context, id uint) (map[string]interface{}, error) {
	logger.Info(ctx, "VENDOR PAYMENT", logrus.Fields{"IN": "========================================================"})
	solicitud, err := s.solicitud.GetByID(id)
	if err != nil {
		return nil, err
	}

	filtros := []filter.FieldSearch{
		{Field: "expense_request_id", Value: uint(solicitud.ID), Type: filter.Integer, Operator: "eq"},
		{Field: "status", Value: "A", Type: filter.String, Operator: "eq"},
	}
	desembolso, err := s.desembolso.GetDisbursement(context.Background(), filtros)
	if err != nil {
		log.Printf("Error obteniendo desembolso: %v", err)
		return nil, err
	}

	if desembolso.PaymentDocNumber != "" {
		return nil, fmt.Errorf("El desembolso ya tiene un número de documento de pago asignado: %s", desembolso.PaymentDocNumber)
	}
	businessUnitId, errBusinessId := s.getBusinessUnitId(*solicitud)
	if errBusinessId != nil {
		return nil, errBusinessId
	}
	log.Printf("AUTH ID: %v", businessUnitId)
	// Autenticación
	autenticacion, _, err := s.Authenticacion(uint(businessUnitId))

	if err != nil {
		log.Printf("Error en autenticacion: %v", err)
		return nil, err
	}

	headers := autenticacion.Data.Headers

	// =========================================
	// LÓGICA DE ControlAccount USANDO BENEFICIARIO (CON LOGS)
	// =========================================
	if solicitud.Beneficiary != nil {
		log.Printf(
			"[VendorPayment] solicitudID=%d Beneficiary.AssociatedAccount='%s'",
			solicitud.ID,
			strings.TrimSpace(solicitud.Beneficiary.AssociatedAccount),
		)
	} else {
		log.Printf("[VendorPayment] solicitudID=%d sin Beneficiary (nil)", solicitud.ID)
	}

	// Por defecto: cuenta asociada del empleado owner
	controlAccount := strings.TrimSpace(solicitud.Employee.AssociatedAccount)
	source := "employee.AssociatedAccount"

	// Si viene beneficiario con associated_account, usamos ese
	if solicitud.Beneficiary != nil {
		if acc := strings.TrimSpace(solicitud.Beneficiary.AssociatedAccount); acc != "" {
			log.Printf(
				"[VendorPayment] solicitudID=%d usando Beneficiary.AssociatedAccount='%s'",
				solicitud.ID,
				acc,
			)
			controlAccount = acc
			source = "beneficiary.AssociatedAccount"
		}
	}

	// Fallback final por si algo quedara vacío
	if controlAccount == "" {
		log.Printf(
			"[VendorPayment] solicitudID=%d controlAccount vacío, usando fallback Employee.AssociatedAccount='%s'",
			solicitud.ID,
			strings.TrimSpace(solicitud.Employee.AssociatedAccount),
		)
		controlAccount = strings.TrimSpace(solicitud.Employee.AssociatedAccount)
		source = "fallback.employee.AssociatedAccount"
	}

	log.Printf(
		"[VendorPayment] solicitudID=%d ControlAccount final='%s' (source=%s)",
		solicitud.ID,
		controlAccount,
		source,
	)

	// =========================================
	// PAYLOAD SAP
	// =========================================
	logger.Log.Info("DESEMBOLSO....")

	cashFlowLineItemID, rawCfg, cfgErr := s.getIntParamWithRaw("SAP_CASHFLOW_LINE_ITEM_ID", 17)

	switch {
	case rawCfg == "":
		log.Printf("[VendorPayment] SAP_CASHFLOW_LINE_ITEM_ID no configurado; usando default=%d", cashFlowLineItemID)
	case cfgErr != nil:
		log.Printf("[VendorPayment] SAP_CASHFLOW_LINE_ITEM_ID inválido raw='%s' err=%v; usando default=%d", rawCfg, cfgErr, cashFlowLineItemID)
	default:
		log.Printf("[VendorPayment] SAP_CASHFLOW_LINE_ITEM_ID OK raw='%s' parsed=%d", rawCfg, cashFlowLineItemID)
	}
	var titleComent = ""
	if solicitud.ExpenseType == "Reembolsable" {
		titleComent = solicitud.Client.CustomerName + "-" + *solicitud.Title
	} else {
		titleComent = solicitud.Beneficiary.Name + "-" + *solicitud.Title
	}
	userTransaction, errUserTransaction := s.getUserSapCode(ctx)
	if errUserTransaction != nil {
		log.Printf("[VendorPayment] Error obteniendo usuario SAP: %v", errUserTransaction)
		return nil, errUserTransaction
	}
	log.Print("Series sap", solicitud.BusinessUnit.SerieSAP)
	payload := map[string]interface{}{
		"DocType": "rCustomer",
		//"DocDate":           "2025-07-07T00:00:00Z",
		"DocDate":         formatDateToBoliviaTime(time.Now(), config.GlobalConfig.SAP_DISBURSEMENT_FORMAT_DATE),
		"CardCode":        solicitud.Employee.EmployeeSAPCode,
		"DocCurrency":     solicitud.CurrencyType.CurrCode,
		"TransferAccount": solicitud.BusinessUnitBankAccount.AssociatedAccountCode,
		"TransferSum":     solicitud.Amount,
		//"TransferDate":      formatDateToBoliviaTime(time.Now(), config.GlobalConfig.SAP_DISBURSEMENT_FORMAT_DATE),
		"TransferDate":      formatDateToBoliviaTime(time.Now(), config.GlobalConfig.SAP_DISBURSEMENT_FORMAT_DATE),
		"TransferReference": solicitud.RequestNumber,
		"Remarks":           titleComent,
		"JournalRemarks":    titleComent,
		"TaxDate":           formatDateToBoliviaTime(time.Now(), config.GlobalConfig.SAP_DISBURSEMENT_FORMAT_DATE),
		"Series":            utils.StringToMap(solicitud.BusinessUnit.SerieSAP)["DSB"],
		"DocObjectCode":     "bopot_OutgoingPayments",
		"DueDate":           formatDateToBoliviaTime(time.Now(), config.GlobalConfig.SAP_DISBURSEMENT_FORMAT_DATE),
		//"DueDate": formatDateToBoliviaTime(*solicitud.DueDate, config.GlobalConfig.SAP_DISBURSEMENT_FORMAT_DATE),
		"U_UsuarioWeb":   userTransaction,
		"ControlAccount": controlAccount,

		"CashFlowAssignments": []map[string]interface{}{
			{
				"CashFlowLineItemID": cashFlowLineItemID,
				"PaymentMeans":       solicitud.PaymentType.SapCode,
				"AmountLC":           solicitud.Amount,
				"JDTLineId":          0,
			},
		},
	}
	logger.Log.Info("PAYLOAD......", payload)
	jsonPayload, _ := json.Marshal(payload)

	respMap, trace, err := s.cliente.DoRequest(
		config.GlobalConfig.SAP_DISBURSEMENT_METHOD,
		autenticacion.Data.URL+config.GlobalConfig.SAP_DISBURSEMENT_PATH,
		headers,
		jsonPayload,
	)
	if err != nil {
		log.Printf("Error en request: %v", err)
		log.Printf("Respuesta cruda de SAP: %s", trace.Response)

		var responseError dto.ErrorResponse
		if err2 := stringToModel(trace.Response, &responseError); err2 != nil {
			return nil, fmt.Errorf("Error al deserializar respuesta de error: %v", err2)
		}

		return nil, fmt.Errorf("Error: %s", responseError.Error.Message.Value)
	}

	if docNum, ok := respMap["DocNum"].(float64); ok {
		desembolso.PaymentDocNumber = fmt.Sprintf("%.0f", docNum)
	} else {
		log.Printf("Error al convertir DocNum")
	}

	/* if docEntry, ok := respMap["DocEntry"].(float64); ok {
		respMap2, err := s.JournalEntries(fmt.Sprintf("%.0f", docEntry))
		if err != nil {
			desembolso.AccountingEntryNumber = fmt.Sprintf("%.0f", docEntry)
		}
		if Number, ok := respMap2["Number"].(float64); ok {
			log.Printf("Number: %.0f", Number)
			desembolso.AccountingEntryNumber = fmt.Sprintf("%.0f", Number)
		}

	} else {
		log.Printf("Error al convertir DocEntry")
	} */

	desembolso.BankName = solicitud.BusinessUnitBankAccount.BankName
	desembolso.Amount = solicitud.Amount
	desembolso.AccountNumber = solicitud.BusinessUnitBankAccount.AccountNumber
	desembolso.SerieSap = utils.StringToMap(solicitud.BusinessUnit.SerieSAP)["DSB"]
	desembolso.AssociatedAccountCode = solicitud.BusinessUnitBankAccount.AssociatedAccountCode
	desembolso.CardCode = solicitud.Employee.EmployeeSAPCode
	desembolso.DocCurrency = solicitud.CurrencyType.CurrCode
	desembolso.ControlAccount = controlAccount
	desembolso.PaymentMeans = solicitud.PaymentType.SapCode

	if err := s.desembolso.UpdateByID(desembolso); err != nil {
		log.Printf("Error actualizando desembolso: %v", err)
		return nil, err
	}

	log.Printf("TRACE: %+v", trace)
	log.Printf("RESPUESTA MAP: %+v", respMap)

	return respMap, nil
}

func (s *SapService) getUserSapCode(ctx context.Context) (string, error) {
	traceUserId := utils.GetTraceUserId(ctx)
	var userId uint
	if id, err := strconv.ParseUint(traceUserId, 10, 64); err == nil {
		userId = uint(id)
	} else {
		//log.Printf("Error convirtiendo traceUserId '%s' a uint: %v", traceUserId, err)
		return "", errors.New("Error al obtener usuario")
	}
	userData, errUser := s.userport.GetByID(userId)
	if errUser != nil {
		//log.Printf("Error obteniendo usuario por ID: %v", errUser)
		return "", errUser
	}
	//logger.Info(ctx, "USUARIO", logrus.Fields{"Nombres": userData.NombreCompleto, "UseSap": userData.UserCodeSap})
	var isTesoreriaOrContabilidad bool = false
	for _, value := range userData.UsuarioGrupo {
		//	log.Printf("Usuario Grupo %d: %s", i, value.Grupo.Nombre)
		// Replace 'Codigo' with the actual field name that holds the group code string
		if value != nil && (value.Grupo.Nombre == "GRUPO_TESORERIA" || value.Grupo.Nombre == "GRUPO_CONTABILIDAD") {
			isTesoreriaOrContabilidad = true
		}
	}
	var userSap = ""
	if isTesoreriaOrContabilidad {
		if userData.UserCodeSap != "" {
			userSap = userData.UserCodeSap
		}
	}
	if userSap == "" {
		return "", errors.New("Se requiere un usuario SAP válido para realizar esta operación")
	}
	//logger.Info(ctx, "USUARIO SAP", logrus.Fields{"UseSap": userSap})
	return userSap, nil
}

func (s *SapService) CancelVendorPayment(id uint) (map[string]interface{}, error) {

	solicitud, err := s.solicitud.GetByID(id)
	if err != nil {
		return nil, err
	}

	filtros := []filter.FieldSearch{
		{Field: "expense_request_id", Value: uint(solicitud.ID), Type: filter.Integer, Operator: "eq"},
		{Field: "status", Value: "A", Type: filter.String, Operator: "eq"},
	}
	desembolso, err := s.desembolso.GetDisbursement(context.Background(), filtros)
	if err != nil {
		log.Printf("Error obteniendo desembolso: %v", err)
		return nil, err
	}

	if desembolso.AccountingEntryNumber == "" {
		return nil, fmt.Errorf("la solicitud no tiene un docEntry asignado, el número de entrada contable está vacío")
	}
	businessUnitId, errBusinessId := s.getBusinessUnitId(*solicitud)
	if errBusinessId != nil {
		return nil, errBusinessId
	}
	autenticacion, _, err := s.Authenticacion(uint(businessUnitId))

	if err != nil {
		log.Printf("Error en autenticación: %v", err)
		return nil, err
	}

	headers := autenticacion.Data.Headers

	// Estructura de datos para la solicitud de anulación
	payload := map[string]interface{}{}

	// Serialización de los datos de la anulación
	jsonPayload, _ := json.Marshal(payload)

	//cancelPath := fmt.Sprintf(config.GlobalConfig.SAP_CANCEL_DISBURSEMENT_PATH, desembolso.AccountingEntryNumber)

	cancelPath := fmt.Sprintf(config.GlobalConfig.SAP_CANCEL_DISBURSEMENT_PATH, desembolso.AccountingEntryNumber)

	// Solicitud de anulación de pago (endpoint puede variar dependiendo del SAP Business One)
	respMap, trace, err := s.cliente.DoRequest(
		config.GlobalConfig.SAP_CANCEL_DISBURSEMENT_METHOD,
		autenticacion.Data.URL+cancelPath,
		headers,
		jsonPayload)

	if err != nil {
		log.Printf("Error en request de anulación: %v", err)

		// Manejo de errores de la respuesta
		var responseError dto.ErrorResponse
		err = stringToModel(trace.Response, &responseError)
		if err != nil {
			return nil, fmt.Errorf("Error al deserializar respuesta de error: %v", err)
		}
		return nil, fmt.Errorf("Error: %s", responseError.Error.Message.Value)
	}

	desembolso.Status = "I"
	desembolso.Canceled = true
	desembolso.CancellationReason = "Anulación desde SAP"
	err = s.desembolso.UpdateByID(desembolso)

	if err != nil {
		return nil, fmt.Errorf("Error actualizando la anualacion del desembolso: %v", err)
	}
	// Si el DocEntry se anuló correctamente, actualizar la base de datos
	/* 	log.Printf("TRACE: %+v", trace)
	   	log.Printf("RESPUESTA MAP: %+v", respMap) */

	// Aquí puedes realizar cualquier lógica adicional, como actualizar la base de datos
	return respMap, nil
}

// JournalEntry crea un asiento contable en SAP a partir de una solicitud de rendición
// #region JOURNALENTRY
func (s *SapService) JournalEntry(ctx context.Context, id uint) (map[string]interface{}, error) {
	userTransaction, errUserTransaction := s.getUserSapCode(ctx)
	if errUserTransaction != nil {
		log.Printf("Error obteniendo usuario SAP: %v", errUserTransaction)
		return nil, errUserTransaction
	}

	var cfg = s.ConfigProv
	get := func(key, def string) string {
		if cfg == nil {
			return def
		}
		v, _ := cfg.GetString(key)
		v = strings.TrimSpace(v)
		if v == "" {
			return def
		}
		return v
	}
	var ivaAccount = get("iva_account", "112700001")
	var expenseAccountClient = get("gasto_a_cuenta_de_cliente_account", "112100003")
	var itAccount = get("it_retenciones_por_pagar_account", "211600008")
	var rcivaAccount = get("rc_iva_retenciones_de_servicio_account", "211600013")
	logPrefix := "[JournalEntry]"

	// Obtener solicitud
	logger.Info(ctx, "OBTENIENDO SOLICITUD", logrus.Fields{
		"module": "sap_journal_entry_service",
		"func":   "Entry",
		"id":     id,
	})
	solicitud, err := s.solicitud.GetByID(id)
	if err != nil {
		logger.Error(ctx, "Obetener solicitud fallida", err, logrus.Fields{
			"module":    "sapbusinessone",
			"layer":     "application",
			"operation": "JournalEntry",
			"id":        id,
		})
		return nil, fmt.Errorf("%s Error obteniendo solicitud: %w", logPrefix, err)
	}

	// Obtener rendición vinculada
	logger.Info(ctx, "OBTENIENDO RENDICION", logrus.Fields{
		"module":         "sap_journal_entry_service",
		"func":           "Entry",
		"request_number": solicitud.RequestNumber,
	})
	rendicion, err := s.rendicion.GetByRequestNumber(solicitud.RequestNumber)
	if err != nil {
		logger.Error(ctx, "Obetener rendicion fallida", err, logrus.Fields{
			"module":         "sapbusinessone",
			"layer":          "application",
			"operation":      "JournalEntry",
			"request_number": solicitud.RequestNumber,
		})
		return nil, fmt.Errorf("%s Error obteniendo rendición: %w", logPrefix, err)
	}

	// Obtener detalles
	// Obtener rendición vinculada
	logger.Info(ctx, "OBTENIENDO DETALLE RENDICION", logrus.Fields{
		"module":       "sap_journal_entry_service",
		"func":         "Entry",
		"rendicion_id": rendicion.ID,
	})
	detallesRendicion, err := s.rendicionDetalle.GetByRendicionCabeceraID(uint(rendicion.ID))
	if err != nil {
		logger.Error(ctx, "Obetener detalle rendicion fallida", err, logrus.Fields{
			"module":    "sapbusinessone",
			"layer":     "application",
			"operation": "JournalEntry",
			"id":        rendicion.ID,
		})
		return nil, fmt.Errorf("%s Error obteniendo detalles de rendición: %w", logPrefix, err)
	}
	// Payload cabecera
	//fixedDate := "2025-07-14T00:00:00Z" // ❗🚧🚧🚧 <- fecha HARDCODEADO en formato ISO8601 (UTC)
	fixedDate := todayMidnightUTCLaPaz()

	serieSAP, errSerie := strconv.Atoi(utils.StringToMap(solicitud.BusinessUnit.SerieSAP)["LIQ"])

	if errSerie != nil {
		// manejar error
		logger.Error(ctx, "Error al obtener serie SAP para liquidación", err, logrus.Fields{
			"module":    "sapbusinessone",
			"layer":     "application",
			"operation": "JournalEntry",
		})
		return nil, fmt.Errorf("Error al obtener serie SAP para liquidación: %w", err)
	}

	entries := []modelsSap.JournalEntryLine{}

	// Crear lista combinada para 'con-factura' y 'sin-factura', y otra para 'deposito'
	var facturaDetalles []models.RendicionDetalle
	var depositoDetalles []models.RendicionDetalle

	// Variables para almacenar los totales de cada tipo
	var totalFactura float64
	var totalDeposito float64

	// Recorrer los detalles y separarlos por tipo de gasto
	for _, detalle := range detallesRendicion {
		if detalle.RespaldoTipo != nil {
			switch *detalle.RespaldoTipo {
			case "con-factura", "sin-factura": // Combinamos 'con-factura' y 'sin-factura' en una sola lista
				facturaDetalles = append(facturaDetalles, *detalle)
				totalFactura += detalle.RespaldoImporte
			case "deposito-transferencia":
				depositoDetalles = append(depositoDetalles, *detalle)
				totalDeposito += detalle.RespaldoImporte
			}
		}
	}
	// Autenticación
	/* 	logger.Info(ctx, "Autenticacion", logrus.Fields{
		"module": "sap_service",
		"func":   "JournalEntry",
	}) */

	businessUnitId, errBusinessId := s.getBusinessUnitId(*solicitud)
	if errBusinessId != nil {
		return nil, errBusinessId
	}
	autenticacion, traceAuth, err := s.Authenticacion(uint(businessUnitId))
	if err != nil {
		logger.Error(ctx, "Autenticacion fallida", err, logrus.Fields{
			"module":    "sapbusinessone",
			"layer":     "application",
			"operation": "JournalEntry",
			"trance":    traceAuth,
		})
		return nil, fmt.Errorf("%s Error en autenticación SAP: %w", logPrefix, err)
	}
	log.Printf("AUTH ID: %v", businessUnitId)
	headers := autenticacion.Data.Headers
	if len(facturaDetalles) > 0 {
		var title = ""
		if solicitud.ExpenseType == "Reembolsable" {
			title = solicitud.Client.CustomerName + "-" + *solicitud.Title // COMENTARIO SAP
		} else {
			title = solicitud.Beneficiary.Name + "-" + *solicitud.Title
		}
		gastosIVA := []models.RendicionDetalle{}
		gastosRCIVA := []models.RendicionDetalle{}
		gastosEXENTOS := []models.RendicionDetalle{}

		//Seprar por tipos de impuestos
		for _, detalle := range facturaDetalles {
			if detalle.Impuesto != nil && *detalle.Impuesto == "13" {
				gastosIVA = append(gastosIVA, detalle)
			} else if detalle.Impuesto != nil && *detalle.Impuesto == "16" {
				gastosRCIVA = append(gastosRCIVA, detalle)
			} else {
				var impuesto = "EXENTO"
				detalle.Impuesto = &impuesto
				gastosEXENTOS = append(gastosEXENTOS, detalle)
				//logger.Info(ctx, "Rendiciones con EXENTO", logrus.Fields{"Cant:": len(gastosEXENTOS)})
			}
		}
		logger.Info(ctx, "RESUMEN RENDICIONES", logrus.Fields{
			"TotalRendiciones":     len(facturaDetalles),
			"RendicionesConIVA":    len(gastosIVA),
			"RendicionesConRCIVA":  len(gastosRCIVA),
			"RendicionesEXENTOS":   len(gastosEXENTOS),
			"TotalImporteFacturas": totalFactura,
		})
		var totalImportIVA float64
		if len(gastosIVA) > 0 {

			for _, value := range gastosIVA {
				neto := FromFloat(value.RespaldoImporte) // centavos
				importeIva := neto.Percent(13)           // 13%
				//var importeIva = value.RespaldoImporte * 0.13
				var importe = value.RespaldoImporte - importeIva.ToFloat()

				journalEntryLineWithIva := modelsSap.NewJournalEntryLine()

				if solicitud.Title == nil {
					return nil, fmt.Errorf("solicitud.Title es nil")
				}

				if value.GastoSubcategoria == nil ||
					value.GastoSubcategoria.CuentaContableNro == nil {
					return nil, fmt.Errorf("cuenta contable no definida")
				}

				if solicitud.Employee.EmployeeSAPCode == "" {
					return nil, fmt.Errorf("EmployeeSAPCode vacío")
				}
				journalEntryLineWithIva.LineID = 0
				journalEntryLineWithIva.AccountCode = *value.GastoSubcategoria.CuentaContableNro
				journalEntryLineWithIva.Debit = importe
				journalEntryLineWithIva.ShortName = *value.GastoSubcategoria.CuentaContableNro
				journalEntryLineWithIva.ContraAccount = solicitud.Employee.EmployeeSAPCode // CODIGO SAP EMPLEADO

				journalEntryLineWithIva.LineMemo = *value.RespaldoConcepto
				logger.Info(ctx, "Cuentas", logrus.Fields{
					"Cuenta Rendicion": value.GastoSubcategoria.CuentaContableNro,
					"Cuenta contable":  expenseAccountClient,
				})
				if value.GastoSubcategoria.CuentaContableNro != nil {
					cuenta := strings.TrimSpace(*value.GastoSubcategoria.CuentaContableNro)
					cuentaClient := strings.TrimSpace(expenseAccountClient)

					if cuenta == cuentaClient {
						journalEntryLineWithIva.ProjectCode = s.getDimension(ctx, value, solicitud, "project")
					} else {
						journalEntryLineWithIva.ProjectCode = s.getDimension(ctx, value, solicitud, "project")
						journalEntryLineWithIva.CostingCode = s.getDimension(ctx, value, solicitud, "costingCode")
						journalEntryLineWithIva.CostingCode2 = s.getDimension(ctx, value, solicitud, "costingCode2")
						var cos3 = s.getDimension(ctx, value, solicitud, "costingCode3")
						journalEntryLineWithIva.CostingCode3 = &cos3
						//invoice data
						journalEntryLineWithIva.UFECHAFAC = &value.RespaldoFecha      // FECHA FACTURA
						journalEntryLineWithIva.UCARDNAME = value.RespaldoRazonSocial // RespaldoRazonSocial                       // RespaldoCodigoAlfanumerico),
						journalEntryLineWithIva.URUC = value.RespaldoNIT              // RespaldoNIT
						journalEntryLineWithIva.UIMPORTE = value.RespaldoImporte
						var valorTipoDoc = "1"
						journalEntryLineWithIva.UTIPODOC = &valorTipoDoc               // 1 = FACTURA | nil  = OTRO
						journalEntryLineWithIva.UNUMFACT = value.RespaldoNumeroFactura //NUMERO FACTURA
						var cef = s.getDimension(ctx, value, solicitud, "cefe")
						journalEntryLineWithIva.UEXXCodigoCefe = &cef
						var valor = "1"
						journalEntryLineWithIva.UEXXFECuf = &valor // Siempre con 1 | para libro de compra

					}
				}

				journalEntryLineWithIva.ControlAccount = *value.GastoSubcategoria.CuentaContableNro

				totalImportIVA = totalImportIVA + importe
				entries = append(entries, *journalEntryLineWithIva)

				journalEntryLineIva := modelsSap.NewJournalEntryLine()
				journalEntryLineIva.AccountCode = ivaAccount
				journalEntryLineIva.Debit = importeIva.ToFloat()
				journalEntryLineIva.ShortName = ivaAccount
				journalEntryLineIva.ContraAccount = ivaAccount
				journalEntryLineIva.LineMemo = *value.RespaldoConcepto
				journalEntryLineIva.ControlAccount = ivaAccount
				totalImportIVA = totalImportIVA + importeIva.ToFloat()
				entries = append(entries, *journalEntryLineIva)
			}
		}
		var totalImportRCIVA float64
		if len(gastosRCIVA) > 0 {

			for _, value := range gastosRCIVA {
				neto := FromFloat(value.RespaldoImporte) // centavos

				// bruto = neto / 0.84  -> aquí necesitas decimal o aceptar un redondeo
				brutoFloat := float64(neto) / 0.84 / 100.0 // vuelves a unidades
				bruto := FromFloat(brutoFloat)             // y lo pasas a centavos redondeado

				importeIva := bruto.Percent(13) // 13%
				importeIt := bruto.Percent(3)   // 3%
				importeTotalTaxes := importeIva + importeIt

				if solicitud.Title == nil {
					return nil, fmt.Errorf("solicitud.Title es nil")
				}

				if value.GastoSubcategoria == nil ||
					value.GastoSubcategoria.CuentaContableNro == nil {
					return nil, fmt.Errorf("cuenta contable no definida")
				}

				if solicitud.Employee.EmployeeSAPCode == "" {
					return nil, fmt.Errorf("EmployeeSAPCode vacío")
				}
				journalEntryLineWithoutIva := modelsSap.NewJournalEntryLine()

				journalEntryLineWithoutIva.LineID = 0
				journalEntryLineWithoutIva.AccountCode = *value.GastoSubcategoria.CuentaContableNro
				journalEntryLineWithoutIva.Debit = value.RespaldoImporte
				journalEntryLineWithoutIva.ShortName = *value.GastoSubcategoria.CuentaContableNro
				journalEntryLineWithoutIva.ContraAccount = solicitud.Employee.EmployeeSAPCode // CODIGO SAP EMPLEADO
				journalEntryLineWithoutIva.LineMemo = *value.RespaldoConcepto                 // COMENTARIO SAP

				if value.GastoSubcategoria.CuentaContableNro != nil {
					cuenta := strings.TrimSpace(*value.GastoSubcategoria.CuentaContableNro)
					cuentaClient := strings.TrimSpace(expenseAccountClient)

					if cuenta == cuentaClient {
						journalEntryLineWithoutIva.ProjectCode = s.getDimension(ctx, value, solicitud, "project")

					} else {
						journalEntryLineWithoutIva.ProjectCode = s.getDimension(ctx, value, solicitud, "project")
						journalEntryLineWithoutIva.CostingCode = s.getDimension(ctx, value, solicitud, "costingCode")
						journalEntryLineWithoutIva.CostingCode2 = s.getDimension(ctx, value, solicitud, "costingCode2")
						var cos3 = s.getDimension(ctx, value, solicitud, "costingCode3")
						journalEntryLineWithoutIva.CostingCode3 = &cos3
					}
				}

				journalEntryLineWithoutIva.ControlAccount = *value.GastoSubcategoria.CuentaContableNro
				var cef1 = s.getDimension(ctx, value, solicitud, "cefe")
				journalEntryLineWithoutIva.UEXXCodigoCefe = &cef1

				totalImportRCIVA = totalImportRCIVA + value.RespaldoImporte
				entries = append(entries, *journalEntryLineWithoutIva)

				journalEntryLineTaxes := modelsSap.NewJournalEntryLine()

				journalEntryLineTaxes.LineID = 0
				journalEntryLineTaxes.AccountCode = *value.GastoSubcategoria.CuentaContableNro
				journalEntryLineTaxes.Debit = importeTotalTaxes.ToFloat()
				journalEntryLineTaxes.ShortName = *value.GastoSubcategoria.CuentaContableNro
				journalEntryLineTaxes.ContraAccount = solicitud.Employee.EmployeeSAPCode // CODIGO SAP EMPLEADO
				journalEntryLineTaxes.LineMemo = *value.RespaldoConcepto                 // COMENTARIO SAP

				if value.GastoSubcategoria.CuentaContableNro != nil {
					cuenta := strings.TrimSpace(*value.GastoSubcategoria.CuentaContableNro)
					cuentaClient := strings.TrimSpace(expenseAccountClient)

					if cuenta == cuentaClient {
						journalEntryLineTaxes.ProjectCode = s.getDimension(ctx, value, solicitud, "project")

					} else {
						journalEntryLineTaxes.ProjectCode = s.getDimension(ctx, value, solicitud, "project")
						journalEntryLineTaxes.CostingCode = s.getDimension(ctx, value, solicitud, "costingCode")
						journalEntryLineTaxes.CostingCode2 = s.getDimension(ctx, value, solicitud, "costingCode2")
						var cos3 = s.getDimension(ctx, value, solicitud, "costingCode3")
						journalEntryLineTaxes.CostingCode3 = &cos3

					}
				}

				journalEntryLineTaxes.ControlAccount = *value.GastoSubcategoria.CuentaContableNro

				var cef = s.getDimension(ctx, value, solicitud, "cefe")
				journalEntryLineTaxes.UEXXCodigoCefe = &cef

				entries = append(entries, *journalEntryLineTaxes)

				journalEntryLineIt := modelsSap.NewJournalEntryLine()
				journalEntryLineIt.AccountCode = itAccount
				journalEntryLineIt.Credit = importeIt.ToFloat()
				journalEntryLineIt.ShortName = itAccount
				journalEntryLineIt.ContraAccount = itAccount
				journalEntryLineIt.LineMemo = *value.RespaldoConcepto
				journalEntryLineIt.ControlAccount = itAccount

				entries = append(entries, *journalEntryLineIt)

				journalEntryLineIva := modelsSap.NewJournalEntryLine()
				journalEntryLineIva.AccountCode = rcivaAccount
				journalEntryLineIva.Credit = importeIva.ToFloat()
				journalEntryLineIva.ShortName = rcivaAccount
				journalEntryLineIva.ContraAccount = rcivaAccount
				journalEntryLineIva.LineMemo = *value.RespaldoConcepto
				journalEntryLineIva.ControlAccount = rcivaAccount

				entries = append(entries, *journalEntryLineIva)

			}
		}

		var totalImportExcentos float64
		if len(gastosEXENTOS) > 0 {
			for _, value := range gastosEXENTOS {

				journalEntryLineEX := modelsSap.NewJournalEntryLine()

				if solicitud.Title == nil {
					return nil, fmt.Errorf("solicitud.Title es nil")
				}

				if value.GastoSubcategoria == nil ||
					value.GastoSubcategoria.CuentaContableNro == nil {
					return nil, fmt.Errorf("cuenta contable no definida")
				}

				if solicitud.Employee.EmployeeSAPCode == "" {
					return nil, fmt.Errorf("EmployeeSAPCode vacío")
				}
				journalEntryLineEX.LineID = 0
				journalEntryLineEX.AccountCode = *value.GastoSubcategoria.CuentaContableNro
				journalEntryLineEX.Debit = value.RespaldoImporte
				journalEntryLineEX.ShortName = *value.GastoSubcategoria.CuentaContableNro
				journalEntryLineEX.ContraAccount = solicitud.Employee.EmployeeSAPCode // CODIGO SAP EMPLEADO
				journalEntryLineEX.LineMemo = *value.RespaldoConcepto                 // COMENTARIO SAP

				if value.GastoSubcategoria.CuentaContableNro != nil {
					cuenta := strings.TrimSpace(*value.GastoSubcategoria.CuentaContableNro)
					cuentaClient := strings.TrimSpace(expenseAccountClient)

					if cuenta == cuentaClient {
						journalEntryLineEX.ProjectCode = s.getDimension(ctx, value, solicitud, "project")
					} else {
						journalEntryLineEX.ProjectCode = s.getDimension(ctx, value, solicitud, "project")
						journalEntryLineEX.CostingCode = s.getDimension(ctx, value, solicitud, "costingCode")
						journalEntryLineEX.CostingCode2 = s.getDimension(ctx, value, solicitud, "costingCode2")
						var cos3 = s.getDimension(ctx, value, solicitud, "costingCode3")
						journalEntryLineEX.CostingCode3 = &cos3
					}
				}

				journalEntryLineEX.ControlAccount = *value.GastoSubcategoria.CuentaContableNro
				var cef = s.getDimension(ctx, value, solicitud, "cefe")
				journalEntryLineEX.UEXXCodigoCefe = &cef

				totalImportExcentos = totalImportExcentos + value.RespaldoImporte
				entries = append(entries, *journalEntryLineEX)
			}
		}

		journalEntryLineCredit := modelsSap.NewJournalEntryLine()
		journalEntryLineCredit.AccountCode = solicitud.Employee.EmployeeSAPCode
		journalEntryLineCredit.Credit = totalImportIVA + totalImportRCIVA + totalImportExcentos
		journalEntryLineCredit.ShortName = solicitud.Employee.EmployeeSAPCode
		journalEntryLineCredit.ContraAccount = ""
		journalEntryLineCredit.LineMemo = title
		journalEntryLineCredit.ControlAccount = solicitud.Employee.AssociatedAccount
		entries = append(entries, *journalEntryLineCredit)

		journal := modelsSap.NewJournalEntry()
		journal.ReferenceDate = fixedDate
		journal.Memo = title
		journal.TaxDate = fixedDate
		journal.Series = serieSAP
		journal.DueDate = fixedDate
		journal.JournalEntryLines = entries

		//logger.Info(ctx, "JOURNAL", logrus.Fields{"payload": journal})

		journal.U_UsuarioWeb = userTransaction

		// 8. Serializar y mostrar payload
		jsonPayload, err := json.MarshalIndent(journal, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("%s Error serializando payload: %w", logPrefix, err)
		}

		// Configuración del servicio SAP JournalEntries
		url := autenticacion.Data.URL + config.GlobalConfig.SAP_JOURNAL_ENTRIES_PATH
		method := config.GlobalConfig.SAP_JOURNAL_ENTRIES_METHOD
		//fmt.Printf("%s  Consumirá endpoint: [%s] %s\n", logPrefix, method, url)

		logger.Info(ctx, "Enviaa a JournalEntry", logrus.Fields{
			"module":  "sap_service",
			"func":    "JournalEntry",
			"payload": string(jsonPayload),
		})

		respMap, trace, err := s.cliente.DoRequest(method, url, headers, jsonPayload)

		if err != nil {
			logger.Error(ctx, "Error al crear liquidación", err, logrus.Fields{
				"module":    "sapbusinessone",
				"layer":     "application",
				"operation": "JournalEntry",
				"trance":    trace,
			})
			sapMsg := extractSAPErrorMessage(trace)
			return nil, fmt.Errorf("%s", sapMsg)
		}
		logger.Error(ctx, "TRACE", err, logrus.Fields{"Request": trace.RequestBody, "Response": trace.Response})
		JdtNum, ok := respMap["JdtNum"].(float64)
		if !ok {
			return nil, fmt.Errorf("JdtNum inválido o ausente en respMap: %T", respMap["JdtNum"])
		}
		transNunber := fmt.Sprintf("%.0f", JdtNum)
		respJournalEntries, err := s.GetAccountingEntryNumber(transNunber, *solicitud)
		if err != nil {
			return nil, err
		}

		Number, ok := respJournalEntries["Number"].(float64)
		nroAsiento := fmt.Sprintf("%.0f", Number)
		solicitud.NroAsientoSAP = &nroAsiento
		logger.Info(ctx, "Nro. Asiento JournalEntry", logrus.Fields{"Nro. Asiento": nroAsiento})
	}

	if len(depositoDetalles) > 0 {
		docNum, err := s.IcomingPayments(ctx, depositoDetalles, *solicitud, headers, autenticacion.Data.URL, userTransaction)
		if err != nil {
			return nil, err
		}
		solicitud.NroPagoSAP = &docNum
		//logger.Info(ctx, "Nro. documentos incomingPayments", logrus.Fields{"Nro. documentos": docNum})
	}

	now := time.Now()
	solicitud.FCreateSAP = &now

	// Actualizar desembolso en BD
	err = s.solicitud.UpdateByID(solicitud)
	if err != nil {
		logger.Error(ctx, "Error al actualizar la solicitud", err, logrus.Fields{
			"module": "sap_service",
			"func":   "EnviarJournalEntry",
			"reqNo":  solicitud.RequestNumber,
		})
		return nil, err
	}
	var res map[string]interface{}
	return res, nil
}

func (s *SapService) getDimension(ctx context.Context, value models.RendicionDetalle, solicitud *admModels.ExpenseRequest, name string) string {
	var isReembolsable bool
	if solicitud.ExpenseType == "Reembolsable" {
		isReembolsable = true
	}
	if name == "project" {
		if isReembolsable {
			return solicitud.Project.Code
		} else {
			if value.CodeProject != nil {
				return *value.CodeProject
			}
		}
	}
	if name == "costingCode" {
		if isReembolsable {
			if solicitud.Project.URegional != nil && *solicitud.Project.URegional != "" {
				regional, errRegion := s.regionalPort.GetByURegional(ctx, *solicitud.Project.URegional)
				if errRegion != nil {
					logger.Error(ctx, "Proyecto no cuenta con regional", errRegion, logrus.Fields{"project_id": solicitud.Project.ID})
					regional.Code = ""
				}
				return regional.Code
			}
			return ""
		} else {
			if value.CodeRegion != nil {
				return *value.CodeRegion
			}
		}
	}
	if name == "costingCode2" {
		if isReembolsable && solicitud.Project.UAreaProyectoC != nil {
			return *solicitud.Project.UAreaProyectoC
		}
	}
	if name == "costingCode3" {
		if !isReembolsable && value.CodeArea != nil {
			return *value.CodeArea
		}
	}
	if name == "cefe" {
		if !isReembolsable && value.CodeCenterCost != nil {
			return *value.CodeCenterCost
		}
	}
	return ""
}

// Money representa centavos (1 = 0.01 Bs)
type Money int64

func FromFloat(v float64) Money {
	return Money(math.Round(v * 100))
}

func (m Money) ToFloat() float64 {
	return float64(m) / 100
}

func (m Money) Percent(p float64) Money {
	return Money(math.Round(float64(m) * p / 100.0))
}
func (s *SapService) IcomingPayments(ctx context.Context, depositoDetalles []models.RendicionDetalle, solicitud admModels.ExpenseRequest, headers map[string]string, authURL, userTransaction string) (string, error) {
	controlAccount := strings.TrimSpace(solicitud.Employee.AssociatedAccount)

	businessUnitId, errBusinessId := s.getBusinessUnitId(solicitud)
	if errBusinessId != nil {
		return "", errBusinessId
	}
	autenticacion, traceAuth, err := s.Authenticacion(uint(businessUnitId))
	if err != nil {
		logger.Error(ctx, "Autenticacion fallida", err, logrus.Fields{
			"module":    "sapbusinessone",
			"layer":     "application",
			"operation": "JournalEntry",
			"trance":    traceAuth,
		})
		return "", fmt.Errorf("Error en autenticación SAP: %w", err)
	}
	headers1 := autenticacion.Data.Headers

	serieSap, err := strconv.ParseInt(utils.StringToMap(solicitud.BusinessUnit.SerieSAP)["INCPAY"], 10, 64)
	if err != nil {
		// manejar error
	}
	var docNums []string
	for _, detalle := range depositoDetalles {
		var incomingPayment modelsSap.JournalEntryRequest
		incomingPayment.DocType = "rCustomer"
		incomingPayment.DocDate = formatDateToBoliviaTime(time.Now(), config.GlobalConfig.SAP_DISBURSEMENT_FORMAT_DATE)
		incomingPayment.CardCode = solicitud.Employee.EmployeeSAPCode
		incomingPayment.DocCurrency = solicitud.CurrencyType.CurrCode
		incomingPayment.TransferAccount = solicitud.BusinessUnitBankAccount.AssociatedAccountCode
		incomingPayment.TransferSum = detalle.RespaldoImporte
		incomingPayment.TransferDate = formatDateToBoliviaTime(time.Now(), config.GlobalConfig.SAP_DISBURSEMENT_FORMAT_DATE)
		incomingPayment.TransferReference = ""
		incomingPayment.Remarks = safeStringPtr(solicitud.Title)
		incomingPayment.JournalRemarks = safeStringPtr(solicitud.Title)
		incomingPayment.TaxDate = formatDateToBoliviaTime(time.Now(), config.GlobalConfig.SAP_DISBURSEMENT_FORMAT_DATE)
		incomingPayment.Series = int(serieSap)
		incomingPayment.DocTypte = "rCustomer"
		incomingPayment.DueDate = formatDateToBoliviaTime(time.Now(), config.GlobalConfig.SAP_DISBURSEMENT_FORMAT_DATE)
		incomingPayment.ControlAccount = controlAccount
		incomingPayment.U_UsuarioWeb = userTransaction

		// Asignación de flujo de caja
		var cashFlow []modelsSap.CashFlowAssignment
		var cash modelsSap.CashFlowAssignment

		cashFlowLineItemID, errID := strconv.Atoi(*detalle.PosicionPrincipal)
		
		if errID != nil {
			logger.Error(ctx, "Error: cashFlowLineItemID no encontrado", err, logrus.Fields{
				"module":    "sapbusinessone",
				"layer":     "application",
				"operation": "IncommingPayments",
				"type":      "config",
			})
			return "", fmt.Errorf("cashFlowLineItemID no encontrado: %w", err)
		}

		cash.CashFlowLineItemID = cashFlowLineItemID
		cash.PaymentMeans = "pmtBankTransfer"
		cash.AmountLC = detalle.RespaldoImporte
		cash.JDTLineId = 0 

		cashFlow = append(cashFlow, cash)

		incomingPayment.CashFlowAssignments = cashFlow
		logger.Info(ctx, "INCOMMING PAYMENT", logrus.Fields{"payload": incomingPayment})
		jsonPayload, err := json.Marshal(incomingPayment)
		if err != nil {
			logger.Error(ctx, "Error construyendo JSON de JournalEntryRequest", err, logrus.Fields{
				"module":    "sapbusinessone",
				"layer":     "application",
				"operation": "IncommingPayments",
				"reqNo":     solicitud.RequestNumber,
			})
			return "", fmt.Errorf("marshal JournalEntryRequest: %w", err)
		}

		url := autenticacion.Data.URL + config.GlobalConfig.SAP_INCOMINGPAYMENTS_PATH
		method := config.GlobalConfig.SAP_INCOMINGPAYMENTS_METHOD
		logger.Info(ctx, "ENVIANDO A INCOMING PAYMENTS", logrus.Fields{
			"module": "sap_service",
			"func":   "EnviarJournalEntry",
			"reqNo":  solicitud.RequestNumber,
		})

		respIncoming, trace, err := s.cliente.DoRequest(method, url, headers1, jsonPayload)
		if err != nil {
			logger.Error(ctx, "Error en DoRequest hacia SAP IncommingPayments", err, logrus.Fields{
				"module":    "sapbusinessone",
				"layer":     "application",
				"operation": "IncommingPayments",
				"reqNo":     solicitud.RequestNumber,
				"trace":     trace,
				"url":       url,
				"payload":   string(jsonPayload),
			})
			return "", err
		}
		logger.Info(ctx, "Respuesta SAP IncommingPayments OK", logrus.Fields{
			"module": "sap_service",
			"func":   "IncommingPayments",
			"reqNo":  solicitud.RequestNumber,
			"trace":  trace,
		})

		if docNumber, ok := respIncoming["DocNum"].(float64); ok {
			nroAsiento := fmt.Sprintf("%.0f", docNumber)
			docNums = append(docNums, nroAsiento)

		} else {
			logger.Error(ctx, "Error al convertir DocNum", nil, logrus.Fields{
				"module":    "sapbusinessone",
				"layer":     "application",
				"operation": "IncommingPayments",
				"docNum":    respIncoming["DocNum"],
			})
			return "", fmt.Errorf("Error al convertir DocNum")
		}
	}
	result := strings.Join(docNums, ",")

	return result, nil
}

func (s *SapService) Authenticacion(id uint) (*dto.Response, *dto.RequestTrace, error) {
	url := config.GlobalConfig.AUTH_ENDPOINT

	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": config.GlobalConfig.AUTH_AUTORIZATION,
	}

	// Crea el cuerpo de la solicitud con el id recibido
	body := []byte(fmt.Sprintf(`{"id": %d}`, id))
	log.Printf("REQUEST MAP: %+v", body)
	// Hacer la solicitud usando el cliente genérico
	response, trace, err := s.cliente.DoRequest(config.GlobalConfig.AUTH_METHOD, url, headers, body)

	// Manejo de errores
	if err != nil {
		log.Println("Error en la solicitud: ", err)

		return nil, nil, err
	}

	// Deserializar la respuesta en el modelo de dto.Response
	var responseModel dto.Response
	err = mapToModel(response, &responseModel)
	if err != nil {
		log.Println("Error al deserializar la respuesta: ", err)
		return nil, nil, err
	}
	log.Printf("TRACE: %+v", trace)
	log.Printf("RESPUESTA MAP: %+v", response)
	return &responseModel, trace, nil
}

// mapToModel convierte un mapa genérico en el modelo ResponseModel
func mapToModel(data map[string]interface{}, model *dto.Response) error {
	// Utiliza json.Marshal y json.Unmarshal para convertir el mapa en el modelo
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	err = json.Unmarshal(jsonData, model)
	if err != nil {
		return err
	}

	return nil
}

func stringToModel(data string, model *dto.ErrorResponse) error {
	// Deserializar directamente la cadena JSON en el modelo
	err := json.Unmarshal([]byte(data), model)
	if err != nil {
		return err
	}
	return nil
}

// Función para convertir fecha a string con formato ISO 8601 (zona horaria de Bolivia)
func formatDateToBoliviaTime(date time.Time, formato string) string {
	// Si la fecha es cero, asignar la fecha actual
	if date.IsZero() {
		logger.Log.Error("Date is zero")
		date = time.Now() // Usar la fecha actual
	}

	// Formatear la fecha según el formato especificado (sin zona horaria)
	return date.Format(formato)
}

func safeStringPtr(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return *ptr
}

// helper: devuelve "YYYY-MM-DDT00:00:00Z" usando el día actual de La Paz
func todayMidnightUTCLaPaz() string {
	loc, err := time.LoadLocation("America/La_Paz")
	if err != nil {
		loc = time.Local
	}
	now := time.Now().In(loc)
	// Tomamos el año/mes/día según La Paz y lo representamos a las 00:00:00 en UTC (Z)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
}

func extractSAPErrorMessage(trace *dto.RequestTrace) string {
	if trace == nil || trace.Response == "" {
		return "Error desconocido en SAP"
	}

	var sapError struct {
		Error struct {
			Code    int `json:"code"`
			Message struct {
				Lang  string `json:"lang"`
				Value string `json:"value"`
			} `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal([]byte(trace.Response), &sapError); err != nil {
		return "Error al procesar respuesta SAP"
	}

	if sapError.Error.Message.Value != "" {
		return sapError.Error.Message.Value
	}
	return "Error no especificado en SAP"
}

func StringOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (s *SapService) getBusinessUnitId(solicitud admModels.ExpenseRequest) (uint, error) {
	if solicitud.ExpenseType == "Reembolsable" {
		var cfg = s.ConfigProv
		get := func(key, def string) string {
			if cfg == nil {
				return def
			}
			v, _ := cfg.GetString(key)
			v = strings.TrimSpace(v)
			if v == "" {
				return def
			}
			return v
		}
		var businessProjectIds = get("business_id_project", "")

		if solicitud.Project.CompanyDB != nil {
			if strings.Contains(businessProjectIds, *solicitud.Project.CompanyDB) {
				if solicitud.Project.CompanyDB != nil {
					val, err := strconv.ParseUint(*solicitud.Project.CompanyDB, 10, 64)
					if err != nil {
						return 0, fmt.Errorf("CompanyDB no es un número válido: %w", err)
					}
					return uint(val), nil
				}
				return 0, fmt.Errorf("CompanyDB no valido")
			}
		} else {
			return 0, fmt.Errorf("CompanyDB no valido")
		}
	}
	return uint(solicitud.BusinessUnitID), nil
}
