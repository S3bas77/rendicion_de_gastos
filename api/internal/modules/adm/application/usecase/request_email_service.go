package usecase

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/modules/adm/infrastructure/repository"
	masterport "GoTest/internal/modules/masters/domain/ports"
	masterRepository "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/utils/filter"
	"context"
	"log"
	"strconv"
	"time"

	emailtpl "GoTest/internal/utils/email"
	"fmt"

	"github.com/sirupsen/logrus"
)

type RequestEmailService struct {
	requestPort      ports.RequestPort
	requestEventPort ports.RequestEventsPort
	userPort         ports.UsuarioPort
	clientePort      masterport.SapCustomerPort
	ParametrosPort   ports.ParametrosPort
	EmailSvc         EmailService // 👈 usa tu interfaz (SMTPEmailService cumple)
	ConfigProv       ports.RedisConfigProvider
	Config           *config.Config
	Log              logrus.Entry
	disbursement     masterport.DisbursementPort
}

func NewRequestEmailService(email EmailService, redis ports.RedisConfigProvider, configuracion *config.Config) *RequestEmailService {
	requestPort := repository.NewRequestRepository(config.DB)
	requestEventPort := repository.NewRequestEventsRepository(config.DB)
	userPort := repository.NewUsuarioRepository(config.DB)
	parametrosPort := repository.NewParametrosRepository(config.DB)
	disbursement := masterRepository.NewDisbursementRepository(config.DB)
	log := logrus.WithFields(logrus.Fields{
		"func": "SomeMethodToHandleRequest",
	})
	return &RequestEmailService{requestPort: requestPort, requestEventPort: requestEventPort, userPort: userPort, ParametrosPort: parametrosPort, EmailSvc: email, ConfigProv: redis, Config: configuracion, disbursement: disbursement, Log: *log}
}

