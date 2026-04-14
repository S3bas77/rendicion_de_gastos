package rest

import (
	"GoTest/internal/modules/sapbusinessone/application/usecase"
	"GoTest/internal/utils"
	"net/http"

	"github.com/sirupsen/logrus"
)

type EmployeeHandler struct {
	service *usecase.EmployeeService
}

func NewEmployeeHandler(service *usecase.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{service: service}
}

func (h *EmployeeHandler) GetEmployee(w http.ResponseWriter, r *http.Request) {

	respo, err := h.service.Employee()
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "StartProcess",
			"error":  err.Error(),
		}).Error("Error obteniendo los datos")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo los datos", nil)), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", respo))
}
func (h *EmployeeHandler) ObtenerBeneficarios(w http.ResponseWriter, r *http.Request) {

	/* 	respo, err := h.service.Employee()
	   	if err != nil {
	   		logrus.WithFields(logrus.Fields{
	   			"module": "services",
	   			"func":   "StartProcess",
	   			"error":  err.Error(),
	   		}).Error("Error obteniendo los datos")

	   		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo los datos", nil)), http.StatusInternalServerError)
	   		return
	   	} */
	var mockresponse = map[string]interface{}{
		"beneficiarios": []map[string]interface{}{
			{
				"codigo_empleado":    "EMP-020",
				"nombre_completo":    "Jorge Pardo",
				"cargo":              "Abogado Senior",
				"codigo_jefe":        "EMP-005",
				"nombre_jefe":        "Hubert Marquez",
				"regional":           "Santa Cruz",
				"departamento":       "Litigios",
				"correo_electronico": "mgonzalez@firma.com",
				"telefono_movil":     "+591-72334567",
				"estado":             "A",
			},
			{
				"codigo_empleado":    "EMP-021",
				"nombre_completo":    "Boriz Pedraza",
				"cargo":              "Abogado Senior",
				"codigo_jefe":        "EMP-005",
				"nombre_jefe":        "Hubert Marquez",
				"regional":           "Santa Cruz",
				"departamento":       "Litigios",
				"correo_electronico": "mgonzalez@firma.com",
				"telefono_movil":     "+591-72334567",
				"cuenta_bancaria":    "3454763452345325",
				"banco":              "Banco Union",
				"estado":             "A",
			},
			{
				"codigo_empleado":    "EMP-022",
				"nombre_completo":    "Samantha Tordoya",
				"cargo":              "Abogado Senior",
				"codigo_jefe":        "EMP-005",
				"nombre_jefe":        "Hubert Marquez",
				"regional":           "Santa Cruz",
				"departamento":       "Litigios",
				"correo_electronico": "mgonzalez@firma.com",
				"telefono_movil":     "+591-72334567",
				"cuenta_bancaria":    "77756765454345",
				"banco":              "Banco de Credito",
				"estado":             "A",
			},
			{
				"codigo_empleado":    "EMP-022",
				"nombre_completo":    "Samantha Velasquez",
				"cargo":              "Abogado Senior",
				"codigo_jefe":        "EMP-005",
				"nombre_jefe":        "Hubert Marquez",
				"regional":           "Santa Cruz",
				"departamento":       "Litigios",
				"correo_electronico": "mgonzalez@firma.com",
				"telefono_movil":     "+591-72334567",
				"cuenta_bancaria":    "456437654567687",
				"banco":              "Banco de Mercantil",
				"estado":             "A",
			},
			{
				"codigo_empleado":    "EMP-023",
				"nombre_completo":    "Viena Zorrilla",
				"cargo":              "Abogado Senior",
				"codigo_jefe":        "EMP-005",
				"nombre_jefe":        "Hubert Marquez",
				"regional":           "Santa Cruz",
				"departamento":       "Litigios",
				"correo_electronico": "mgonzalez@firma.com",
				"telefono_movil":     "+591-72334567",
				"cuenta_bancaria":    "8779566854576456",
				"banco":              "Banco de Ecofuturo",
				"estado":             "A",
			},
			{
				"codigo_empleado":    "EMP-001",
				"nombre_completo":    "María González",
				"cargo":              "Abogado Senior",
				"codigo_jefe":        "EMP-005",
				"nombre_jefe":        "Hubert Marquez",
				"regional":           "Santa Cruz",
				"departamento":       "Litigios",
				"correo_electronico": "mgonzalez@firma.com",
				"telefono_movil":     "+591-72334567",
				"cuenta_bancaria":    "123456789",
				"banco":              "Banco Nacional",
				"estado":             "A",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", mockresponse))
}
