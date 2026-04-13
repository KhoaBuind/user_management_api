package mail

import (
	"fmt"
	"user_management_api/internal/utils"
)

type ProviderType string

const (
	ProviderMailTrap ProviderType = "mailtrap"
	ProviderGmail    ProviderType = "gmail"
)

type ProviderFactory interface {
	CreateProvider(config *MailConfig) (EmailServiceProvider, error)
}

type MailTrapProviderFactory struct{}
type MailGmailProviderFactory struct{}

func (f *MailTrapProviderFactory) CreateProvider(config *MailConfig) (EmailServiceProvider, error) {
	return NewMailTrapProvider(config)
}

func (f *MailGmailProviderFactory) CreateProvider(config *MailConfig) (EmailServiceProvider, error) {
	return NewMailGmailProvider(config)
}

func NewProviderFactory(providerType ProviderType) (ProviderFactory, error) {
	switch providerType {
	case ProviderMailTrap:
		return &MailTrapProviderFactory{}, nil
	case ProviderGmail:
		return &MailGmailProviderFactory{}, nil
	default:
		return nil, utils.NewError(fmt.Sprintf("Unsupported provider type  %s", utils.ErrorCode(providerType)), "Invalid mailtrap provider type")
	}
}
