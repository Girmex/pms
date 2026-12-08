package invoices

import (
	"context"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/invoices"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type InvoiceService struct {
	repo        ports.EstimateInvoiceRepository
	productTax  ports.ProductTaxRepository
	users       ports.UserRepository
	collab      ports.CollaborationRepository
	settings    ports.SettingsRepository
	email       ports.EmailService
	storage     ports.FileStorage
	pdf         ports.PDFGenerator
	chapa       ports.ChapaGateway
	frontendURL string
}

func NewInvoiceService(
	repo ports.EstimateInvoiceRepository,
	productTax ports.ProductTaxRepository,
	users ports.UserRepository,
	collab ports.CollaborationRepository,
	settings ports.SettingsRepository,
	email ports.EmailService,
	storage ports.FileStorage,
	pdf ports.PDFGenerator,
	chapa ports.ChapaGateway,
	frontendURL string,
) *InvoiceService {
	return &InvoiceService{
		repo: repo, productTax: productTax, users: users, collab: collab,
		settings: settings, email: email, storage: storage, pdf: pdf, chapa: chapa, frontendURL: frontendURL,
	}
}

func normalizeBOQLineItems(items []invoices.BOQLineItem) ([]invoices.BOQLineItem, float64) {
	out := make([]invoices.BOQLineItem, 0, len(items))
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

func maskBOQLineCosts(items []invoices.BOQLineItem) {
	for i := range items {
		items[i].UnitCost = 0
		items[i].LineCost = 0
		items[i].MarkupPct = 0
	}
}

func (s *InvoiceService) GetInvoices(ctx context.Context, user *auth.AuthUser, toID, itemID int, statusStr, search string) ([]invoices.Invoice, error) {
	list, _, err := s.GetInvoicesPaged(ctx, user, toID, itemID, statusStr, search, "", "", domain.PageQuery{All: true})
	return list, err
}

func (s *InvoiceService) GetInvoicesPaged(ctx context.Context, user *auth.AuthUser, toID, itemID int, statusStr, search, fromDate, toDate string, pq domain.PageQuery) ([]invoices.Invoice, int, error) {
	list, total, err := s.repo.ListInvoicesPaged(ctx, user, toID, itemID, statusStr, search, fromDate, toDate, pq)
	if err != nil {
		return nil, 0, err
	}
	if user.IsClient() {
		for i := range list {
			list[i].InternalCost = 0
			maskBOQLineCosts(list[i].LineItems)
		}
	}
	return list, total, nil
}

func (s *InvoiceService) GetPayments(ctx context.Context, user *auth.AuthUser, toID int, statusStr string) ([]invoices.Payment, error) {
	return s.repo.ListPayments(ctx, user, toID, statusStr)
}

func (s *InvoiceService) GetPaymentsPaged(ctx context.Context, user *auth.AuthUser, toID int, statusStr, search, paymentType, fromDate, toDate string, pq domain.PageQuery) ([]invoices.Payment, int, error) {
	return s.repo.ListPaymentsPaged(ctx, user, toID, statusStr, search, paymentType, fromDate, toDate, pq)
}

func (s *InvoiceService) GetInvoiceByID(ctx context.Context, user *auth.AuthUser, id int) (*invoices.InvoiceDetail, error) {
	detail, err := s.repo.GetInvoiceDetail(ctx, id)
	if err != nil {
		return nil, domain.NewError(domain.ErrNotFound, "Invoice not found")
	}
	if user.IsClient() && detail.ToID != user.ID {
		return nil, domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	if user.IsClient() {
		detail.InternalCost = 0
		maskBOQLineCosts(detail.LineItems)
		for i := range detail.Products {
			detail.Products[i].UnitCost = 0
		}
	}
	for _, nt := range []string{"new_invoice", "payment_received", "bank_transfer", "bank_transfer_accept", "bank_transfer_reject"} {
		s.collab.MarkNotificationsRead(ctx, user.ID, nt, id)
	}
	return detail, nil
}

func (s *InvoiceService) GetProjectCostSummary(ctx context.Context, user *auth.AuthUser, projectID int) (*invoices.ProjectCostSummary, error) {
	if projectID <= 0 {
		return nil, domain.NewError(domain.ErrBadRequest, "Invalid project ID")
	}
	if !user.IsAdmin() && (user.IsClient() || !s.settings.HasPermission(ctx, user.GroupID, "project_budget")) {
		return nil, domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	sum, err := s.repo.GetProjectCostSummary(ctx, projectID)
	if err != nil {
		return nil, domain.NewError(domain.ErrNotFound, "Project not found")
	}
	return sum, nil
}

func (s *InvoiceService) CreateInvoice(ctx context.Context, user *auth.AuthUser, input invoices.SaveInvoiceInput) (int, error) {
	lines, boqAmt := normalizeBOQLineItems(input.LineItems)
	input.LineItems = lines
	if input.ToID <= 0 || (len(input.ItemsID) == 0 && len(input.ProductsID) == 0 && len(input.LineItems) == 0) || input.InvoiceDate == "" || input.DueDate == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Client, items/products/BOQ lines, invoice date, and due date are required")
	}
	invDt, err1 := utils.ParseDate(input.InvoiceDate)
	dueDt, err2 := utils.ParseDate(input.DueDate)
	if err1 != nil || err2 != nil {
		return 0, domain.NewError(domain.ErrBadRequest, "Invalid dates")
	}
	input.InvoiceDate = invDt.Format("2006-01-02")
	input.DueDate = dueDt.Format("2006-01-02")
	input.Title = strings.TrimSpace(input.Title)

	projAmt, _ := s.repo.SumProjectBudgets(ctx, input.ItemsID)
	prodAmt, _ := s.productTax.SumProductPrices(ctx, input.ProductsID)
	amount := projAmt + prodAmt + boqAmt

	payType := ""
	var payDate *string
	if input.Status == 1 {
		payType = "By Admin"
		today := time.Now().Format("2006-01-02")
		payDate = &today
	}

	id, err := s.repo.CreateInvoice(ctx, user.ID, amount, payType, payDate, input)
	if err != nil {
		return 0, err
	}
	invNum := fmt.Sprintf("INV-%06d", id)
	s.collab.CreateNotification(ctx, "new_invoice", id, user.ID, input.ToID, invNum)
	if input.SendEmailNotification {
		if em, err := s.users.GetUserEmail(ctx, input.ToID); err == nil {
			_ = s.email.SendTemplate(ctx, em, "new_invoice", map[string]string{
				"{INVOICE_ID}":       invNum,
				"{INVOICE_NUMBER}":   invNum,
				"{INVOICE_AMOUNT}":   fmt.Sprintf("%.2f", amount),
				"{INVOICE_DATE}":     input.InvoiceDate,
				"{INVOICE_DUE_DATE}": input.DueDate,
				"{INVOICE_URL}":      strings.TrimRight(s.frontendURL, "/") + "/portal/invoices/" + strconv.Itoa(id),
			})
		}
	}
	return id, nil
}

func (s *InvoiceService) EditInvoice(ctx context.Context, input invoices.SaveInvoiceInput) error {
	if input.UpdateID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid update_id is required")
	}
	lines, boqAmt := normalizeBOQLineItems(input.LineItems)
	input.LineItems = lines
	invDt, err1 := utils.ParseDate(input.InvoiceDate)
	dueDt, err2 := utils.ParseDate(input.DueDate)
	if err1 != nil || err2 != nil {
		return domain.NewError(domain.ErrBadRequest, "Invalid dates")
	}
	input.InvoiceDate = invDt.Format("2006-01-02")
	input.DueDate = dueDt.Format("2006-01-02")
	input.Title = strings.TrimSpace(input.Title)

	projAmt, _ := s.repo.SumProjectBudgets(ctx, input.ItemsID)
	prodAmt, _ := s.productTax.SumProductPrices(ctx, input.ProductsID)
	return s.repo.UpdateInvoice(ctx, projAmt+prodAmt+boqAmt, input)
}

func (s *InvoiceService) DeleteInvoice(ctx context.Context, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid invoice ID")
	}
	rec, err := s.repo.DeleteInvoice(ctx, id)
	if rec != "" {
		s.storage.Delete("receipt", rec)
	}
	s.collab.DeleteNotificationsByType(ctx, []string{"new_invoice", "payment_received", "bank_transfer", "bank_transfer_accept", "bank_transfer_reject"}, id)
	return err
}

