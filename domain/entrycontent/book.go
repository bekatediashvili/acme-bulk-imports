package entrycontent

// BookRow is the strongly-typed payload encoded into Entry.Content for a
// books-import file. Each field maps 1:1 to a CSV column.
type BookRow struct {
	ISBN         string  `json:"isbn"`
	Title        string  `json:"title"`
	AuthorRef    string  `json:"author_ref"`
	PriceCents   int     `json:"price_cents"`
	Currency     string  `json:"currency"`
	Stock        int     `json:"stock"`
	PublishedAt  string  `json:"published_at"`
	Language     string  `json:"language"`
	WeightGrams  float64 `json:"weight_grams,omitempty"`
	CategoryPath string  `json:"category_path,omitempty"`
}
