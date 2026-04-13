package config

import (
	"fmt"
	"user_management_api/internal/utils"
)

type Config struct {
	ServerAddress      string
	DB                 DatabaseConfig
	MailProviderType   string
	MailProviderConfig map[string]any
}
type DatabaseConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	DBName   string
	SSLMode  string
}

func NewConfig() *Config {
	mailProviderConfig := make(map[string]any)
	mailProviderType := utils.GetEnv("MAIL_PROVIDER_TYPE", "mailtrap")
	switch mailProviderType {
	case "mailtrap":
		mailTrapConfig := map[string]any{
			"MailSender":     utils.GetEnv("MAILTRAP_MAIL_SENDER", ""),
			"NameSender":     utils.GetEnv("MAILTRAP_NAME_SENDER", ""),
			"MailTrapUrl":    utils.GetEnv("MAILTRAP_URL", ""),
			"MailTrapAPIKey": utils.GetEnv("MAILTRAP_API_KEY", "0963d072e928dade0413d7c2c2db1662"),
		}
		mailProviderConfig["mailtrap"] = mailTrapConfig
	case "gmail":
		gmailConfig := map[string]any{
			"SMTPHost":     utils.GetEnv("SMTP_HOST", ""),
			"SMTPPort":     utils.GetEnv("SMTP_PORT", ""),
			"SMTPPassword": utils.GetEnv("SMTP_PASSWORD", ""),
			"SMTPUserName": utils.GetEnv("SMTP_USERNAME", ""),
			"NameSender":   utils.GetEnv("NAME_SENDER", ""),
		}
		mailProviderConfig["gmail"] = gmailConfig
	}
	return &Config{
		ServerAddress: fmt.Sprintf(":%s", utils.GetEnv("SEVER_PORT", "8080")),
		DB: DatabaseConfig{
			Host:     utils.GetEnv("DB_HOST", "localhost"),
			Port:     utils.GetEnv("DB_PORT", "5432"),
			Username: utils.GetEnv("DB_USERNAME", "postgres"),
			Password: utils.GetEnv("DB_PASSWORD", "postgres"),
			DBName:   utils.GetEnv("DB_NAME", "postgres"),
			SSLMode:  utils.GetEnv("DB_SSLMODE", "disable"),
		},
		MailProviderType:   mailProviderType,
		MailProviderConfig: mailProviderConfig,
	}
}

func (c *Config) DNS() string {
	return fmt.Sprintf("host=%s port=%s, user=%s password=%s dbname=%s sslmode=%s", c.DB.Host, c.DB.Port, c.DB.Username, c.DB.Password, c.DB.DBName, c.DB.SSLMode)
}
