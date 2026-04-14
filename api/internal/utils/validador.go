package utils

import (
	"fmt"
	"io/ioutil"
	"strings"

	"github.com/go-playground/validator/v10"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

var validate = validator.New()

// ValidateStruct valida una estructura de datos según las etiquetas de validación definidas.
// Devuelve un booleano indicando si la estructura es válida o no, y un mapa de errores
// que contiene los mensajes de error por cada campo con errores.
// Si la estructura es válida, el mapa de errores se devuelve vacío.

func ValidateStruct(input any) (bool, []ErrorDetail) {
	err := validate.Struct(input)
	if err == nil {
		return true, nil
	}

	var errors []ErrorDetail

	for _, err := range err.(validator.ValidationErrors) {
		field := err.Field()
		var msg string

		switch err.Tag() {
		case "required":
			msg = fmt.Sprintf("El campo %s es obligatorio", field)
		case "oneof":
			msg = fmt.Sprintf("El campo %s debe ser uno de: %s", field, err.Param())
		case "email":
			msg = fmt.Sprintf("El campo %s debe ser un correo válido", field)
		default:
			msg = fmt.Sprintf("El campo %s es inválido", field)
		}

		errors = append(errors, ErrorDetail{
			Field:   field,
			Message: msg,
		})
	}

	return false, errors
}

func ToUTF8(input string) string {
	reader := transform.NewReader(strings.NewReader(input), charmap.ISO8859_1.NewDecoder())
	utf8Data, err := ioutil.ReadAll(reader)
	if err != nil {
		return input // fallback
	}
	return string(utf8Data)
}
