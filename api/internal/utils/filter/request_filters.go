package filter

func init() {
	RegisterRelationalFilter("has_disbursements", RelationalFilter{
		ExistsSQL: `
			EXISTS (
				SELECT 1 FROM expense_disbursements ed 
				WHERE ed.expense_request_id = expense_requests.id
			)`,
		NotExistsSQL: `
			NOT EXISTS (
				SELECT 1 FROM expense_disbursements ed 
				WHERE ed.expense_request_id = expense_requests.id
			)`,
	})
}
