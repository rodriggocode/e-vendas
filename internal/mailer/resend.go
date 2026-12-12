package mailer

import (
	"context"

	resend "github.com/resend/resend-go/v4"
)

type sendEmailRequest struct {
	From    string
	To      []string
	Subject string
	Html    string
	Text    string
}

type resendClient interface {
	SendWithContext(ctx context.Context, params *sendEmailRequest) error
}

type resendSDKClient struct {
	client *resend.Client
}

func newResendClient(apiKey string) resendClient {
	return &resendSDKClient{client: resend.NewClient(apiKey)}
}

func (c *resendSDKClient) SendWithContext(ctx context.Context, params *sendEmailRequest) error {
	_, err := c.client.Emails.SendWithContext(ctx, &resend.SendEmailRequest{
		From:    params.From,
		To:      params.To,
		Subject: params.Subject,
		Html:    params.Html,
		Text:    params.Text,
	})
	return err
}
