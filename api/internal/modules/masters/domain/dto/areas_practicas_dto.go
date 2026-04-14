package dto


type PracticalAreaDTO struct {
	ID             int          `json:"id"`
	BusinessUnitID int          `json:"business_unit_id"`
	AreaCode       string       `json:"area_code"`
	AreaName       string       `json:"area_name"`
	Subareas       []SubareaDTO `json:"subareas"`
	ServiceID      *int         `json:"service_id,omitempty"`
	Status         string       `json:"status"`
	UserCreated    string       `json:"user_created"`
	DateCreated    string       `json:"date_created"`
	UserUpdated    *string      `json:"user_updated"`
	DateUpdated    string       `json:"date_updated"`
}

type SubareaDTO struct {
	ID           int     `json:"id"`
	IDArea       int     `json:"id_area"`
	IDSubareaSAP string  `json:"id_subarea_sap"`
	IDSubareaTM  string  `json:"id_subarea_tm"`
	SubareaName  string  `json:"subarea_name"`
	Estado       string  `json:"estado"`
	UserCreated  string  `json:"user_created"`
	DateCreated  string  `json:"date_created"`
	UserUpdated  *string `json:"user_updated"`
	DateUpdated  string  `json:"date_updated"`
}