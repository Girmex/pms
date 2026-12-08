package estimates

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/estimates"
	"pms-backend/internal/domain/invoices"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type EstimateService struct {
	repo        ports.EstimateInvoiceRepository
	productTax  ports.ProductTaxRepository
	users       ports.UserRepository
	collab      ports.CollaborationRepository
	settings    ports.SettingsRepository
	email       ports.EmailService
	pdf         ports.PDFGenerator
	frontendURL string
}

func NewEstimateService(
	repo ports.EstimateInvoiceRepository,
	productTax ports.ProductTaxRepository,
	users ports.UserRepository,
	collab ports.CollaborationRepository,
	settings ports.SettingsRepository,
	email ports.EmailService,
	pdf ports.PDFGenerator,
	frontendURL string,
) *EstimateService {
	return &EstimateService{
		repo: repo, productTax: productTax, users: users, collab: collab,
		settings: settings, email: email, pdf: pdf, frontendURL: frontendURL,
	}
}

func normalizeBOQLineItems(items []estimates.BOQLineItem) ([]estimates.BOQLineItem, float64) {
	out := make([]estimates.BOQLineItem, 0, len(items))
	total := 0.0
	for _, it := range items {
		desc := strings.TrimSpace(it.Description)
		if desc == "" {
			continue
		}
		if it.Quantity <= 0 {
			it.Quantity = 1
		}
		if strings.TrimSpace(it.Unit) == "" {
			it.Unit = "pcs"
		}
		if strings.TrimSpace(it.Category) == "" {
			it.Category = "Material"
		}
		if it.UnitPrice <= 0 && it.UnitCost > 0 {
			it.UnitPrice = math.Round(it.UnitCost*(1+it.MarkupPct/100)*100) / 100
		}
		it.Description = desc
		it.Section = strings.TrimSpace(it.Section)
		it.LineCost = math.Round(it.Quantity*it.UnitCost*100) / 100
		it.LineTotal = math.Round(it.Quantity*it.UnitPrice*100) / 100
		total += it.LineTotal
		out = append(out, it)
	}
	return out, math.Round(total*100) / 100
}

func maskBOQLineCosts(items []estimates.BOQLineItem) {
	for i := range items {
		items[i].UnitCost = 0
		items[i].LineCost = 0
		items[i].MarkupPct = 0
	}
}

func maskEstimateInternalCosts(e *estimates.Estimate) {
	e.InternalCost = 0
	e.EstimatedProfit = 0
	e.MarginPct = 0
	maskBOQLineCosts(e.LineItems)
}

func randomShareToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *EstimateService) GetEstimates(ctx context.Context, user *auth.AuthUser, toID int, statusStr, search string) ([]estimates.Estimate, error) {
	list, _, err := s.GetEstimatesPaged(ctx, user, toID, 0, 0, statusStr, search, "", "", domain.PageQuery{All: true})
	return list, err
}

func (s *EstimateService) GetEstimatesPaged(ctx context.Context, user *auth.AuthUser, toID, leadID, projectID int, statusStr, search, fromDate, toDate string, pq domain.PageQuery) ([]estimates.Estimate, int, error) {
	if user != nil && user.IsClient() {
		return nil, 0, domain.NewError(domain.ErrForbidden, "BOQ Estimates are only presented to leads prior to contract conversion")
	}
	list, total, err := s.repo.ListEstimatesPaged(ctx, user, toID, leadID, projectID, statusStr, search, fromDate, toDate, pq)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *EstimateService) GetEstimateByID(ctx context.Context, user *auth.AuthUser, id int) (*estimates.EstimateDetail, error) {
	if user != nil && user.IsClient() {
		return nil, domain.NewError(domain.ErrForbidden, "BOQ Estimates are only presented to leads prior to contract conversion")
	}
	if id <= 0 {
		return nil, domain.NewError(domain.ErrBadRequest, "Invalid estimate ID")
	}
	detail, err := s.repo.GetEstimateDetail(ctx, id)
	if err != nil {
		return nil, domain.NewError(domain.ErrNotFound, "Estimate not found")
	}
	for _, nt := range []string{"new_estimate", "estimate_accept", "estimate_reject"} {
		s.collab.MarkNotificationsRead(ctx, user.ID, nt, id)
	}
	return detail, nil
}

