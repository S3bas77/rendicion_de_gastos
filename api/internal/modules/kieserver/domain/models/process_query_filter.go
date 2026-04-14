package models

type ProcessQueryFilter struct {
	Status      string
	Initiator   string
	ProcessName string
	Page        int
	PageSize    int
	Sort        string
	SortOrder   string
}
