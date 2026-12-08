package products_taxes

import "time"

type Product struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Unit     string    `json:"unit"`
	Category string    `json:"category"`
	UnitCost float64   `json:"unit_cost"`
	Price    float64   `json:"price"`
	Created  time.Time `json:"created"`
}

type Tax struct {
	ID      int       `json:"id"`
	Title   string    `json:"title"`
	Tax     float64   `json:"tax"`
	Created time.Time `json:"created"`
}

type DocumentProjectItem struct {
	ID     int     `json:"id"`
	Title  string  `json:"title"`
	Budget float64 `json:"budget"`
}

type DocumentTaxLine struct {
	ID        int     `json:"id"`
	Title     string  `json:"title"`
	Tax       float64 `json:"tax"`
	TaxAmount float64 `json:"tax_amount"`
}

type BOQLineItem struct {
	Section     string  `json:"section"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Unit        string  `json:"unit"`
	Quantity    float64 `json:"quantity"`
	UnitCost    float64 `json:"unit_cost"`
	MarkupPct   float64 `json:"markup_pct"`
	UnitPrice   float64 `json:"unit_price"`
	LineCost    float64 `json:"line_cost"`
	LineTotal   float64 `json:"line_total"`
}