func (s *EstimateService) CreateEstimate(ctx context.Context, user *auth.AuthUser, input estimates.SaveEstimateInput) (int, error) {
	lines, boqAmt := normalizeBOQLineItems(input.LineItems)
	input.LineItems = lines
	if (input.LeadID <= 0 && input.ToID <= 0) || (len(input.ProductsID) == 0 && len(input.LineItems) == 0) || input.EstimateDate == "" || input.DueDate == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Lead or client, BOQ items or products, estimate date, and due date are required")
	}
	estDt, err1 := utils.ParseDate(input.EstimateDate)
	dueDt, err2 := utils.ParseDate(input.DueDate)
	if err1 != nil || err2 != nil {
		return 0, domain.NewError(domain.ErrBadRequest, "Invalid dates")
	}
	input.EstimateDate = estDt.Format("2006-01-02")
	input.DueDate = dueDt.Format("2006-01-02")
	input.Title = strings.TrimSpace(input.Title)

	prodAmt, _ := s.productTax.SumProductPrices(ctx, input.ProductsID)
	amount := boqAmt + prodAmt
	shareToken := randomShareToken()
	id, err := s.repo.CreateEstimate(ctx, user.ID, amount, shareToken, input)
	if err != nil {
		return 0, err
	}
	if input.Status != 0 && input.ToID > 0 {
		estNum := fmt.Sprintf("EST-%06d", id)
		s.collab.CreateNotification(ctx, "new_estimate", id, user.ID, input.ToID, estNum)
		if input.SendEmailNotification {
			if em, err := s.users.GetUserEmail(ctx, input.ToID); err == nil {
				_ = s.email.SendTemplate(ctx, em, "new_estimate", map[string]string{
					"{ESTIMATE_ID}":       estNum,
					"{ESTIMATE_NUMBER}":   estNum,
					"{ESTIMATE_AMOUNT}":   fmt.Sprintf("%.2f", amount),
					"{ESTIMATE_DATE}":     input.EstimateDate,
					"{ESTIMATE_DUE_DATE}": input.DueDate,
					"{ESTIMATE_URL}":      strings.TrimRight(s.frontendURL, "/") + "/boq/" + shareToken,
				})
			}
		}
	}
	return id, nil
}

