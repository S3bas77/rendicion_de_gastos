package models

type CashFlowAssignment struct {
	CashFlowLineItemID int     `json:"CashFlowLineItemID"`
	PaymentMeans       string  `json:"PaymentMeans"`
	AmountLC           float64 `json:"AmountLC"`
	JDTLineId          int     `json:"JDTLineId"`
}

type JournalEntryRequest struct {
	DocType            string               `json:"DocType"`
	DocDate            string               `json:"DocDate"`
	CardCode           string               `json:"CardCode"`
	DocCurrency        string               `json:"DocCurrency"`
	TransferAccount    string               `json:"TransferAccount"`
	TransferSum        float64              `json:"TransferSum"`
	TransferDate       string               `json:"TransferDate"`
	TransferReference  string               `json:"TransferReference"`
	Remarks            string               `json:"Remarks"`
	JournalRemarks     string               `json:"JournalRemarks"`
	TaxDate            string               `json:"TaxDate"`
	Series             int                  `json:"Series"`
	DocTypte           string               `json:"DocTypte"` // ojo: en tu JSON viene mal escrito
	DueDate            string               `json:"DueDate"`
	ControlAccount     string               `json:"ControlAccount"`
	U_UsuarioWeb	  string             `json:"U_UsuarioWeb"`
	CashFlowAssignments []CashFlowAssignment `json:"CashFlowAssignments"`
}
