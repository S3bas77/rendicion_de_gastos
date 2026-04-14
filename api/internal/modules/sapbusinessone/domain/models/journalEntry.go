package models

import "time"

type JournalEntry struct {
	ReferenceDate     string             `json:"ReferenceDate"`
	Memo              string             `json:"Memo"`
	Reference         string             `json:"Reference"`
	TaxDate           string             `json:"TaxDate"`
	Series            int                `json:"Series"`
	DueDate           string             `json:"DueDate"`
	OriginalJournal   string             `json:"OriginalJournal"`
	U_UsuarioWeb	  string             `json:"U_UsuarioWeb"`
	JournalEntryLines []JournalEntryLine `json:"JournalEntryLines"`
}

func NewJournalEntry() *JournalEntry {
	return &JournalEntry{
		ReferenceDate:     "",
		Memo:              "",
		Reference:         "",
		TaxDate:           "",
		Series:            0,
		DueDate:           "",
		OriginalJournal:   "ttJournalEntry",
		U_UsuarioWeb:"",
		JournalEntryLines: nil,
	}
}

type JournalEntryLine struct {
	LineID         int     `json:"Line_ID"`
	AccountCode    string  `json:"AccountCode"`
	Debit          float64 `json:"Debit,omitempty"`
	Credit         float64 `json:"Credit,omitempty"`
	ShortName      string  `json:"ShortName"`
	ContraAccount  string  `json:"ContraAccount"`
	LineMemo       string  `json:"LineMemo"`
	ProjectCode    string  `json:"ProjectCode"`
	CostingCode    string  `json:"CostingCode"`
	CostingCode2   string  `json:"CostingCode2"`
	CostingCode3   *string `json:"CostingCode3"`
	CostingCode4   *string `json:"CostingCode4"`
	TaxCode        *string `json:"TaxCode,omitempty"`
	ControlAccount string  `json:"ControlAccount"`

	UFECHAFAC *time.Time `json:"U_FECHAFAC"`
	UCARDNAME *string   `json:"U_CARDNAME"`
	UCODALFA  *string   `json:"U_CODALFA"`
	URUC      *string   `json:"U_RUC"`
	UICE      *string   `json:"U_ICE"`

	UEXENTO   float64 `json:"U_EXENTO"`
	UIMPORTE  float64 `json:"U_IMPORTE"`
	UDESCTOBR float64 `json:"U_DESCTOBR"`
	UTIPODOC  *string `json:"U_TIPODOC"`
	UNUMORD   *string `json:"U_NUMORD"`
	UIUE      float64 `json:"U_IUE"`
	UNUMFACT  *string `json:"U_NUM_FACT"`

	UEXXCodigoEmpleado *string `json:"U_EXX_CodigoEmpleado"`
	UEXXCodigoCefe     *string `json:"U_EXX_CodigoCefe"`

	UEXXFEOtrosNoSujetosIVA float64 `json:"U_EXX_FE_OtrosNoSujetosIVA"`
	UEXXFEImporteExento     float64 `json:"U_EXX_FE_ImporteExento"`
	UEXXFEDescuentos        float64 `json:"U_EXX_FE_Descuentos"`
	UEXXFECuf               *string `json:"U_EXX_FE_Cuf"`
}

// NewJournalEntryLine crea una nueva línea con valores por defecto
func NewJournalEntryLine() *JournalEntryLine {
	// Strings vacíos como valores por defecto
	/* 	emptyStr := ""
	   	zeroStr := "0" */

	return &JournalEntryLine{
		LineID:         0,
		AccountCode:    "",
		Debit:          0.0,
		Credit:         0.0,
		ShortName:      "",
		ContraAccount:  "",
		LineMemo:       "",
		ProjectCode:    "",
		CostingCode:    "",
		CostingCode2:   "",
		CostingCode3:   nil, // Valor por defecto como puntero a string vacío
		CostingCode4:   nil,
		TaxCode:        nil, // nil para omitir en JSON con omitempty
		ControlAccount: "",

		UFECHAFAC: nil,
		UCARDNAME: nil,
		UCODALFA:  nil,
		URUC:      nil,
		UICE:      nil,

		UEXENTO:   0.0,
		UIMPORTE:  0.0,
		UDESCTOBR: 0.0,
		UTIPODOC:  nil,
		UNUMORD:   nil,
		UIUE:      0.0,
		UNUMFACT:  nil,

		UEXXCodigoEmpleado: nil,
		UEXXCodigoCefe:     nil,

		UEXXFEOtrosNoSujetosIVA: 0.0,
		UEXXFEImporteExento:     0.0,
		UEXXFEDescuentos:        0.0,
		UEXXFECuf:               nil,
	}
}

type EntryLineType string

const (
	LineDebit  EntryLineType = "DEBIT"
	LineCredit EntryLineType = "CREDIT"
	LineIVA    EntryLineType = "IVA"
)
