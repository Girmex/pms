package estimates

import (
	"time"

	"pms-backend/internal/domain/products_taxes"
)

type Estimate struct {
	ID              int           `json:"id"`
	EstimateID      string        `json:"estimate_id"`
	CreatedBy       int           `json:"created_by"`
	FromID          int           `json:"from_id"`
	ToID            int           `json:"to_id"`
	ToUser          string        `json:"to_user"`
	LeadID          *int          `json:"lead_id"`
	LeadCompany     string        `json:"lead_company"`
	LeadEmail       string        `json:"lead_email"`
	LeadMobile      string        `json:"lead_mobile"`
	ShareToken      string        `json:"share_token"`
	LeadNote        string        `json:"lead_note"`
	ProjectID       *int          `json:"project_id"`
	ProjectTitle    string        `json:"project_title"`
	Title           string        `json:"title"`
	ProductsID      []int         `json:"products_id"`
	TaxIDs          []int         `json:"tax_ids"`
	LineItems       []BOQLineItem `json:"line_items"`
	OverheadPct     float64       `json:"overhead_pct"`
	OverheadAmount  float64       `json:"overhead_amount"`
	Amount          float64       `json:"amount"`
	FinalTotal      float64       `json:"final_total"`
	InternalCost    float64       `json:"internal_cost"`
	EstimatedProfit float64       `json:"estimated_profit"`
	MarginPct       float64       `json:"margin_pct"`
	Note            string        `json:"note"`
	Status          int           `json:"status"`
	StatusLabel     string        `json:"status_label"`
	EstimateDate    string        `json:"estimate_date"`
	DueDate         string        `json:"due_date"`
	Created         time.Time     `json:"created"`
}

type EstimateDetail struct {
	Estimate
	FromUser     string                 `json:"from_user"`
	Products     []Product              `json:"products"`
	Taxes        []DocumentTaxLine      `json:"taxes"`
	TotalTax     float64                `json:"total_tax"`
	EstimateFrom map[string]interface{} `json:"estimate_from"`
	EstimateTo   map[string]interface{} `json:"estimate_to"`
}

type SaveEstimateInput struct {
	UpdateID              int           `json:"update_id"`
	EstimateDate          string        `json:"estimate_date"`
	DueDate               string        `json:"due_date"`
	Status                int           `json:"status"`
	ToID                  int           `json:"to_id"`
	LeadID                int           `json:"lead_id"`
	ProjectID             int           `json:"project_id"`
	Title                 string        `json:"title"`
	ProductsID            []int         `json:"products_id"`
	LineItems             []BOQLineItem `json:"line_items"`
	OverheadPct           float64       `json:"overhead_pct"`
	Tax                   []int         `json:"tax"`
	Note                  string        `json:"note"`
	SendEmailNotification bool          `json:"send_email_notification"`
}

type MilestoneInvoiceInput struct {
	Title                 string  `json:"title"`
	MilestonePct          float64 `json:"milestone_pct"`
	RetentionPct          float64 `json:"retention_pct"`
	InvoiceDate           string  `json:"invoice_date"`
	DueDate               string  `json:"due_date"`
	Note                  string  `json:"note"`
	SendEmailNotification bool    `json:"send_email_notification"`
}

type Product = products_taxes.Product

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