func (s *EstimateService) EditEstimate(ctx context.Context, user *auth.AuthUser, input estimates.SaveEstimateInput) error {
	if input.UpdateID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid update_id is required")
	}
	if !user.IsAdmin() {
		existing, err := s.repo.GetEstimateDetail(ctx, input.UpdateID)
		if err != nil {
			return domain.NewError(domain.ErrNotFound, "Estimate not found")
		}
		if existing.CreatedBy != user.ID && existing.Status != 0 {
			return domain.NewError(domain.ErrForbidden, "Access Denied")
		}
	}
	lines, boqAmt := normalizeBOQLineItems(input.LineItems)
	input.LineItems = lines
	if (input.LeadID <= 0 && input.ToID <= 0) || (len(input.ProductsID) == 0 && len(input.LineItems) == 0) {
		return domain.NewError(domain.ErrBadRequest, "Lead or client and at least one BOQ line item or product are required")
	}
	estDt, err1 := utils.ParseDate(input.EstimateDate)
	dueDt, err2 := utils.ParseDate(input.DueDate)
	if err1 != nil || err2 != nil {
		return domain.NewError(domain.ErrBadRequest, "Invalid dates")
	}
	input.EstimateDate = estDt.Format("2006-01-02")
	input.DueDate = dueDt.Format("2006-01-02")
	input.Title = strings.TrimSpace(input.Title)

	prodAmt, _ := s.productTax.SumProductPrices(ctx, input.ProductsID)
	amount := boqAmt + prodAmt
	if err := s.repo.UpdateEstimate(ctx, amount, input); err != nil {
		return err
	}
	if input.Status == 1 && input.ToID > 0 {
		estNum := fmt.Sprintf("EST-%06d", input.UpdateID)
		s.collab.CreateNotification(ctx, "new_estimate", input.UpdateID, user.ID, input.ToID, estNum)
		if input.SendEmailNotification {
			if em, err := s.users.GetUserEmail(ctx, input.ToID); err == nil {
				_ = s.email.SendTemplate(ctx, em, "new_estimate", map[string]string{
					"{ESTIMATE_ID}":       estNum,
					"{ESTIMATE_NUMBER}":   estNum,
					"{ESTIMATE_AMOUNT}":   fmt.Sprintf("%.2f", amount),
					"{ESTIMATE_DATE}":     input.EstimateDate,
					"{ESTIMATE_DUE_DATE}": input.DueDate,
					"{ESTIMATE_URL}":      strings.TrimRight(s.frontendURL, "/") + "/portal/estimates/" + strconv.Itoa(input.UpdateID),
				})
			}
		}
	}
	return nil
}

func (s *EstimateService) DeleteEstimate(ctx context.Context, user *auth.AuthUser, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid estimate ID")
	}
	if !user.IsAdmin() {
		existing, err := s.repo.GetEstimateDetail(ctx, id)
		if err != nil {
			return domain.NewError(domain.ErrNotFound, "Estimate not found")
		}
		if existing.CreatedBy != user.ID {
			return domain.NewError(domain.ErrForbidden, "Access Denied")
		}
	}
	s.collab.DeleteNotificationsByType(ctx, []string{"new_estimate", "estimate_accept", "estimate_reject"}, id)
	return s.repo.DeleteEstimate(ctx, id)
}

