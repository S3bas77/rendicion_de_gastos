package config

import (
	//"GoTest/config"
	"GoTest/internal/config/restclient"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"log"
	"net/http"

	"strconv"
)

func DoJSON[T any](cfg *Config, method, endpoint string, body any, apiKey string) (T, error) {
	var result T

	client := RESTClient(cfg)
	url := cfg.KiesBaseUrl + cfg.KieserverservciePath + endpoint

	var requestBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return result, fmt.Errorf("error serializando JSON del body: %w", err)
		}
		requestBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, requestBody)
	if err != nil {
		return result, fmt.Errorf("error creando solicitud %s: %w", method, err)
	}

	// Headers comunes
	switch any(new(T)).(type) {
	case *[]byte:
		req.Header.Set("Accept", "*/*")
	default:
		req.Header.Set("Accept", "application/json")
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Autenticación
	if apiKey != "" {
		req.SetBasicAuth(apiKey, apiKey)
	} else if cfg.KieserverUser != "" && cfg.KieserverPass != "" {
		req.SetBasicAuth(cfg.KieserverUser, cfg.KieserverPass)
	}

	resp, err := client.Do(req)
	if err != nil {
		return result, fmt.Errorf("error haciendo request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return result, fmt.Errorf("respuesta no exitosa (%d): %s", resp.StatusCode, string(body))
	}

	if resp.StatusCode == http.StatusNoContent || resp.ContentLength == 0 {
		return result, nil
	}

	// 🎯 Detección especial por tipo basado en new(T)
	switch any(result).(type) {
	case []byte:
		// 🎯 Aquí sabemos que el T es exactamente []byte
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return result, fmt.Errorf("error leyendo body como []byte: %w", err)
		}
		resultAny := any(body)
		casted, ok := resultAny.(T)
		if !ok {
			return result, fmt.Errorf("error casteando body []byte al tipo destino")
		}
		return casted, nil

	case int:
		// 🎯 Número plano
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return result, fmt.Errorf("error leyendo body: %w", err)
		}
		cleaned := bytes.TrimSpace(body)
		num, err := strconv.Atoi(string(cleaned))
		if err != nil {
			return result, fmt.Errorf("error parseando número plano: %w", err)
		}
		resultAny := any(num)
		casted, ok := resultAny.(T)
		if !ok {
			return result, fmt.Errorf("error casteando número al tipo destino")
		}
		return casted, nil

	default:
		// 🎯 JSON normal
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return result, fmt.Errorf("error decodificando JSON: %w", err)
		}
		return result, nil
	}

}
func kieserver[T any](method string, url string, body any) (T, error) {
	var result T

	auth := &restclient.BasicAuth{Username: "wbadmin", Password: "wbadmin"}
	client := restclient.NewClient(auth, 5*time.Second)

	var requestBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return result, fmt.Errorf("error serializando JSON del body: %w", err)
		}
		requestBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, requestBody)
	if err != nil {
		return result, fmt.Errorf("error creando solicitud %s: %w", method, err)
	}
	switch any(new(T)).(type) {
	case *[]byte:
		req.Header.Set("Accept", "*/*")
	default:
		req.Header.Set("Accept", "application/json")
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := client.Do(req)
	if err != nil {
		return result, fmt.Errorf("error haciendo request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return result, fmt.Errorf("respuesta no exitosa (%d): %s", resp.StatusCode, string(body))
	}

	if resp.StatusCode == http.StatusNoContent || resp.ContentLength == 0 {
		return result, nil
	}

	switch any(result).(type) {
	case []byte:
		// 🎯 Aquí sabemos que el T es exactamente []byte
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return result, fmt.Errorf("error leyendo body como []byte: %w", err)
		}
		resultAny := any(body)
		casted, ok := resultAny.(T)
		if !ok {
			return result, fmt.Errorf("error casteando body []byte al tipo destino")
		}
		return casted, nil

	case int:
		// 🎯 Número plano
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return result, fmt.Errorf("error leyendo body: %w", err)
		}
		cleaned := bytes.TrimSpace(body)
		num, err := strconv.Atoi(string(cleaned))
		if err != nil {
			return result, fmt.Errorf("error parseando número plano: %w", err)
		}
		resultAny := any(num)
		casted, ok := resultAny.(T)
		if !ok {
			return result, fmt.Errorf("error casteando número al tipo destino")
		}
		return casted, nil

	default:
		// 🎯 JSON normal
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return result, fmt.Errorf("error decodificando JSON: %w", err)
		}
		return result, nil
	}
}

func FromExternalAPI(cfg *Config, endpoint string, method string, body io.Reader) {

	client := RESTClient(cfg)
	req, err := http.NewRequest(method, cfg.KiesBaseUrl+cfg.KieserverPath+endpoint, body)
	if err != nil {
		log.Println("❌ Error al crear la solicitud: ", err)
	}

	if cfg.KieserverUser != "" && cfg.KieserverPass != "" {
		req.SetBasicAuth(cfg.KieserverUser, cfg.KieserverPass)
	}
	/* if cfg.KieserverUser != "" && cfg.KieserverPass !="" {
		req.Header.Set("Authorization", "Bearer "+cfg.BearerToken)
	}

	if cfg.APIKey != "" {
		req.Header.Set("X-API-Key", cfg.APIKey)
	} */
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		//return nil, fmt.Errorf("error al ejecutar la solicitud: %w", err)
		log.Println("❌ Error al ejecutar la solicitud: ", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		//return nil, fmt.Errorf("respuesta no exitosa (%d): %s", resp.StatusCode, string(body))
		log.Println("❌ Error respuesta no exitosa de Kieserver:", resp.StatusCode, string(body))
	}

	log.Println("✅ Kieserver established successfully")
	//return result, nil
}

// RESTClient retorna un cliente HTTP configurado para consumir servicios REST externos
func RESTClient(cfg *Config) *http.Client {
	return &http.Client{
		Timeout: cfg.KieTimeout,
	}
}
