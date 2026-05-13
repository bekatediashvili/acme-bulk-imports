package entrycontent

type OrderRow struct {
	ExternalID         string          `json:"external_id"`
	CustomerExternalID string          `json:"customer_external_id"`
	PlacedAt           string          `json:"placed_at"`
	Currency           string          `json:"currency"`
	TotalCents         int             `json:"total_cents"`
	Items              []OrderItemRow  `json:"items"`
	Shipping           ShippingDetails `json:"shipping"`
}

type OrderItemRow struct {
	ISBN       string `json:"isbn"`
	Quantity   int    `json:"quantity"`
	PriceCents int    `json:"price_cents"`
}

type ShippingDetails struct {
	Address1    string `json:"address1"`
	City        string `json:"city"`
	PostalCode  string `json:"postal_code"`
	CountryCode string `json:"country_code"`
}

type InventoryAdjustmentRow struct {
	ISBN       string `json:"isbn"`
	StoreID    string `json:"store_id"`
	Delta      int    `json:"delta"`
	Reason     string `json:"reason"`
	OccurredAt string `json:"occurred_at"`
}

type PriceUpdateRow struct {
	ISBN          string `json:"isbn"`
	NewPriceCents int    `json:"new_price_cents"`
	Currency      string `json:"currency"`
	EffectiveAt   string `json:"effective_at"`
}