func (s *EstimateService) CreateMilestoneInvoice(ctx context.Context, user *auth.AuthUser, estimateID int, input estimates.MilestoneInvoiceInput) (int, error) {
	if estimateID <= 0 {
		return 0, domain.NewError(domain.ErrBadRequest, "Invalid estimate ID")
	}
	detail, err := s.repo.GetEstimateDetail(ctx, estimateID)
	if err != nil {
		return 0, domain.NewError(domain.ErrNotFound, "Estimate not found")
	}
	if detail.ToID <= 0 {
		return 0, domain.NewError(domain.ErrBadRequest, "Convert this Lead to a Client before issuing an invoice")
	}
	pct := input.MilestonePct
	if pct <= 0 || pct > 100 {
		pct = 100
	}
	invDt, err1 := utils.ParseDate(input.InvoiceDate)
	dueDt, err2 := utils.ParseDate(input.DueDate)
	if err1 != nil || err2 != nil {
		invDt = time.Now()
		dueDt = invDt.AddDate(0, 0, 14)
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		title = fmt.Sprintf("%s (%.0f%% Milestone)", detail.EstimateID, pct)
	}
	projID := 0
	if detail.ProjectID != nil {
		projID = *detail.ProjectID
	}

	scaledLines := make([]estimates.BOQLineItem, 0, len(detail.LineItems))
	if len(detail.LineItems) > 0 {
		for _, li := range detail.LineItems {
			li.UnitPrice = math.Round(li.UnitPrice*(pct/100)*100) / 100
			li.UnitCost = math.Round(li.UnitCost*(pct/100)*100) / 100
			li.LineTotal = math.Round(li.Quantity*li.UnitPrice*100) / 100
			li.LineCost = math.Round(li.Quantity*li.UnitCost*100) / 100
			scaledLines = append(scaledLines, li)
		}
	} else {
		for _, pr := range detail.Products {
			price := math.Round(pr.Price*(pct/100)*100) / 100
			cost := math.Round(pr.UnitCost*(pct/100)*100) / 100
			scaledLines = append(scaledLines, estimates.BOQLineItem{
				Category:    pr.Category,
				Description: fmt.Sprintf("%s (%.0f%% of %s)", pr.Name, pct, detail.EstimateID),
				Unit:        pr.Unit,
				Quantity:    1,
				UnitCost:    cost,
				UnitPrice:   price,
				LineCost:    cost,
				LineTotal:   price,
			})
		}
	}
	_, amount := normalizeBOQLineItems(scaledLines)
	if amount == 0 {
		amount = math.Round(detail.Amount*(pct/100)*100) / 100
	}

	invInput := invoices.SaveInvoiceInput{
		InvoiceDate:  invDt.Format("2006-01-02"),
		DueDate:      dueDt.Format("2006-01-02"),
		ToID:         detail.ToID,
		ProjectID:    projID,
		Title:        title,
		LineItems:    scaledLines,
		OverheadPct:  detail.OverheadPct,
		RetentionPct: input.RetentionPct,
		Tax:          detail.TaxIDs,
		Note:         strings.TrimSpace(input.Note),
	}
	if invInput.Note == "" {
		invInput.Note = fmt.Sprintf("Milestone billing (%.0f%%) from %s", pct, detail.EstimateID)
	}
	id, err := s.repo.CreateMilestoneInvoice(ctx, user.ID, estimateID, invInput, amount, pct)
	if err != nil {
		return 0, err
	}
	invNum := fmt.Sprintf("INV-%06d", id)
	s.collab.CreateNotification(ctx, "new_invoice", id, user.ID, detail.ToID, invNum)
	return id, nil
}

