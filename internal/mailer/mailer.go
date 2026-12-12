package mailer

import (
	"context"
	"errors"
	"fmt"
	"html"
)

// Mailer abstrai o provedor de e-mail transacional: o usecase depende
// desta interface, nunca do SDK concreto.
type Mailer interface {
	SendPasswordReset(ctx context.Context, to, resetLink string) error
}

var ErrNotConfigured = errors.New("provedor de e-mail nao configurado")

type ResendMailer struct {
	apiKey string
	from   string
	client resendClient
}

func NewResendMailer(apiKey, from string) *ResendMailer {
	if from == "" {
		from = "onboarding@resend.dev"
	}
	return &ResendMailer{apiKey: apiKey, from: from, client: newResendClient(apiKey)}
}

func (m *ResendMailer) SendPasswordReset(ctx context.Context, to, resetLink string) error {
	if m.apiKey == "" {
		return ErrNotConfigured
	}
	escapedLink := html.EscapeString(resetLink)
	params := &sendEmailRequest{
		From:    m.from,
		To:      []string{to},
		Subject: "Redefinir sua senha",
		Html: "<p>Você pediu para redefinir a senha da sua conta.</p>" +
			"<p><a href=\"" + escapedLink + "\">Criar nova senha</a></p>" +
			"<p>Este link vale por 1 hora e é de uso único. Se você não pediu isso, ignore este e-mail.</p>",
		Text: "Você pediu para redefinir a senha da sua conta.\n" +
			"Crie uma nova senha pelo link (vale por 1 hora, uso único):\n" + resetLink + "\n" +
			"Se você não pediu isso, ignore este e-mail.\n",
	}
	if err := m.client.SendWithContext(ctx, params); err != nil {
		return fmt.Errorf("enviar e-mail pelo Resend: %w", err)
	}
	return nil
}
