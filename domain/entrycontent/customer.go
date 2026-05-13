package entrycontent

type CustomerRow struct {
	ExternalID   string `json:"external_id"`
	Email        string `json:"email"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Phone        string `json:"phone,omitempty"`
	CountryCode  string `json:"country_code"`
	MarketingOpt bool   `json:"marketing_opt_in"`
}

type CustomerTransferRow struct {
	CustomerExternalID string `json:"customer_external_id"`
	FromStoreID        string `json:"from_store_id"`
	ToStoreID          string `json:"to_store_id"`
	Reason             string `json:"reason,omitempty"`
}
