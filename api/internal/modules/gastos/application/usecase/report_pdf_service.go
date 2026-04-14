package usecase

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"

	admmodels "GoTest/internal/modules/adm/domain/models"
	admports "GoTest/internal/modules/adm/domain/ports"
)

type ReportPDFService struct {
	DB           *gorm.DB
	TemplatesDir string
	GotenbergURL string
	httpClient   *http.Client

	Requests   admports.RequestPort
	BizPartner admports.ViewsPort
}

func NewReportPDFServiceWithRepos(
	db *gorm.DB,
	templatesDir, gotenbergURL string,
	reqRepo admports.RequestPort,
	bpRepo admports.ViewsPort,
) *ReportPDFService {
	return &ReportPDFService{
		DB:           db,
		TemplatesDir: templatesDir,
		GotenbergURL: gotenbergURL,
		httpClient:   &http.Client{Timeout: 90 * time.Second},
		Requests:     reqRepo,
		BizPartner:   bpRepo,
	}
}

// resolveUsuarioAutorizador devuelve el usuario que autorizó la solicitud.
// Regla sugerida:
//  1. Último evento COMPLETED del grupo GRUPO_APROBADOR_DIRECCION
//  2. Si no hay, último COMPLETED del grupo GRUPO_APROBADOR_PROYECTO
func resolveUsuarioAutorizador(er *admmodels.ExpenseRequest) *admmodels.Usuario {
	if er == nil {
		return nil
	}

	var (
		autDir   *admmodels.Usuario
		autDirAt *time.Time

		autProj   *admmodels.Usuario
		autProjAt *time.Time
	)

	for i := range er.ExpenseRequestEvents {
		ev := er.ExpenseRequestEvents[i]

		// Solo eventos completados
		if ev.ActionEvent != "completed" {
			continue
		}

		// ---------- Dirección ----------
		if ev.Group.Nombre == "GRUPO_APROBADOR_DIRECCION" {
			if ev.EndDate != nil {
				if autDirAt == nil || ev.EndDate.After(*autDirAt) {
					autDir = &ev.UsuarioAsignado
					autDirAt = ev.EndDate
				}
			} else if autDir == nil {
				autDir = &ev.UsuarioAsignado
			}
		}

		// ---------- Proyecto ----------
		if ev.Group.Nombre == "GRUPO_APROBADOR_PROYECTO" {
			if ev.EndDate != nil {
				if autProjAt == nil || ev.EndDate.After(*autProjAt) {
					autProj = &ev.UsuarioAsignado
					autProjAt = ev.EndDate
				}
			} else if autProj == nil {
				autProj = &ev.UsuarioAsignado
			}
		}
	}

	// Prioridad: Dirección > Proyecto
	if autDir != nil {
		return autDir
	}
	return autProj
}

type reportData struct {
	*admmodels.ExpenseRequest
	BeneficiaryName    string
	BankAccount        string
	Desembolso         *admmodels.Disbursement
	UsuarioAutorizador *admmodels.Usuario
}

func (s *ReportPDFService) GenerateExpenseRequestPDF(ctx context.Context, id int) ([]byte, error) {
	// Obtener la solicitud via repositorio/servicio (no gorm directo)
	obj, err := s.Requests.GetByID(uint(id))
	if err != nil {
		return nil, fmt.Errorf("request %d: %w", id, err)
	}

	// Beneficiario por servicio/repositorio (GetByID)
	benefName := ""
	bankAccount := ""
	if obj.BusinessPartnersID != "" {
		if bp, err := s.BizPartner.GetBySapCode(obj.BusinessPartnersID); err == nil && bp != nil {
			benefName = bp.Name
			bankAccount = bp.BankAccount
		}
	}

	if strings.TrimSpace(benefName) == "" {
		benefName = "-"
	}
	if strings.TrimSpace(bankAccount) == "" {
		bankAccount = "-"
	}

	// NUEVO: resolver autorizador
	autUser := resolveUsuarioAutorizador(obj)

	// Template funcs ...
	funcs := template.FuncMap{
		"fmtDate": func(t *time.Time) string {
			if t == nil || t.IsZero() {
				return ""
			}
			loc, _ := time.LoadLocation("America/La_Paz")
			return t.In(loc).Format("02/01/2006 15:04")
		},
		"fmtDateT": func(t time.Time) string {
			if t.IsZero() {
				return ""
			}
			loc, _ := time.LoadLocation("America/La_Paz")
			return t.In(loc).Format("02/01/2006")
		},
		"nz": func(s *string) string {
			if s == nil {
				return ""
			}
			return *s
		},
		"or": func(values ...string) string {
			for _, v := range values {
				if strings.TrimSpace(v) != "" {
					return v
				}
			}
			return ""
		},
		"gt0": func(v float64) bool {
			return v > 0
		},
	}

	// Renderizar HTML usando el modelo embebido + BeneficiaryName
	data := reportData{
		ExpenseRequest:     obj,
		BeneficiaryName:    benefName,
		BankAccount:        bankAccount,
		Desembolso:         obj.Disbursement, // AJUSTA si el campo se llama distinto
		UsuarioAutorizador: autUser,
	}

	tplPath := filepath.Join(s.TemplatesDir, "reports", "expense_request.html")
	tpl, err := template.New("expense_request.html").Funcs(funcs).ParseFiles(tplPath)
	if err != nil {
		return nil, fmt.Errorf("error cargando plantilla %s: %w", tplPath, err)
	}
	var htmlBuf bytes.Buffer
	if err := tpl.Execute(&htmlBuf, data); err != nil {
		return nil, fmt.Errorf("error renderizando plantilla: %w", err)
	}

	// Enviar a Gotenberg
	filename := fmt.Sprintf("solicitud_%s", obj.RequestNumber)
	return s.htmlToPDF(ctx, htmlBuf.Bytes(), filename, nil)
}

func (s *ReportPDFService) htmlToPDF(ctx context.Context, html []byte, outputName string, assetPaths []string) ([]byte, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	idx, err := w.CreateFormFile("files", "index.html")
	if err != nil {
		return nil, err
	}
	if _, err := idx.Write(html); err != nil {
		return nil, err
	}

	for _, p := range assetPaths {
		f, err := os.Open(p)
		if err != nil {
			return nil, fmt.Errorf("asset %s: %w", p, err)
		}
		defer f.Close()
		part, err := w.CreateFormFile("files", filepath.Base(p))
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(part, f); err != nil {
			return nil, err
		}
	}

	_ = w.WriteField("paperWidth", "8.27")
	_ = w.WriteField("paperHeight", "11.7")
	_ = w.WriteField("marginTop", "10mm")
	_ = w.WriteField("marginBottom", "12mm")
	_ = w.WriteField("marginLeft", "10mm")
	_ = w.WriteField("marginRight", "10mm")
	_ = w.WriteField("printBackground", "true")

	if err := w.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/forms/chromium/convert/html", s.GotenbergURL), &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Gotenberg-Output-Filename", outputName)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gotenberg request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gotenberg %d: %s", resp.StatusCode, string(errBody))
	}
	return io.ReadAll(resp.Body)
}
