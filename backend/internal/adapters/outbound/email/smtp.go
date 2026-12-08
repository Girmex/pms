package email

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"

	"pms-backend/internal/ports"
)

type SMTPEmailService struct {
	settings    ports.SettingsRepository
	frontendURL string
}

func NewSMTPEmailService(settings ports.SettingsRepository, frontendURL string) *SMTPEmailService {
	return &SMTPEmailService{settings: settings, frontendURL: frontendURL}
}

func (s *SMTPEmailService) SendTemplate(ctx context.Context, toEmail, templateName string, vars map[string]string) error {
	tpl, err := s.settings.GetEmailTemplateByName(ctx, templateName)
	if err != nil {
		return err
	}

	general := s.settings.GetMap(ctx, "general")
	companyName, _ := general["company_name"].(string)
	fullLogo, _ := general["full_logo"].(string)
	logoURL := ""
	if fullLogo != "" {
		logoURL = strings.TrimRight(s.frontendURL, "/") + "/uploads/logos/" + fullLogo
	}

	merged := map[string]string{
		"{COMPANY_NAME}":  companyName,
		"{DASHBOARD_URL}": strings.TrimRight(s.frontendURL, "/") + "/portal",
		"{LOGO_URL}":      logoURL,
	}
	for k, v := range vars {
		merged[k] = v
	}

	subject := tpl.Subject
	body := tpl.Message
	for k, v := range merged {
		subject = strings.ReplaceAll(subject, k, v)
		body = strings.ReplaceAll(body, k, v)
	}

	return s.SendHTML(ctx, toEmail, subject, body)
}

func (s *SMTPEmailService) SendHTML(ctx context.Context, toEmail, subject, htmlBody string) error {
	if strings.TrimSpace(toEmail) == "" {
		return fmt.Errorf("empty recipient email")
	}
	emailCfg := s.settings.GetMap(ctx, "email")
	host, _ := emailCfg["smtp_host"].(string)
	port, _ := emailCfg["smtp_port"].(string)
	user, _ := emailCfg["smtp_username"].(string)
	pass, _ := emailCfg["smtp_password"].(string)
	enc, _ := emailCfg["smtp_encryption"].(string)
	from, _ := emailCfg["from_email"].(string)

	if host == "" || port == "" {
		return nil
	}
	if from == "" {
		from = user
	}

	var msg strings.Builder
	msg.WriteString(fmt.Sprintf("From: %s\r\n", from))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", toEmail))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n")
	msg.WriteString(htmlBody)

	addr := net.JoinHostPort(host, port)
	var auth smtp.Auth
	if user != "" {
		auth = smtp.PlainAuth("", user, pass, host)
	}

	if strings.EqualFold(enc, "ssl") {
		conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host})
		if err != nil {
			return err
		}
		client, err := smtp.NewClient(conn, host)
		if err != nil {
			return err
		}
		defer client.Quit()
		if auth != nil {
			if err := client.Auth(auth); err != nil {
				return err
			}
		}
		if err := client.Mail(from); err != nil {
			return err
		}
		if err := client.Rcpt(toEmail); err != nil {
			return err
		}
		w, err := client.Data()
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(msg.String())); err != nil {
			return err
		}
		return w.Close()
	}

	return smtp.SendMail(addr, auth, from, []string{toEmail}, []byte(msg.String()))
}