func (s *InvoiceService) ConvertToEstimate(ctx context.Context, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid invoice ID")
	}
	s.collab.DeleteNotificationsByType(ctx, []string{"new_invoice", "payment_received", "bank_transfer", "bank_transfer_accept", "bank_transfer_reject"}, id)
	return s.repo.ConvertInvoiceToEstimate(ctx, id)
}

func (s *InvoiceService) GeneratePDF(ctx context.Context, user *auth.AuthUser, id int) ([]byte, string, error) {
	detail, err := s.repo.GetInvoiceDetail(ctx, id)
	if err != nil {
		return nil, "", domain.NewError(domain.ErrNotFound, "Invoice not found")
	}
	if user.IsClient() && detail.ToID != user.ID {
		return nil, "", domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	general := s.settings.GetMap(ctx, "general")
	sym, _ := general["currency_symbol"].(string)
	if sym == "" {
		sym = "Br "
	}
	b, err := s.pdf.RenderInvoicePDF(detail, sym)
	return b, detail.InvoiceID + ".pdf", err
}

func (s *InvoiceService) OrderCompleted(ctx context.Context, user *auth.AuthUser, invoiceID int, paymentType string, paidAmount float64, receiptReader io.Reader, receiptName, contentType string) (string, error) {
	paymentType = strings.TrimSpace(paymentType)
	if invoiceID <= 0 || paymentType == "" {
		return "", domain.NewError(domain.ErrBadRequest, "Invoice ID and payment type are required")
	}
	today := time.Now().Format("2006-01-02")
	invNum := fmt.Sprintf("INV-%06d", invoiceID)

	if strings.EqualFold(paymentType, "Bank") || strings.EqualFold(paymentType, "Bank Transfer") || strings.EqualFold(paymentType, "Receipt") || (strings.EqualFold(paymentType, "Telebirr") && receiptReader != nil) {
		if receiptReader == nil || receiptName == "" {
			return "", domain.NewError(domain.ErrBadRequest, "Payment receipt file is required")
		}
		saved, err := s.storage.Save("receipt", receiptName, contentType, receiptReader, []string{"jpg", "jpeg", "png", "pdf", "webp"})
		if err != nil {
			return "", err
		}
		if err := s.repo.RecordBankTransfer(ctx, invoiceID, today, saved.FileName); err != nil {
			return "", err
		}
		if !user.IsAdmin() {
			utils.NotifyAdmins(ctx, s.users, s.collab, "bank_transfer", invoiceID, user.ID, invNum)
		}
		return "Payment receipt uploaded and pending approval", nil
	}

	if !strings.EqualFold(paymentType, "Chapa") && !strings.EqualFold(paymentType, "Telebirr") {
		return "", domain.NewError(domain.ErrBadRequest, "Unsupported payment method. Only Chapa, Telebirr, or receipt upload are allowed.")
	}

	if err := s.repo.RecordDirectPayment(ctx, invoiceID, paymentType, today, paidAmount); err != nil {
		return "", err
	}
	if !user.IsAdmin() {
		utils.NotifyAdmins(ctx, s.users, s.collab, "payment_received", invoiceID, user.ID, invNum)
	}
	return "Payment recorded successfully", nil
}

func (s *InvoiceService) AcceptBankTransfer(ctx context.Context, user *auth.AuthUser, invoiceID int) error {
	if invoiceID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid invoice id is required")
	}
	toID, err := s.repo.UpdateInvoiceBankApproval(ctx, invoiceID, 1)
	if err != nil {
		return err
	}
	s.collab.CreateNotification(ctx, "bank_transfer_accept", invoiceID, user.ID, toID, fmt.Sprintf("INV-%06d", invoiceID))
	return nil
}

