package utils

import "strings"

// Mapa de regiones a sus códigos de norma de reparto
var regionToCode = map[string]string{
	"LA PAZ":                    "CC01",
	"SANTA CRUZ":                "CO02",
	"TARIJA":                    "CO03",
	"COCHABAMBA":                "CO04",
	"CHUQUISACA":                "CO05",
	"DISTRIBUCIÓN POR REGIONAL": "NREG",
}

// GetCostingCodeByRegion devuelve el código de norma de reparto (CostingCode)
// correspondiente al nombre de la región.
// Si no encuentra una coincidencia exacta, retorna un string vacío.
func GetCostingCodeByRegion(regionName *string) string {
	if regionName == nil {
		return ""
	}

	upper := strings.ToUpper(strings.TrimSpace(*regionName))

	regionToCode := map[string]string{
		"LA PAZ":                    "CC01",
		"SANTA CRUZ":                "CO02",
		"TARIJA":                    "CO03",
		"COCHABAMBA":                "CO04",
		"CHUQUISACA":                "CO05",
		"DISTRIBUCIÓN POR REGIONAL": "NREG",
	}

	if code, exists := regionToCode[upper]; exists {
		return code
	}
	return ""
}
