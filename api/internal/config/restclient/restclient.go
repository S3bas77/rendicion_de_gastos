package restclient

import (
	//"GoTest/config"
	"bytes"
	"io/ioutil"
	"log"
	"net/http"
	"time"
	
	"io"
	"strings"
)

type AuthenticatedClient struct {
	Client        *http.Client
	Authenticator Authenticator
}

func NewClient(auth Authenticator, timeout time.Duration) *AuthenticatedClient {
	return &AuthenticatedClient{
		Client:        &http.Client{Timeout: timeout, Transport: &loggingTransport{Transport: http.DefaultTransport}},
		Authenticator: auth,
	}
}
func (c *AuthenticatedClient) Do(req *http.Request) (*http.Response, error) {
	c.Authenticator.Authorize(req)
	//req.Header.Set("Content-Type", "application/json")
	return c.Client.Do(req)
}
func (c *AuthenticatedClient) Get(url string) (*http.Response, error) {
	req, _ := http.NewRequest("GET", url, nil)
	c.Authenticator.Authorize(req)
	req.Header.Set("Content-Type", "application/json")
	return c.Client.Do(req)
}

type loggingTransport struct {
	Transport http.RoundTripper
}

func (lt *loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Loguear la solicitud
	logRequest(req)

	// Ejecutar la solicitud
	resp, err := lt.Transport.RoundTrip(req)

	// Loguear la respuesta
	if resp != nil {
		logResponse(resp)
	}

	return resp, err
}

// Función para loguear la solicitud
func logRequest(req *http.Request) {
	// Loguear detalles de la solicitud
	log.Printf("Request: %s %s", req.Method, req.URL)
	for name, values := range req.Header {
		for _, value := range values {
			log.Printf("%s: %s", name, value)
		}
	}

	// Loguear el cuerpo de la solicitud (si es aplicable)
	if req.Body != nil {
		body, err := ioutil.ReadAll(req.Body)
		if err == nil {
			log.Printf("Request Body: %s", string(body))
		}
		// Reponer el cuerpo de la solicitud para que pueda ser leído más tarde
		req.Body = ioutil.NopCloser(bytes.NewReader(body))
	}
}

// Función para loguear la respuesta
func logResponse(resp *http.Response) {
	const maxLogSize = 5000 // 5KB límite

	log.Printf("Response: %s", resp.Status)

	for name, values := range resp.Header {
		for _, value := range values {
			log.Printf("%s: %s", name, value)
		}
	}

	// Solo loggear body si es error (recomendado)
	if resp.StatusCode < 400 {
		return
	}

	if resp.Body == nil {
		return
	}

	// Leer body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	// Reponer el body para que el caller lo pueda usar
	resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// Evitar loggear binarios
	contentType := resp.Header.Get("Content-Type")
	if !strings.Contains(contentType, "application/json") &&
		!strings.Contains(contentType, "text/") {
		log.Printf("Response Body: [binary content omitted]")
		return
	}

	// Truncar si es muy grande
	bodyStr := string(bodyBytes)
	if len(bodyStr) > maxLogSize {
		bodyStr = bodyStr[:maxLogSize] + "...(truncated)"
	}

	log.Printf("Response Body: %s", bodyStr)
}
