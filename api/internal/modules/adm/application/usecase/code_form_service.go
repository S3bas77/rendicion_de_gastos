package usecase

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/utils"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type CodeFormService struct {
	port       ports.CodeFormPort
	portParams ports.ParametrosPort
}

func NewCodeFormService(port ports.CodeFormPort, portParams ports.ParametrosPort) *CodeFormService {
	return &CodeFormService{port: port, portParams: portParams}
}

func (s *CodeFormService) Create(model *models.CodeForm) utils.Errors {
	if model == nil {
		return utils.Errors{Message: "model cannot be nil"}
	}
	err := s.port.Create(model)
	if err != nil {
		return utils.Errors{Message: err.Error()}
	}
	return utils.Errors{}
}

func (s *CodeFormService) Update(model *models.CodeForm) utils.Errors {
	if model == nil {
		return utils.Errors{Message: "model cannot be nil"}
	}

	exists, err := s.port.GetSequence(model.FormType)
	if err != nil {
		return utils.Errors{Message: err.Error()}
	}
	if exists == 0 {
		return utils.Errors{Message: "The sequential does not exist"}
	}
	err = s.port.Update(model)
	if err != nil {
		return utils.Errors{Message: err.Error()}
	}
	return utils.Errors{}
}

// GetAll retrieves all sequential code records from the database.
// It returns a slice of CodeForm and an error if the operation fails.
func (s *CodeFormService) GetAll() ([]models.CodeForm, utils.Errors) {
	var seq []models.CodeForm
	seq, err := s.port.GetAll()
	if err != nil {
		return nil, utils.Errors{Message: err.Error()}
	}
	return seq, utils.Errors{}
}

// GetSecuence retrieves the next sequence number for the specified form type.
// It returns the sequence number as an integer and an error if the operation fails.
func (s *CodeFormService) GetSecuence(formType string) (string, utils.Errors) {
	if formType == "" {
		return "", utils.Errors{Message: "formType cannot be empty", ErrorApp: true}
	}
	formatCode, err := s.portParams.GetByCodigo(formType)
	if err != nil {
		return "", utils.Errors{Message: "Error al obtener el formato de código: " + err.Error(), ErrorApp: true}
	}

	seq, err := s.port.GetSequence(formType)
	if err != nil {
		return "", utils.Errors{Message: err.Error(), ErrorApp: true}
	}
	anio := time.Now().Year()
	ultimosDos := anio % 100
	//var secuencia = "-GG" + strconv.Itoa(ultimosDos) + "-" + formType + "-" + strconv.Itoa(seq)
	//var secuencia = strconv.Itoa(seq)
	
	valores := map[string]string{
		"UN":    "",
		"MODYY": "GG" + strconv.Itoa(ultimosDos),
		"SEQ":   strconv.Itoa(seq),
	}
	resultado := reemplazarCamposPlantilla(formatCode.Valor, valores)
	return resultado, utils.Errors{}
}

func reemplazarCamposPlantilla(template string, valores map[string]string) string {
	re := regexp.MustCompile(`#(.*?)#`)
	return re.ReplaceAllStringFunc(template, func(match string) string {
		key := strings.Trim(match, "#")
		if val, ok := valores[key]; ok {
			return val
		}
		return match // si no está en el mapa, se queda igual
	})
}
