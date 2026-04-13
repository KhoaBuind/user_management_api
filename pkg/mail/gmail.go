package mail

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
	"time"
	"user_management_api/internal/utils"
	"user_management_api/pkg/logger"

	"github.com/rs/zerolog"
)

type MailGmailConfig struct {
	SMTPUserName string
	NameSender   string
	SMTPHost     string
	SMTPPort     string
	SMTPPassword string
}
type MailGmailProvider struct {
	config *MailGmailConfig
	Logger *zerolog.Logger
}

func NewMailGmailProvider(config *MailConfig) (EmailServiceProvider, error) {
	mailGmailConfig, ok := config.ProviderConfig["gmail"].(map[string]any)
	if !ok {
		return nil, utils.NewError("Invalid or missing gmail config", utils.ErrCodeInternal)
	}
	return &MailGmailProvider{
		config: &MailGmailConfig{
			SMTPHost:     mailGmailConfig["SMTPHost"].(string),
			SMTPPort:     mailGmailConfig["SMTPPort"].(string),
			SMTPPassword: mailGmailConfig["SMTPPassword"].(string),
			SMTPUserName: mailGmailConfig["SMTPUserName"].(string),
			NameSender:   mailGmailConfig["NameSender"].(string),
		},
		Logger: config.Logger,
	}, nil
}

func (p *MailGmailProvider) SendMail(ctx context.Context, email *Email) error {
	traceId := logger.GetTraceId(ctx)
	start := time.Now()

	email.From = Address{
		Email: p.config.SMTPUserName,
		Name:  p.config.NameSender,
	}

	recipients := make([]string, len(email.To))
	toAddrs := make([]string, len(email.To))
	for i, addr := range email.To {
		recipients[i] = addr.Email
		toAddrs[i] = fmt.Sprintf("%s <%s>", addr.Name, addr.Email)
	}

	contentType := "text/plain; charset=\"UTF-8\""
	body := email.Body
	if email.HTMLBody != "" {
		contentType = "text/html; charset=\"UTF-8\""
		body = email.HTMLBody
	}

	payload := fmt.Sprintf(
		"From: %s <%s>\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: %s\r\n\r\n%s",
		p.config.NameSender,
		p.config.SMTPUserName,
		strings.Join(toAddrs, ", "),
		email.Subject,
		contentType,
		body,
	)

	auth := smtp.PlainAuth("", p.config.SMTPUserName, p.config.SMTPPassword, p.config.SMTPHost)

	err := smtp.SendMail(p.config.SMTPHost+":"+p.config.SMTPPort, auth, p.config.SMTPUserName, recipients, []byte(payload))
	if err != nil {
		p.Logger.Error().Str("trace_id", traceId).
			Dur("Duration", time.Since(start)).
			Str("Operation", "SendMail").
			Err(err).
			Msg("Fail to send mail")
		return utils.WrapError("Fail to send mail", utils.ErrCodeInternal, err)
	}
	return nil
}