// SendTaskNotificationEmail construye y envía un correo de notificación sobre la asignación de una tarea
func (r *RequestEmailService) SendTaskNotificationEmail(idSolicitud uint, tipo string, message string) error {
	// Construir el enlace de la tarea

	solicitud, err := r.requestPort.GetByID(idSolicitud)
	if err != nil {
		return err
	}
	// Datos de branding y tarea
	branding := emailtpl.LoadBrandingAsignation(r.ConfigProv, r.Config.AppName, &r.Log)

	data := emailtpl.TaskTplData{
		AppName:     branding.AppName,
		Nombre:      solicitud.UsuarioAsignado.NombreCompleto,
		TareaNombre: solicitud.TaskName, // Ejemplo
		//Descripcion:      *solicitud.Title,       // Ejemplo
		Descripcion:      message,                // Ejemplo
		FechaVencimiento: *solicitud.Description, // Ejemplo
		NumeroSolicitud:  solicitud.RequestNumber,
		MontoSolicitud:   solicitud.Amount,
		LinkTarea:        "",
		LogoURL:          branding.LogoURL,
		Direccion:        branding.Direccion,
		Telefono:         branding.Telefono,
		EmailContacto:    branding.EmailContacto,
		Year:             branding.Year,
		ColorHeaderBG:    branding.ColorHeaderBG,
		ColorAccent:      branding.ColorAccent,
		ColorFooterText:  branding.ColorFooterText,
		ColorFooterMuted: branding.ColorFooterMuted,
		ColorBodyBG:      branding.ColorBodyBG,
	}

	body, err := emailtpl.RenderTaskEmailHTML(emailtpl.DefaultTaskTemplate, data)

	switch tipo {
	case "exception_false":
		if solicitud.ExpenseType == "Reembolsable" {
			limiteMora, err := r.ParametrosPort.GetByCodigo("dias_mora_maxima_cliente")
			if err != nil || limiteMora == nil {
				log.Printf("Error al obtener el parámetro dias_mora_maxima_cliente: %v", err)
				limiteMora = &models.Parametros{Valor: "0"}
			}
			limiteMonto, err := r.ParametrosPort.GetByCodigo("monto_aprobacion_automatica_max_bs")
			if err != nil || limiteMora == nil {
				log.Printf("Error al obtener el parámetro dias_mora_maxima_cliente: %v", err)
				limiteMonto = &models.Parametros{Valor: "0"}
			}

			data.MoraActual = solicitud.Client.CfgMoraLimitDays
			data.MoraPermitida = limiteMora.Valor
			data.MontoPermitido = limiteMonto.Valor
			body, err = emailtpl.RenderTaskEmailHTML(emailtpl.MoraOMontoTemplate, data)
			if err != nil {
				return fmt.Errorf("error al renderizar la plantilla de tarea: %v", err)
			}
		} else {
			return fmt.Errorf("la notificación de mora excedida solo aplica para solicitudes reembolsables")
		}
		break
	case "correction_request":
		body, err = emailtpl.RenderTaskEmailHTML(emailtpl.SolicitudCorreccionTemplate, data)
		if err != nil {
			return fmt.Errorf("error al renderizar la plantilla de tarea: %v", err)
		}
		break
	case "rejected_request":
		body, err = emailtpl.RenderTaskEmailHTML(emailtpl.SolicitudRechazadaTemplate, data)
		if err != nil {
			return fmt.Errorf("error al renderizar la plantilla de tarea: %v", err)
		}
		break

	case "accepted_request":
		body, err = emailtpl.RenderTaskEmailHTML(emailtpl.SolicitudAprobadaTemplate, data)
		if err != nil {
			return fmt.Errorf("error al renderizar la plantilla de tarea: %v", err)
		}
		break

	case "desembolso_request":

		rf := make([]filter.FieldSearch, 0, 1)
		rf = append(rf, filter.FieldSearch{
			Field: "expense_request_id", Type: filter.Integer, Operator: "eq", Value: solicitud.ID,
		})
		desembolso, err := r.disbursement.GetDisbursement(context.Background(), rf)
		if err != nil {
			return err
		}

		loc, _ := time.LoadLocation("America/Lima")
		t := desembolso.SapDisbursementsDate.In(loc)

		data.FechaDesembolso = t.Format("02/01/2006 15:04")
		data.ReferenciaDesembolso = desembolso.ExpenseType
		data.CuentaDesembolso = solicitud.BusinessUnitBankAccount.AccountNumber
		body, err = emailtpl.RenderTaskEmailHTML(emailtpl.SolicitudDesembolsoTemplate, data)
		if err != nil {
			return fmt.Errorf("error al renderizar la plantilla de tarea: %v", err)
		}
		break

	case "reprogrammed_request":

		if solicitud.ExpenseType == "Reembolsable" {
			data.FechaPresentacion = strconv.Itoa(solicitud.Client.CfgDiaMesRendition)
			body, err = emailtpl.RenderTaskEmailHTML(emailtpl.SolicitudReprogramadaTemplate, data)
			if err != nil {
				return fmt.Errorf("error al renderizar la plantilla de tarea: %v", err)
			}
		} else {
			return fmt.Errorf("la notificación de mora excedida solo aplica para solicitudes reembolsables")
		}
		break
	case "liquidacion_request":
		data.Nombre = solicitud.UsuarioOwner.NombreCompleto
		body, err = emailtpl.RenderTaskEmailHTML(emailtpl.CierreSolicituTempleate, data)
		if err != nil {
			return fmt.Errorf("error al renderizar la plantilla de tarea: %v", err)
		}
		break
	case "reembolso_request":
		data.Nombre = solicitud.UsuarioOwner.NombreCompleto
		body, err = emailtpl.RenderTaskEmailHTML(emailtpl.ReembolsoTemplate, data)
		if err != nil {
			return fmt.Errorf("error al renderizar la plantilla de tarea: %v", err)
		}
		break
	default:
		break

	}

	// Renderizar el correo
	if err != nil {
		return fmt.Errorf("error al renderizar la plantilla de tarea: %v", err)
	}

	// Crear el correo
	subject := emailtpl.BuildTaskSubject(branding.AppName)
	switch tipo {
	case "liquidacion_request":
		subject = fmt.Sprintf("[%s] Cierre", branding.AppName)
	case "reembolso_request":
		subject = fmt.Sprintf("[%s] Reembolso", branding.AppName)
	default:
		break
	}

	reqMail := EmailRequest{
		To: solicitud.UsuarioAsignado.Correo,
		//To:      "mbprueba@myapps.bo",
		Subject: subject,
		Body:    body,
	}

	// Enviar el correo
	if err := r.EmailSvc.SendEmail(reqMail); err != nil {
		return fmt.Errorf("error al enviar el correo de notificación de tarea: %v", err)
	}

	return nil
}

