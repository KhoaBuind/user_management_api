package mail

import "context"

type EmailServiceProvider interface {
	SendMail(ctx context.Context, email *Email) error
}