func (s *EstimateService) AcceptEstimate(ctx context.Context, user *auth.AuthUser, id int) error {
	if user != nil && user.IsClient() {
		return domain.NewError(domain.ErrForbidden, "BOQ Estimates are only presented to leads prior to contract conversion")
	}
	fromID, toID, err := s.repo.UpdateEstimateStatus(ctx, id, 2)
	if err != nil {
		if err == domain.ErrNotFound {
			return domain.NewError(domain.ErrNotFound, "Estimate not found")
		}
		return err
	}
	if !user.IsAdmin() && toID != user.ID {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	s.collab.CreateNotification(ctx, "estimate_accept", id, user.ID, fromID, fmt.Sprintf("EST-%06d", id))
	return nil
}

func (s *EstimateService) RejectEstimate(ctx context.Context, user *auth.AuthUser, id int) error {
	if user != nil && user.IsClient() {
		return domain.NewError(domain.ErrForbidden, "BOQ Estimates are only presented to leads prior to contract conversion")
	}
	fromID, toID, err := s.repo.UpdateEstimateStatus(ctx, id, 3)
	if err != nil {
		if err == domain.ErrNotFound {
			return domain.NewError(domain.ErrNotFound, "Estimate not found")
		}
		return err
	}
	if !user.IsAdmin() && toID != user.ID {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	s.collab.CreateNotification(ctx, "estimate_reject", id, user.ID, fromID, fmt.Sprintf("EST-%06d", id))
	return nil
}

func (s *EstimateService) ShareEstimateLink(ctx context.Context, user *auth.AuthUser, id int) (string, string, error) {
	if user != nil && user.IsClient() {
		return "", "", domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	if id <= 0 {
		return "", "", domain.NewError(domain.ErrBadRequest, "Invalid estimate ID")
	}
	detail, err := s.repo.GetEstimateDetail(ctx, id)
	if err != nil {
		return "", "", domain.NewError(domain.ErrNotFound, "Estimate not found")
	}
	if user != nil && !user.IsAdmin() && detail.CreatedBy != user.ID {
		return "", "", domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	tok, err := s.repo.EnsureEstimateShareToken(ctx, id, randomShareToken())
	if err != nil {
		return "", "", err
	}
	if detail.Status == 0 {
		_, _, _ = s.repo.UpdateEstimateStatus(ctx, id, 1)
	}
	shareURL := strings.TrimRight(s.frontendURL, "/") + "/boq/" + tok
	return shareURL, tok, nil
}

func (s *EstimateService) GetPublicBOQ(ctx context.Context, token string) (*estimates.EstimateDetail, string, error) {
	tok := strings.TrimSpace(token)
	if tok == "" {
		return nil, "", domain.NewError(domain.ErrNotFound, "BOQ link not found")
	}
	detail, err := s.repo.GetEstimateByShareToken(ctx, tok)
	if err != nil {
		return nil, "", domain.NewError(domain.ErrNotFound, "BOQ link not found or expired")
	}
	maskEstimateInternalCosts(&detail.Estimate)
	for i := range detail.Products {
		detail.Products[i].UnitCost = 0
	}
	general := s.settings.GetMap(ctx, "general")
	sym, _ := general["currency_symbol"].(string)
	if sym == "" {
		sym = "Br "
	}
	return detail, sym, nil
}

func (s *EstimateService) RespondPublicBOQ(ctx context.Context, token, action, note string) error {
	tok := strings.TrimSpace(token)
	if tok == "" {
		return domain.NewError(domain.ErrNotFound, "BOQ link not found")
	}
	act := strings.ToLower(strings.TrimSpace(action))
	var status int
	var notifType string
	switch act {
	case "accept":
		status = 2
		notifType = "estimate_accept"
	case "reject":
		status = 3
		notifType = "estimate_reject"
	default:
		return domain.NewError(domain.ErrBadRequest, "Action must be accept or reject")
	}
	id, fromID, _, err := s.repo.RespondLeadEstimateByToken(ctx, tok, status, strings.TrimSpace(note))
	if err != nil {
		if err == domain.ErrNotFound {
			return domain.NewError(domain.ErrNotFound, "BOQ link not found or expired")
		}
		return err
	}
	if fromID > 0 {
		s.collab.CreateNotification(ctx, notifType, id, 0, fromID, fmt.Sprintf("EST-%06d", id))
	}
	return nil
}

func (s *EstimateService) GeneratePublicBOQPDF(ctx context.Context, token string) ([]byte, string, error) {
	detail, sym, err := s.GetPublicBOQ(ctx, token)
	if err != nil {
		return nil, "", err
	}
	b, err := s.pdf.RenderEstimatePDF(detail, sym)
	return b, detail.EstimateID + "-BOQ.pdf", err
}

func (s *EstimateService) ConvertToInvoice(ctx context.Context, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid estimate ID")
	}
	s.collab.DeleteNotificationsByType(ctx, []string{"new_estimate", "estimate_accept", "estimate_reject"}, id)
	return s.repo.ConvertEstimateToInvoice(ctx, id)
}

func (s *EstimateService) GeneratePDF(ctx context.Context, user *auth.AuthUser, id int) ([]byte, string, error) {
	if user != nil && user.IsClient() {
		return nil, "", domain.NewError(domain.ErrForbidden, "BOQ Estimates are only presented to leads prior to contract conversion")
	}
	detail, err := s.repo.GetEstimateDetail(ctx, id)
	if err != nil {
		return nil, "", domain.NewError(domain.ErrNotFound, "Estimate not found")
	}
	maskEstimateInternalCosts(&detail.Estimate)
	general := s.settings.GetMap(ctx, "general")
	sym, _ := general["currency_symbol"].(string)
	if sym == "" {
		sym = "Br "
	}
	b, err := s.pdf.RenderEstimatePDF(detail, sym)
	return b, detail.EstimateID + ".pdf", err
}