package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"
	"user_management_api/internal/utils"
	"user_management_api/pkg/logger"

	"github.com/rs/zerolog"
)

type MailTrapConfig struct {
	MailSender     string
	NameSender     string
	MailTrapUrl    string
	MailTrapAPIKey string
}
type MailTrapProvider struct {
	client *http.Client
	config *MailTrapConfig
	Logger *zerolog.Logger
}

func NewMailTrapProvider(config *MailConfig) (EmailServiceProvider, error) {
	mailTrapConfig, ok := config.ProviderConfig["mailtrap"].(map[string]any)
	if !ok {
		return nil, utils.NewError("Invalid or missing Mailtrap config", utils.ErrCodeInternal)
	}
	return &MailTrapProvider{
		client: &http.Client{
			Timeout: config.timeout,
		},
		config: &MailTrapConfig{
			MailSender:     mailTrapConfig["MailSender"].(string),
			NameSender:     mailTrapConfig["NameSender"].(string),
			MailTrapUrl:    mailTrapConfig["MailTrapUrl"].(string),
			MailTrapAPIKey: mailTrapConfig["MailTrapAPIKey"].(string),
		},
		Logger: config.Logger,
	}, nil
}

func (p *MailTrapProvider) SendMail(ctx context.Context, email *Email) error {
	traceId := logger.GetTraceId(ctx)
	start := time.Now()
	email.From = Address{
		Email: p.config.MailSender,
		Name:  p.config.NameSender,
	}
	payload, err := json.Marshal(email)
	if err != nil {
		return utils.WrapError("Fail to marshal email", utils.ErrCodeInternal, err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", p.config.MailTrapUrl, bytes.NewReader(payload))

	if err != nil {
		return utils.WrapError("Fail to create request", utils.ErrCodeInternal, err)
	}

	req.Header.Add("Authorization", "Bearer "+p.config.MailTrapAPIKey)
	req.Header.Add("Content-Type", "application/json")

	res, err := p.client.Do(req)
	if err != nil {
		p.Logger.Error().Str("trace_id", traceId).
			Dur("Duration", time.Since(start)).
			Str("Operation", "SendMail").
			Err(err).
			Msg("Fail to send mail")
		return utils.WrapError("Fail to send request", utils.ErrCodeInternal, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		p.Logger.Error().Str("trace_id", traceId).
			Dur("Duration", time.Since(start)).
			Int("StatusCode", res.StatusCode).
			Str("Response", string(body)).
			Str("Operation", "SendMail").
			Err(err).
			Msg("Unexpected status code")

		return utils.NewError("Unepected status code", utils.ErrCodeInternal)
	}
	return nil
}
