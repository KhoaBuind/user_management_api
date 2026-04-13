package mail

import (
	"bytes"
	"context"
	"html/template"
	"time"
	"user_management_api/internal/config"
	"user_management_api/internal/utils"
	"user_management_api/pkg/logger"

	"github.com/rs/zerolog"
)

type Email struct {
	From     Address   `json:"from"`
	To       []Address `json:"to"`
	Subject  string    `json:"subject"`
	Body     string    `json:"text"`
	HTMLBody string    `json:"html,omitempty"`
	Category string    `json:"category"`
}

type Address struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

type MailService struct {
	config   *MailConfig
	provider EmailServiceProvider
	logger   *zerolog.Logger
}

type MailConfig struct {
	ProviderConfig map[string]any
	ProviderType   ProviderType
	MaxRetries     int
	timeout        time.Duration
	Logger         *zerolog.Logger
}

func NewMailService(cfg *config.Config, logger *zerolog.Logger, providerFactory ProviderFactory) (EmailServiceProvider, error) {
	configMail := &MailConfig{
		ProviderConfig: cfg.MailProviderConfig,
		ProviderType:   ProviderType(cfg.MailProviderType),
		MaxRetries:     3,
		timeout:        10 * time.Second,
		Logger:         logger,
	}

	provider, err := providerFactory.CreateProvider(configMail)
	if err != nil {
		return nil, utils.WrapError("Fail to create provider", utils.ErrCodeInternal, err)
	}

	return &MailService{
		config:   configMail,
		provider: provider,
		logger:   logger,
	}, nil

}

func (ms *MailService) SendMail(ctx context.Context, email *Email) error {
	traceId := logger.GetTraceId(ctx)
	start := time.Now()

	var lastErr error
	for attempt := 1; attempt <= ms.config.MaxRetries; attempt++ {
		startAttempt := time.Now()
		err := ms.provider.SendMail(ctx, email)
		if err == nil {
			ms.logger.Info().Str("trace_id", traceId).
				Dur("Duration", time.Since(startAttempt)).
				Interface("To", email.To).
				Interface("From", email.From).
				Interface("Subject", email.Subject).
				Interface("Category", email.Category).
				Str("Operation", "SendMail").
				Msg("Email sent successfully")
			return nil
		}
		lastErr = err
		ms.logger.Warn().Str("trace_id", traceId).
			Dur("Duration", time.Since(startAttempt)).
			Str("Operation", "SendMail").
			Int("Attempt", attempt).
			Err(err).
			Msg("Failed to send email")

		time.Sleep(time.Duration(attempt) * time.Second)
	}
	ms.logger.Error().Str("trace_id", traceId).
		Dur("Duration", time.Since(start)).
		Err(lastErr).
		Int("Attempt", ms.config.MaxRetries).
		Str("Operation", "SendMail").
		Msg("Fail to send after retries")
	return utils.WrapError("Fail to send after retries", utils.ErrCodeInternal, lastErr)
}

func RenderTemplate(nameTemplate string, dataTemplate map[string]interface{}) (string, error) {
	htmlTemplate := new(bytes.Buffer)
	t, err := template.New(nameTemplate).ParseFiles("templates-email/" + nameTemplate)
	if err != nil {
		return "", err
	}
	if err = t.Execute(htmlTemplate, dataTemplate); err != nil {
		return "", err
	}
	return htmlTemplate.String(), nil
}
