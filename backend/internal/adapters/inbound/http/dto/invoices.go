package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type SaveInvoiceRequest struct {
	UpdateID              int              `json:"update_id"`
	InvoiceDate           string           `json:"invoice_date"`
	DueDate               string           `json:"due_date"`
	Status                int              `json:"status" validate:"gte=0"`
	ToID                  int              `json:"to_id" validate:"required,gt=0"`
	ProjectID             int              `json:"project_id"`
	Title                 string           `json:"title"`
	ItemsID               []int            `json:"items_id"`
	ProductsID            []int            `json:"products_id"`
	LineItems             []BOQLineItemDTO `json:"line_items" validate:"dive"`
	OverheadPct           float64          `json:"overhead_pct" validate:"gte=0,lte=100"`
	RetentionPct          float64          `json:"retention_pct" validate:"gte=0,lte=100"`
	Tax                   []int            `json:"tax"`
	Note                  string           `json:"note"`
	SendEmailNotification bool             `json:"send_email_notification"`
}

func (r SaveInvoiceRequest) ToDomainInput() domain.SaveInvoiceInput {
	return domain.SaveInvoiceInput{
		UpdateID:              r.UpdateID,
		InvoiceDate:           r.InvoiceDate,
		DueDate:               r.DueDate,
		Status:                r.Status,
		ToID:                  r.ToID,
		ProjectID:             r.ProjectID,
		Title:                 r.Title,
		ItemsID:               r.ItemsID,
		ProductsID:            r.ProductsID,
		LineItems:             ToDomainBOQLineItems(r.LineItems),
		OverheadPct:           r.OverheadPct,
		RetentionPct:          r.RetentionPct,
		Tax:                   r.Tax,
		Note:                  r.Note,
		SendEmailNotification: r.SendEmailNotification,
	}
}

type OrderCompletedRequest struct {
	InvoicesID  int     `json:"invoices_id"`
	InvoiceID   int     `json:"invoice_id"`
	PaymentType string  `json:"payment_type" validate:"required"`
	Amount      float64 `json:"amount" validate:"gte=0"`
}

func (r OrderCompletedRequest) ResolveInvoiceID() int {
	if r.InvoicesID > 0 {
		return r.InvoicesID
	}
	return r.InvoiceID
}

type BankTransferActionRequest struct {
	InvoicesID int `json:"invoices_id"`
	InvoiceID  int `json:"invoice_id"`
	ID         int `json:"id"`
}

func (r BankTransferActionRequest) ResolveInvoiceID() int {
	if r.InvoicesID > 0 {
		return r.InvoicesID
	}
	if r.InvoiceID > 0 {
		return r.InvoiceID
	}
	return r.ID
}

type DocumentProjectItemDTO struct {
	ID     int     `json:"id"`
	Title  string  `json:"title"`
	Budget float64 `json:"budget"`
}

type InvoiceResponse struct {
	ID               int              `json:"id"`
	InvoiceID        string           `json:"invoice_id"`
	CreatedBy        int              `json:"created_by"`
	FromID           int              `json:"from_id"`
	ToID             int              `json:"to_id"`
	ToUser           string           `json:"to_user"`
	ProjectID        *int             `json:"project_id"`
	ProjectTitle     string           `json:"project_title"`
	Title            string           `json:"title"`
	ItemsID          []int            `json:"items_id"`
	ProductsID       []int            `json:"products_id"`
	TaxIDs           []int            `json:"tax_ids"`
	LineItems        []BOQLineItemDTO `json:"line_items"`
	OverheadPct      float64          `json:"overhead_pct"`
	OverheadAmount   float64          `json:"overhead_amount"`
	RetentionPct     float64          `json:"retention_pct"`
	RetentionAmount  float64          `json:"retention_amount"`
	Amount           float64          `json:"amount"`
	FinalTotal       float64          `json:"final_total"`
	PayableTotal     float64          `json:"payable_total"`
	PaidAmount       float64          `json:"paid_amount"`
	BalanceDue       float64          `json:"balance_due"`
	MilestonePct     float64          `json:"milestone_pct"`
	SourceEstimateID *int             `json:"source_estimate_id"`
	InternalCost     float64          `json:"internal_cost"`
	Note             string           `json:"note"`
	Status           int              `json:"status"`
	StatusLabel      string           `json:"status_label"`
	InvoiceDate      string           `json:"invoice_date"`
	DueDate          string           `json:"due_date"`
	PaymentType      string           `json:"payment_type"`
	PaymentDate      string           `json:"payment_date"`
	Receipt          string           `json:"receipt"`
	Created          time.Time        `json:"created"`
}

