package invoices

import (
	"time"

	"pms-backend/internal/domain/estimates"
	"pms-backend/internal/domain/products_taxes"
)

type Invoice struct {
	ID               int           `json:"id"`
	InvoiceID        string        `json:"invoice_id"`
	CreatedBy        int           `json:"created_by"`
	FromID           int           `json:"from_id"`
	ToID             int           `json:"to_id"`
	ToUser           string        `json:"to_user"`
	ProjectID        *int          `json:"project_id"`
	ProjectTitle     string        `json:"project_title"`
	Title            string        `json:"title"`
	ItemsID          []int         `json:"items_id"`
	ProductsID       []int         `json:"products_id"`
	TaxIDs           []int         `json:"tax_ids"`
	LineItems        []BOQLineItem `json:"line_items"`
	OverheadPct      float64       `json:"overhead_pct"`
	OverheadAmount   float64       `json:"overhead_amount"`
	RetentionPct     float64       `json:"retention_pct"`
	RetentionAmount  float64       `json:"retention_amount"`
	Amount           float64       `json:"amount"`
	FinalTotal       float64       `json:"final_total"`
	PayableTotal     float64       `json:"payable_total"`
	PaidAmount       float64       `json:"paid_amount"`
	BalanceDue       float64       `json:"balance_due"`
	MilestonePct     float64       `json:"milestone_pct"`
	SourceEstimateID *int          `json:"source_estimate_id"`
	InternalCost     float64       `json:"internal_cost"`
	Note             string        `json:"note"`
	Status           int           `json:"status"`
	StatusLabel      string        `json:"status_label"`
	InvoiceDate      string        `json:"invoice_date"`
	DueDate          string        `json:"due_date"`
	PaymentType      string        `json:"payment_type"`
	PaymentDate      string        `json:"payment_date"`
	Receipt          string        `json:"receipt"`
	Created          time.Time     `json:"created"`
}

type InvoiceDetail struct {
	Invoice
	FromUser      string                 `json:"from_user"`
	Items         []DocumentProjectItem  `json:"items"`
	Products      []Product              `json:"products"`
	Taxes         []DocumentTaxLine      `json:"taxes"`
	TotalTax      float64                `json:"total_tax"`
	InvoiceFrom   map[string]interface{} `json:"invoice_from"`
	InvoiceTo     map[string]interface{} `json:"invoice_to"`
	PaymentConfig map[string]interface{} `json:"payment_config"`
}

type SaveInvoiceInput struct {
	UpdateID              int           `json:"update_id"`
	InvoiceDate           string        `json:"invoice_date"`
	DueDate               string        `json:"due_date"`
	Status                int           `json:"status"`
	ToID                  int           `json:"to_id"`
	ProjectID             int           `json:"project_id"`
	Title                 string        `json:"title"`
	ItemsID               []int         `json:"items_id"`
	ProductsID            []int         `json:"products_id"`
	LineItems             []BOQLineItem `json:"line_items"`
	OverheadPct           float64       `json:"overhead_pct"`
	RetentionPct          float64       `json:"retention_pct"`
	Tax                   []int         `json:"tax"`
	Note                  string        `json:"note"`
	SendEmailNotification bool          `json:"send_email_notification"`
}

type Payment struct {
	ID          int     `json:"id"`
	InvoiceID   string  `json:"invoice_id"`
	ToID        int     `json:"to_id"`
	ToUser      string  `json:"to_user"`
	Amount      float64 `json:"amount"`
	Status      int     `json:"status"`
	StatusLabel string  `json:"status_label"`
	PaymentType string  `json:"payment_type"`
	PaymentDate string  `json:"payment_date"`
	Receipt     string  `json:"receipt"`
}

type DocumentProjectItem struct {
	ID     int     `json:"id"`
	Title  string  `json:"title"`
	Budget float64 `json:"budget"`
}

type DocumentTaxLine = estimates.DocumentTaxLine

type Product = products_taxes.Product

type BOQLineItem = estimates.BOQLineItem

type ProjectCostSummary struct {
	ProjectID        int     `json:"project_id"`
	ProjectTitle     string  `json:"project_title"`
	ContractBudget   float64 `json:"contract_budget"`
	QuotedValue      float64 `json:"quoted_value"`
	EstimatedCost    float64 `json:"estimated_cost"`
	EstimatedProfit  float64 `json:"estimated_profit"`
	InvoicedTotal    float64 `json:"invoiced_total"`
	CollectedAmount  float64 `json:"collected_amount"`
	ApprovedExpenses float64 `json:"approved_expenses"`
	PendingExpenses  float64 `json:"pending_expenses"`
	ActualProfit     float64 `json:"actual_profit"`
}