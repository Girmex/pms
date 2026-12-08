package pdf

import (
	"bytes"
	"fmt"

	"pms-backend/internal/domain/estimates"
	"pms-backend/internal/domain/invoices"

	"github.com/go-pdf/fpdf"
)

type FPDFGenerator struct{}

func NewFPDFGenerator() *FPDFGenerator {
	return &FPDFGenerator{}
}

func (g *FPDFGenerator) RenderEstimatePDF(detail *estimates.EstimateDetail, currencySymbol string) ([]byte, error) {
	return renderEstimateDocument(
		"ESTIMATE",
		detail.EstimateID,
		detail.Title,
		detail.ProjectTitle,
		detail.FromUser,
		detail.ToUser,
		"Estimate Date",
		detail.EstimateDate,
		detail.DueDate,
		detail.Products,
		detail.LineItems,
		detail.Taxes,
		detail.Amount,
		detail.OverheadPct,
		detail.OverheadAmount,
		0,
		0,
		detail.FinalTotal,
		detail.Note,
		currencySymbol,
	)
}

func (g *FPDFGenerator) RenderInvoicePDF(detail *invoices.InvoiceDetail, currencySymbol string) ([]byte, error) {
	return renderInvoiceDocument(
		"INVOICE",
		detail.InvoiceID,
		detail.Title,
		detail.ProjectTitle,
		detail.FromUser,
		detail.ToUser,
		"Invoice Date",
		detail.InvoiceDate,
		detail.DueDate,
		detail.Items,
		detail.Products,
		detail.LineItems,
		detail.Taxes,
		detail.Amount,
		detail.OverheadPct,
		detail.OverheadAmount,
		detail.RetentionPct,
		detail.RetentionAmount,
		detail.PayableTotal,
		detail.Note,
		currencySymbol,
	)
}

