package ports

import (
	"context"
	"io"
	"time"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/estimates"
	"pms-backend/internal/domain/invoices"
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) bool
}

type TokenService interface {
	Sign(userID int, ttl time.Duration) (string, error)
	Verify(tokenStr string) (int, error)
}

type EmailService interface {
	SendHTML(ctx context.Context, toEmail, subject, htmlBody string) error
	SendTemplate(ctx context.Context, toEmail, templateName string, vars map[string]string) error
}

type FileStorage interface {
	Save(subDir, originalFilename, contentType string, r io.Reader, allowedExts []string) (domain.UploadedFile, error)
	Delete(subDir, filename string)
}

type PDFGenerator interface {
	RenderEstimatePDF(detail *estimates.EstimateDetail, currencySymbol string) ([]byte, error)
	RenderInvoicePDF(detail *invoices.InvoiceDetail, currencySymbol string) ([]byte, error)
}

type ChapaGateway interface {
	InitializeTransaction(ctx context.Context, secretKey string, payload map[string]interface{}) (map[string]interface{}, error)
	VerifyTransaction(ctx context.Context, secretKey, txRef string) (paid bool, raw map[string]interface{}, err error)
}