func (s *InvoiceService) RejectBankTransfer(ctx context.Context, user *auth.AuthUser, invoiceID int) error {
	if invoiceID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid invoice id is required")
	}
	toID, err := s.repo.UpdateInvoiceBankApproval(ctx, invoiceID, 3)
	if err != nil {
		return err
	}
	s.collab.CreateNotification(ctx, "bank_transfer_reject", invoiceID, user.ID, toID, fmt.Sprintf("INV-%06d", invoiceID))
	return nil
}

func (s *InvoiceService) CreateChapaSession(ctx context.Context, user *auth.AuthUser, invoiceID int) (map[string]interface{}, error) {
	detail, err := s.repo.GetInvoiceDetail(ctx, invoiceID)
	if err != nil {
		return nil, domain.NewError(domain.ErrNotFound, "Invoice not found")
	}
	paymentCfg := s.settings.GetMap(ctx, "payment")
	secretKey, _ := paymentCfg["chapa_secret_key"].(string)
	if secretKey == "" {
		return nil, domain.NewError(domain.ErrBadRequest, "Chapa is not configured")
	}
	general := s.settings.GetMap(ctx, "general")
	currency, _ := general["currency_code"].(string)
	if currency == "" {
		currency = "ETB"
	}
	txRef := fmt.Sprintf("INV-%d-%d", invoiceID, time.Now().Unix())
	returnURL := fmt.Sprintf("%s/portal/invoices/%d?chapa_tx_ref=%s", strings.TrimRight(s.frontendURL, "/"), invoiceID, txRef)

	payload := map[string]interface{}{
		"amount":       fmt.Sprintf("%.2f", detail.FinalTotal),
		"currency":     currency,
		"email":        user.Email,
		"first_name":   user.FirstName,
		"last_name":    user.LastName,
		"tx_ref":       txRef,
		"return_url":   returnURL,
		"callback_url": returnURL,
		"customization": map[string]string{
			"title":       detail.InvoiceID,
			"description": fmt.Sprintf("Payment for %s", detail.InvoiceID),
		},
	}
	return s.chapa.InitializeTransaction(ctx, secretKey, payload)
}