func renderEstimateDocument(
	docTitle, docNumber, title, projectTitle, fromName, toName, dateLabel, dateVal, dueVal string,
	products []estimates.Product,
	lineItems []estimates.BOQLineItem,
	taxes []estimates.DocumentTaxLine,
	amount, overheadPct, overheadAmt, retentionPct, retentionAmt, payableTotal float64,
	note, currSym string,
) ([]byte, error) {
	if currSym == "" {
		currSym = "Br "
	}
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 20)
	pdf.Cell(110, 10, docTitle)
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(80, 10, docNumber, "", 1, "R", false, 0, "")
	if title != "" || projectTitle != "" {
		pdf.SetFont("Arial", "B", 10)
		sub := title
		if projectTitle != "" {
			if sub != "" {
				sub += " | Project: " + projectTitle
			} else {
				sub = "Project: " + projectTitle
			}
		}
		pdf.CellFormat(190, 6, sub, "", 1, "L", false, 0, "")
	}
	pdf.Ln(3)

	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(95, 6, "From: "+fromName)
	pdf.CellFormat(95, 6, "To: "+toName, "", 1, "R", false, 0, "")
	pdf.SetFont("Arial", "", 10)
	pdf.Cell(95, 6, fmt.Sprintf("%s: %s", dateLabel, dateVal))
	pdf.CellFormat(95, 6, fmt.Sprintf("Due Date: %s", dueVal), "", 1, "R", false, 0, "")
	pdf.Ln(5)

	pdf.SetFillColor(240, 240, 245)
	pdf.SetFont("Arial", "B", 9)
	pdf.CellFormat(95, 8, "BOQ Item / Description", "1", 0, "L", true, 0, "")
	pdf.CellFormat(20, 8, "Qty", "1", 0, "R", true, 0, "")
	pdf.CellFormat(20, 8, "Unit", "1", 0, "C", true, 0, "")
	pdf.CellFormat(25, 8, "Rate", "1", 0, "R", true, 0, "")
	pdf.CellFormat(30, 8, "Total", "1", 1, "R", true, 0, "")
	pdf.SetFont("Arial", "", 9)

	for _, li := range lineItems {
		label := li.Description
		if li.Section != "" {
			label = fmt.Sprintf("[%s] %s", li.Section, li.Description)
		}
		pdf.CellFormat(95, 7, label, "1", 0, "L", false, 0, "")
		pdf.CellFormat(20, 7, fmt.Sprintf("%.2f", li.Quantity), "1", 0, "R", false, 0, "")
		pdf.CellFormat(20, 7, li.Unit, "1", 0, "C", false, 0, "")
		pdf.CellFormat(25, 7, fmt.Sprintf("%s%.2f", currSym, li.UnitPrice), "1", 0, "R", false, 0, "")
		pdf.CellFormat(30, 7, fmt.Sprintf("%s%.2f", currSym, li.LineTotal), "1", 1, "R", false, 0, "")
	}
	for _, pr := range products {
		unit := pr.Unit
		if unit == "" {
			unit = "pcs"
		}
		pdf.CellFormat(95, 7, pr.Name, "1", 0, "L", false, 0, "")
		pdf.CellFormat(20, 7, "1.00", "1", 0, "R", false, 0, "")
		pdf.CellFormat(20, 7, unit, "1", 0, "C", false, 0, "")
		pdf.CellFormat(25, 7, fmt.Sprintf("%s%.2f", currSym, pr.Price), "1", 0, "R", false, 0, "")
		pdf.CellFormat(30, 7, fmt.Sprintf("%s%.2f", currSym, pr.Price), "1", 1, "R", false, 0, "")
	}

	pdf.Ln(4)
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(160, 7, "Subtotal:", "", 0, "R", false, 0, "")
	pdf.CellFormat(30, 7, fmt.Sprintf("%s%.2f", currSym, amount), "", 1, "R", false, 0, "")

	if overheadPct > 0 {
		pdf.CellFormat(160, 7, fmt.Sprintf("Overhead / Markup (%.2f%%):", overheadPct), "", 0, "R", false, 0, "")
		pdf.CellFormat(30, 7, fmt.Sprintf("%s%.2f", currSym, overheadAmt), "", 1, "R", false, 0, "")
	}

	for _, tx := range taxes {
		pdf.CellFormat(160, 7, fmt.Sprintf("%s (%.2f%%):", tx.Title, tx.Tax), "", 0, "R", false, 0, "")
		pdf.CellFormat(30, 7, fmt.Sprintf("%s%.2f", currSym, tx.TaxAmount), "", 1, "R", false, 0, "")
	}

	if retentionPct > 0 {
		pdf.CellFormat(160, 7, fmt.Sprintf("Retention Deduction (%.2f%%):", retentionPct), "", 0, "R", false, 0, "")
		pdf.CellFormat(30, 7, fmt.Sprintf("-%s%.2f", currSym, retentionAmt), "", 1, "R", false, 0, "")
	}

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(160, 9, "Total Payable:", "", 0, "R", false, 0, "")
	pdf.CellFormat(30, 9, fmt.Sprintf("%s%.2f", currSym, payableTotal), "", 1, "R", false, 0, "")

	if note != "" {
		pdf.Ln(6)
		pdf.SetFont("Arial", "I", 9)
		pdf.MultiCell(190, 5, "Note: "+note, "", "L", false)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func renderInvoiceDocument(
	docTitle, docNumber, title, projectTitle, fromName, toName, dateLabel, dateVal, dueVal string,
	items []invoices.DocumentProjectItem,
	products []invoices.Product,
	lineItems []invoices.BOQLineItem,
	taxes []invoices.DocumentTaxLine,
	amount, overheadPct, overheadAmt, retentionPct, retentionAmt, payableTotal float64,
	note, currSym string,
) ([]byte, error) {
	if currSym == "" {
		currSym = "Br "
	}
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 20)
	pdf.Cell(110, 10, docTitle)
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(80, 10, docNumber, "", 1, "R", false, 0, "")
	if title != "" || projectTitle != "" {
		pdf.SetFont("Arial", "B", 10)
		sub := title
		if projectTitle != "" {
			if sub != "" {
				sub += " | Project: " + projectTitle
			} else {
				sub = "Project: " + projectTitle
			}
		}
		pdf.CellFormat(190, 6, sub, "", 1, "L", false, 0, "")
	}
	pdf.Ln(3)

	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(95, 6, "From: "+fromName)
	pdf.CellFormat(95, 6, "To: "+toName, "", 1, "R", false, 0, "")
	pdf.SetFont("Arial", "", 10)
	pdf.Cell(95, 6, fmt.Sprintf("%s: %s", dateLabel, dateVal))
	pdf.CellFormat(95, 6, fmt.Sprintf("Due Date: %s", dueVal), "", 1, "R", false, 0, "")
	pdf.Ln(5)

	pdf.SetFillColor(240, 240, 245)
	pdf.SetFont("Arial", "B", 9)
	pdf.CellFormat(95, 8, "BOQ Item / Description", "1", 0, "L", true, 0, "")
	pdf.CellFormat(20, 8, "Qty", "1", 0, "R", true, 0, "")
	pdf.CellFormat(20, 8, "Unit", "1", 0, "C", true, 0, "")
	pdf.CellFormat(25, 8, "Rate", "1", 0, "R", true, 0, "")
	pdf.CellFormat(30, 8, "Total", "1", 1, "R", true, 0, "")
	pdf.SetFont("Arial", "", 9)

	for _, li := range lineItems {
		label := li.Description
		if li.Section != "" {
			label = fmt.Sprintf("[%s] %s", li.Section, li.Description)
		}
		pdf.CellFormat(95, 7, label, "1", 0, "L", false, 0, "")
		pdf.CellFormat(20, 7, fmt.Sprintf("%.2f", li.Quantity), "1", 0, "R", false, 0, "")
		pdf.CellFormat(20, 7, li.Unit, "1", 0, "C", false, 0, "")
		pdf.CellFormat(25, 7, fmt.Sprintf("%s%.2f", currSym, li.UnitPrice), "1", 0, "R", false, 0, "")
		pdf.CellFormat(30, 7, fmt.Sprintf("%s%.2f", currSym, li.LineTotal), "1", 1, "R", false, 0, "")
	}
	for _, it := range items {
		pdf.CellFormat(95, 7, fmt.Sprintf("%s (Project)", it.Title), "1", 0, "L", false, 0, "")
		pdf.CellFormat(20, 7, "1.00", "1", 0, "R", false, 0, "")
		pdf.CellFormat(20, 7, "ls", "1", 0, "C", false, 0, "")
		pdf.CellFormat(25, 7, fmt.Sprintf("%s%.2f", currSym, it.Budget), "1", 0, "R", false, 0, "")
		pdf.CellFormat(30, 7, fmt.Sprintf("%s%.2f", currSym, it.Budget), "1", 1, "R", false, 0, "")
	}
	for _, pr := range products {
		unit := pr.Unit
		if unit == "" {
			unit = "pcs"
		}
		pdf.CellFormat(95, 7, pr.Name, "1", 0, "L", false, 0, "")
		pdf.CellFormat(20, 7, "1.00", "1", 0, "R", false, 0, "")
		pdf.CellFormat(20, 7, unit, "1", 0, "C", false, 0, "")
		pdf.CellFormat(25, 7, fmt.Sprintf("%s%.2f", currSym, pr.Price), "1", 0, "R", false, 0, "")
		pdf.CellFormat(30, 7, fmt.Sprintf("%s%.2f", currSym, pr.Price), "1", 1, "R", false, 0, "")
	}

	pdf.Ln(4)
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(160, 7, "Subtotal:", "", 0, "R", false, 0, "")
	pdf.CellFormat(30, 7, fmt.Sprintf("%s%.2f", currSym, amount), "", 1, "R", false, 0, "")

	if overheadPct > 0 {
		pdf.CellFormat(160, 7, fmt.Sprintf("Overhead / Markup (%.2f%%):", overheadPct), "", 0, "R", false, 0, "")
		pdf.CellFormat(30, 7, fmt.Sprintf("%s%.2f", currSym, overheadAmt), "", 1, "R", false, 0, "")
	}

	for _, tx := range taxes {
		pdf.CellFormat(160, 7, fmt.Sprintf("%s (%.2f%%):", tx.Title, tx.Tax), "", 0, "R", false, 0, "")
		pdf.CellFormat(30, 7, fmt.Sprintf("%s%.2f", currSym, tx.TaxAmount), "", 1, "R", false, 0, "")
	}

	if retentionPct > 0 {
		pdf.CellFormat(160, 7, fmt.Sprintf("Retention Deduction (%.2f%%):", retentionPct), "", 0, "R", false, 0, "")
		pdf.CellFormat(30, 7, fmt.Sprintf("-%s%.2f", currSym, retentionAmt), "", 1, "R", false, 0, "")
	}

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(160, 9, "Total Payable:", "", 0, "R", false, 0, "")
	pdf.CellFormat(30, 9, fmt.Sprintf("%s%.2f", currSym, payableTotal), "", 1, "R", false, 0, "")

	if note != "" {
		pdf.Ln(6)
		pdf.SetFont("Arial", "I", 9)
		pdf.MultiCell(190, 5, "Note: "+note, "", "L", false)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}