// Actualiza la función de notificación con los detalles de vencimiento y fechas.
// IMPORTS sugeridos:
// import (
//   "context"
//   "fmt"
//   "strconv"
//   "time"
//   emailtpl "GoTest/internal/utils/email"
//   "GoTest/internal/modules/adm/domain/filter"
// )

func (r *RequestEmailService) SendExpirationNotificationEmail() error {
	// 1) No enviar sábados ni domingos (usa timezone si lo tienes en config)
	now := time.Now()
	if wd := now.Weekday(); wd == time.Saturday || wd == time.Sunday {
		r.Log.Infof("SendExpirationNotificationEmail: fin de semana (%v), no se envían correos", wd)
		return nil
	}

	// 2) Leer días desde Redis (fallback=3)
	daysBefore := 3
	if s, err := r.ConfigProv.GetString("notify_days_before_expiration"); err == nil {
		if v, convErr := strconv.Atoi(s); convErr == nil && v > 0 {
			daysBefore = v
		}
	}

	// 3) Listar solicitudes activas
	rf := make([]filter.FieldSearch, 0, 1)
	rf = append(rf, filter.FieldSearch{
		Field: "jbpm_instance_state", Type: filter.String, Operator: "eq", Value: "STATE_ACTIVE",
	})

	reqs, _, err := r.requestPort.ListAll(context.Background(), rf, "", filter.Pagination{PageSize: 9999})
	if err != nil {
		return fmt.Errorf("error al obtener las solicitudes: %w", err)
	}

	// 2) Pasar de []*T a []T (evita nil y permite enriquecer seguro)
	solicitudes := make([]models.ExpenseRequest, 0, len(reqs))
	requestNumbers := make(map[string]struct{}, len(reqs))
	for _, ptr := range reqs {
		if ptr == nil {
			continue
		}
		solicitudes = append(solicitudes, *ptr)
		if ptr.RequestNumber != "" {
			requestNumbers[ptr.RequestNumber] = struct{}{}
		}
	}

	// 3) Enriquecimiento: eventos por solicitud (opcional, solo si hay RN)
	if len(requestNumbers) > 0 {
		// armar filtros: request_number == <cada número>
		evFilters := make([]filter.FieldSearch, 0, len(requestNumbers))
		for rn := range requestNumbers {
			evFilters = append(evFilters, filter.FieldSearch{
				Field:    "request_number",
				Value:    rn,
				Type:     filter.String,
				Operator: filter.OpEQ,
			})
		}

		// pageSize amplio para traer todos los eventos de una sola vez
		eventos, _, err := r.requestEventPort.ListAll(context.Background(), evFilters, filter.Pagination{
			Page:     1,
			PageSize: len(requestNumbers) * 50, // ajusta si lo necesitas
			SortBy:   "id",
			SortDesc: true,
		})
		if err != nil {
			// No abortamos todo el endpoint por fallo de enriquecimiento
			log.Printf("[ListAll] warning: no se pudieron cargar eventos: %v", err)
		} else {
			// Mapear por clave compuesta (task_id-request_number) o por RN, según tu modelo
			// Si cada solicitud quiere su slice completo de eventos, agrupa por RN:
			byRN := make(map[string][]*models.ExpenseRequestEvents, len(requestNumbers))
			lastOpenByRN := make(map[string]*models.ExpenseRequestEvents, len(requestNumbers))

			for _, ev := range eventos {
				if ev == nil || ev.RequestNumber == "" {
					continue
				}
				rn := ev.RequestNumber

				byRN[ev.RequestNumber] = append(byRN[ev.RequestNumber], ev)
				// Si es un evento "abierto"
				if ev.EndDate == nil && ev.ID != 0 {
					// Si no hay uno guardado o este tiene un ID mayor, lo reemplazamos
					if curr, ok := lastOpenByRN[rn]; !ok || ev.ID > curr.ID {
						lastOpenByRN[rn] = ev
					}
				}
			}

			// Asignar a cada solicitud
			for i := range solicitudes {
				rn := solicitudes[i].RequestNumber
				if rn == "" {
					continue
				}
				if slice, ok := byRN[rn]; ok {
					// si tu modelo es .ExpenseRequestEvents [] *ExpenseRequestEvents
					solicitudes[i].ExpenseRequestEvents = slice
					if last := lastOpenByRN[rn]; last != nil {
						solicitudes[i].ExpenseRequestEvent = last
					}
				}
			}
		}

		// 4) Recorrer y notificar
		for _, solicitud := range solicitudes {
			// a) Tomar la fecha límite. Si tu modelo tiene punteros, valida nil.
			if solicitud.ExpenseRequestEvent == nil {
				// Si no hay evento “actual”, puedes intentar buscar el último en ExpenseRequestEvents.
				// Aquí seguimos simple y continuamos.
				continue
			}

			deadlineStr := solicitud.ExpenseRequestEvent.DeadlineStatus
			// Algunos registros pueden traer "0001-01-01T00:00:00Z" o vacío
			if &deadlineStr == nil {
				continue
			}

			// b) ¿Está vencida o dentro de X días?
			//    Notificamos si: deadline <= now  (vencida)
			//    o deadline - now <= daysBefore
			if deadlineStr.After(now) {
				hoursToDeadline := deadlineStr.Sub(now).Hours()
				if hoursToDeadline > float64(daysBefore*24) {
					continue // aún falta más de X días
				}
			}
			// Si ya venció, también enviamos (no cae en el continue)

			// c) Armar datos de template
			branding := emailtpl.LoadBrandingAsignation(r.ConfigProv, r.Config.AppName, &r.Log)
			nombre := ""

			nombre = solicitud.UsuarioAsignado.NombreCompleto

			tarea := solicitud.TaskName
			titulo := ""
			if solicitud.Title != nil {
				titulo = *solicitud.Title
			}

			data := emailtpl.TaskTplData{
				AppName:          branding.AppName,
				Nombre:           nombre,
				TareaNombre:      tarea,
				Descripcion:      titulo,
				FechaVencimiento: deadlineStr.Format("02-Jan-2006"),
				LinkTarea:        "",
				LogoURL:          branding.LogoURL,
				Direccion:        branding.Direccion,
				Telefono:         branding.Telefono,
				EmailContacto:    branding.EmailContacto,
				Year:             branding.Year,
				ColorHeaderBG:    branding.ColorHeaderBG,
				ColorAccent:      branding.ColorAccent,
				ColorFooterText:  branding.ColorFooterText,
				ColorFooterMuted: branding.ColorFooterMuted,
				ColorBodyBG:      branding.ColorBodyBG,
			}

			body, err := emailtpl.RenderTaskEmailHTML(emailtpl.RecordatorioTemplate, data)
			if err != nil {
				r.Log.Errorf("Solicitud %s: error renderizando plantilla: %v", solicitud.RequestNumber, err)
				continue
			}

			to := ""

			to = solicitud.UsuarioAsignado.Correo
			//to = "mbprueba@myapps.bo"

			// Si no hay correo, evita fallar
			if to == "" {
				r.Log.Warnf("Solicitud %s: usuario asignado sin correo, se omite envío", solicitud.RequestNumber)
				continue
			}

			reqMail := EmailRequest{
				To:      to,
				Subject: "Recordatorio: Solicitud próxima a vencer",
				Body:    body,
			}

			if err := r.EmailSvc.SendEmail(reqMail); err != nil {
				r.Log.Errorf("Solicitud %s: error enviando correo: %v", solicitud.RequestNumber, err)
				continue
			}
		}
	}

	return nil
}
