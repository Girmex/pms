package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type BOQLineItemDTO struct {
	Section     string  `json:"section"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Unit        string  `json:"unit"`
	Quantity    float64 `json:"quantity" validate:"gte=0"`
	UnitCost    float64 `json:"unit_cost" validate:"gte=0"`
	MarkupPct   float64 `json:"markup_pct" validate:"gte=0"`
	UnitPrice   float64 `json:"unit_price" validate:"gte=0"`
	LineCost    float64 `json:"line_cost"`
	LineTotal   float64 `json:"line_total"`
}

func ToDomainBOQLineItems(src []BOQLineItemDTO) []domain.BOQLineItem {
	if len(src) == 0 {
		return nil
	}
	out := make([]domain.BOQLineItem, len(src))
	for i, l := range src {
		out[i] = domain.BOQLineItem{
			Section: l.Section, Category: l.Category, Description: l.Description, Unit: l.Unit,
			Quantity: l.Quantity, UnitCost: l.UnitCost, MarkupPct: l.MarkupPct,
			UnitPrice: l.UnitPrice, LineCost: l.LineCost, LineTotal: l.LineTotal,
		}
	}
	return out
}

func FromBOQLineItems(src []domain.BOQLineItem) []BOQLineItemDTO {
	if len(src) == 0 {
		return []BOQLineItemDTO{}
	}
	out := make([]BOQLineItemDTO, len(src))
	for i, l := range src {
		out[i] = BOQLineItemDTO{
			Section: l.Section, Category: l.Category, Description: l.Description, Unit: l.Unit,
			Quantity: l.Quantity, UnitCost: l.UnitCost, MarkupPct: l.MarkupPct,
			UnitPrice: l.UnitPrice, LineCost: l.LineCost, LineTotal: l.LineTotal,
		}
	}
	return out
}

type DocumentTaxLineDTO struct {
	ID        int     `json:"id"`
	Title     string  `json:"title"`
	Tax       float64 `json:"tax"`
	TaxAmount float64 `json:"tax_amount"`
}

func FromDocumentTaxLines(src []domain.DocumentTaxLine) []DocumentTaxLineDTO {
	if len(src) == 0 {
		return []DocumentTaxLineDTO{}
	}
	out := make([]DocumentTaxLineDTO, len(src))
	for i, t := range src {
		out[i] = DocumentTaxLineDTO{ID: t.ID, Title: t.Title, Tax: t.Tax, TaxAmount: t.TaxAmount}
	}
	return out
}

type SaveEstimateRequest struct {
	UpdateID              int              `json:"update_id"`
	EstimateDate          string           `json:"estimate_date"`
	DueDate               string           `json:"due_date"`
	Status                int              `json:"status" validate:"gte=0"`
	ToID                  int              `json:"to_id" validate:"gte=0"`
	LeadID                int              `json:"lead_id" validate:"gte=0"`
	ProjectID             int              `json:"project_id"`
	Title                 string           `json:"title"`
	ProductsID            []int            `json:"products_id"`
	LineItems             []BOQLineItemDTO `json:"line_items" validate:"dive"`
	OverheadPct           float64          `json:"overhead_pct" validate:"gte=0,lte=100"`
	Tax                   []int            `json:"tax"`
	Note                  string           `json:"note"`
	SendEmailNotification bool             `json:"send_email_notification"`
}

func (r SaveEstimateRequest) ToDomainInput() domain.SaveEstimateInput {
	return domain.SaveEstimateInput{
		UpdateID:              r.UpdateID,
		EstimateDate:          r.EstimateDate,
		DueDate:               r.DueDate,
		Status:                r.Status,
		ToID:                  r.ToID,
		LeadID:                r.LeadID,
		ProjectID:             r.ProjectID,
		Title:                 r.Title,
		ProductsID:            r.ProductsID,
		LineItems:             ToDomainBOQLineItems(r.LineItems),
		OverheadPct:           r.OverheadPct,
		Tax:                   r.Tax,
		Note:                  r.Note,
		SendEmailNotification: r.SendEmailNotification,
	}
}

type PublicBOQRespondRequest struct {
	Action string `json:"action" validate:"required,oneof=accept reject"`
	Note   string `json:"note"`
}

type MilestoneInvoiceRequest struct {
	Title                 string  `json:"title"`
	MilestonePct          float64 `json:"milestone_pct" validate:"gt=0,lte=100"`
	RetentionPct          float64 `json:"retention_pct" validate:"gte=0,lte=100"`
	InvoiceDate           string  `json:"invoice_date"`
	DueDate               string  `json:"due_date"`
	Note                  string  `json:"note"`
	SendEmailNotification bool    `json:"send_email_notification"`
}

func (r MilestoneInvoiceRequest) ToDomainInput() domain.MilestoneInvoiceInput {
	return domain.MilestoneInvoiceInput{
		Title:                 r.Title,
		MilestonePct:          r.MilestonePct,
		RetentionPct:          r.RetentionPct,
		InvoiceDate:           r.InvoiceDate,
		DueDate:               r.DueDate,
		Note:                  r.Note,
		SendEmailNotification: r.SendEmailNotification,
	}
}

type EstimateResponse struct {
	ID              int              `json:"id"`
	EstimateID      string           `json:"estimate_id"`
	CreatedBy       int              `json:"created_by"`
	FromID          int              `json:"from_id"`
	ToID            int              `json:"to_id"`
	ToUser          string           `json:"to_user"`
	LeadID          *int             `json:"lead_id"`
	LeadCompany     string           `json:"lead_company"`
	LeadEmail       string           `json:"lead_email"`
	LeadMobile      string           `json:"lead_mobile"`
	ShareToken      string           `json:"share_token"`
	LeadNote        string           `json:"lead_note"`
	ProjectID       *int             `json:"project_id"`
	ProjectTitle    string           `json:"project_title"`
	Title           string           `json:"title"`
	ProductsID      []int            `json:"products_id"`
	TaxIDs          []int            `json:"tax_ids"`
	LineItems       []BOQLineItemDTO `json:"line_items"`
	OverheadPct     float64          `json:"overhead_pct"`
	OverheadAmount  float64          `json:"overhead_amount"`
	Amount          float64          `json:"amount"`
	FinalTotal      float64          `json:"final_total"`
	InternalCost    float64          `json:"internal_cost"`
	EstimatedProfit float64          `json:"estimated_profit"`
	MarginPct       float64          `json:"margin_pct"`
	Note            string           `json:"note"`
	Status          int              `json:"status"`
	StatusLabel     string           `json:"status_label"`
	EstimateDate    string           `json:"estimate_date"`
	DueDate         string           `json:"due_date"`
	Created         time.Time        `json:"created"`
}

func FromEstimate(e domain.Estimate) EstimateResponse {
	return EstimateResponse{
		ID: e.ID, EstimateID: e.EstimateID, CreatedBy: e.CreatedBy, FromID: e.FromID,
		ToID: e.ToID, ToUser: e.ToUser, LeadID: e.LeadID, LeadCompany: e.LeadCompany,
		LeadEmail: e.LeadEmail, LeadMobile: e.LeadMobile, ShareToken: e.ShareToken, LeadNote: e.LeadNote,
		ProjectID: e.ProjectID, ProjectTitle: e.ProjectTitle,
		Title: e.Title, ProductsID: e.ProductsID, TaxIDs: e.TaxIDs,
		LineItems: FromBOQLineItems(e.LineItems), OverheadPct: e.OverheadPct,
		OverheadAmount: e.OverheadAmount, Amount: e.Amount, FinalTotal: e.FinalTotal,
		InternalCost: e.InternalCost, EstimatedProfit: e.EstimatedProfit, MarginPct: e.MarginPct,
		Note: e.Note, Status: e.Status, StatusLabel: e.StatusLabel,
		EstimateDate: e.EstimateDate, DueDate: e.DueDate, Created: e.Created,
	}
}

func FromEstimates(src []domain.Estimate) []EstimateResponse {
	out := make([]EstimateResponse, len(src))
	for i, e := range src {
		out[i] = FromEstimate(e)
	}
	return out
}

type EstimateDetailResponse struct {
	EstimateResponse
	FromUser     string                 `json:"from_user"`
	Products     []ProductResponse      `json:"products"`
	Taxes        []DocumentTaxLineDTO   `json:"taxes"`
	TotalTax     float64                `json:"total_tax"`
	EstimateFrom map[string]interface{} `json:"estimate_from"`
	EstimateTo   map[string]interface{} `json:"estimate_to"`
}

func FromEstimateDetail(d *domain.EstimateDetail) *EstimateDetailResponse {
	if d == nil {
		return nil
	}
	return &EstimateDetailResponse{
		EstimateResponse: FromEstimate(d.Estimate),
		FromUser:         d.FromUser,
		Products:         FromProducts(d.Products),
		Taxes:            FromDocumentTaxLines(d.Taxes),
		TotalTax:         d.TotalTax,
		EstimateFrom:     d.EstimateFrom,
		EstimateTo:       d.EstimateTo,
	}
}