func (s *InvoiceService) VerifyChapaTransaction(ctx context.Context, user *auth.AuthUser, txRef string) (map[string]interface{}, error) {
	txRef = strings.TrimSpace(txRef)
	if txRef == "" {
		return nil, domain.NewError(domain.ErrBadRequest, "Missing Chapa transaction reference")
	}
	paymentCfg := s.settings.GetMap(ctx, "payment")
	secretKey, _ := paymentCfg["chapa_secret_key"].(string)
	if secretKey == "" {
		return nil, domain.NewError(domain.ErrBadRequest, "Chapa is not configured")
	}
	paid, raw, err := s.chapa.VerifyTransaction(ctx, secretKey, txRef)
	if err != nil {
		return nil, err
	}
	if !paid {
		return nil, domain.NewError(domain.ErrBadRequest, "Chapa payment not completed")
	}
	parts := strings.Split(txRef, "-")
	if len(parts) >= 2 {
		if invID, convErr := strconv.Atoi(parts[1]); convErr == nil && invID > 0 {
			_ = s.repo.RecordDirectPayment(ctx, invID, "Chapa", time.Now().Format("2006-01-02"), 0)
			utils.NotifyAdmins(ctx, s.users, s.collab, "payment_received", invID, user.ID, fmt.Sprintf("INV-%06d", invID))
		}
	}
	return raw, nil
}