func FromInvoice(inv domain.Invoice) InvoiceResponse {
	return InvoiceResponse{
		ID: inv.ID, InvoiceID: inv.InvoiceID, CreatedBy: inv.CreatedBy, FromID: inv.FromID,
		ToID: inv.ToID, ToUser: inv.ToUser, ProjectID: inv.ProjectID, ProjectTitle: inv.ProjectTitle,
		Title: inv.Title, ItemsID: inv.ItemsID, ProductsID: inv.ProductsID, TaxIDs: inv.TaxIDs,
		LineItems: FromBOQLineItems(inv.LineItems), OverheadPct: inv.OverheadPct,
		OverheadAmount: inv.OverheadAmount, RetentionPct: inv.RetentionPct, RetentionAmount: inv.RetentionAmount,
		Amount: inv.Amount, FinalTotal: inv.FinalTotal, PayableTotal: inv.PayableTotal,
		PaidAmount: inv.PaidAmount, BalanceDue: inv.BalanceDue, MilestonePct: inv.MilestonePct,
		SourceEstimateID: inv.SourceEstimateID, InternalCost: inv.InternalCost, Note: inv.Note,
		Status: inv.Status, StatusLabel: inv.StatusLabel, InvoiceDate: inv.InvoiceDate,
		DueDate: inv.DueDate, PaymentType: inv.PaymentType, PaymentDate: inv.PaymentDate,
		Receipt: inv.Receipt, Created: inv.Created,
	}
}

func FromInvoices(src []domain.Invoice) []InvoiceResponse {
	out := make([]InvoiceResponse, len(src))
	for i, inv := range src {
		out[i] = FromInvoice(inv)
	}
	return out
}

type InvoiceDetailResponse struct {
	InvoiceResponse
	FromUser      string                   `json:"from_user"`
	Items         []DocumentProjectItemDTO `json:"items"`
	Products      []ProductResponse        `json:"products"`
	Taxes         []DocumentTaxLineDTO     `json:"taxes"`
	TotalTax      float64                  `json:"total_tax"`
	InvoiceFrom   map[string]interface{}   `json:"invoice_from"`
	InvoiceTo     map[string]interface{}   `json:"invoice_to"`
	PaymentConfig map[string]interface{}   `json:"payment_config"`
}

func FromInvoiceDetail(d *domain.InvoiceDetail) *InvoiceDetailResponse {
	if d == nil {
		return nil
	}
	items := make([]DocumentProjectItemDTO, len(d.Items))
	for i, it := range d.Items {
		items[i] = DocumentProjectItemDTO{ID: it.ID, Title: it.Title, Budget: it.Budget}
	}
	return &InvoiceDetailResponse{
		InvoiceResponse: FromInvoice(d.Invoice),
		FromUser:        d.FromUser,
		Items:           items,
		Products:        FromProducts(d.Products),
		Taxes:           FromDocumentTaxLines(d.Taxes),
		TotalTax:        d.TotalTax,
		InvoiceFrom:     d.InvoiceFrom,
		InvoiceTo:       d.InvoiceTo,
		PaymentConfig:   d.PaymentConfig,
	}
}

type PaymentResponse struct {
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

func FromPayments(src []domain.Payment) []PaymentResponse {
	out := make([]PaymentResponse, len(src))
	for i, p := range src {
		out[i] = PaymentResponse{
			ID: p.ID, InvoiceID: p.InvoiceID, ToID: p.ToID, ToUser: p.ToUser,
			Amount: p.Amount, Status: p.Status, StatusLabel: p.StatusLabel,
			PaymentType: p.PaymentType, PaymentDate: p.PaymentDate, Receipt: p.Receipt,
		}
	}
	return out
}

type ProjectCostSummaryResponse struct {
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

func FromProjectCostSummary(s *domain.ProjectCostSummary) *ProjectCostSummaryResponse {
	if s == nil {
		return nil
	}
	return &ProjectCostSummaryResponse{
		ProjectID: s.ProjectID, ProjectTitle: s.ProjectTitle, ContractBudget: s.ContractBudget,
		QuotedValue: s.QuotedValue, EstimatedCost: s.EstimatedCost, EstimatedProfit: s.EstimatedProfit,
		InvoicedTotal: s.InvoicedTotal, CollectedAmount: s.CollectedAmount,
		ApprovedExpenses: s.ApprovedExpenses, PendingExpenses: s.PendingExpenses, ActualProfit: s.ActualProfit,
	}
}
