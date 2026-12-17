package mailer

import (
	"context"
	"errors"
	"fmt"
	"html"
	"time"
)

// Mailer abstrai o provedor de e-mail transacional: o usecase depende
// desta interface, nunca do SDK concreto.
type Mailer interface {
	SendPasswordReset(ctx context.Context, to, resetLink string) error
	SendOrderStatus(ctx context.Context, to, storeName string, orderNumber int64, trackingCode, status string) error
	SendBillingReminder(ctx context.Context, to, storeName, kind string, dueDate time.Time, amountCents, paidCents int64) error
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

// Rotulos dos status do pedido nos avisos ao cliente.
var orderStatusLabels = map[string]string{
	"pending":          "recebido",
	"confirmed":        "confirmado",
	"out_for_delivery": "saiu para entrega",
	"delivered":        "entregue",
	"cancelled":        "cancelado",
}

// SendOrderStatus avisa o cliente da mudança de status do pedido.
// Usado pelo worker da fila order_notifications (canal e-mail).
func (m *ResendMailer) SendOrderStatus(ctx context.Context, to, storeName string, orderNumber int64, trackingCode, status string) error {
	if m.apiKey == "" {
		return ErrNotConfigured
	}
	label := orderStatusLabels[status]
	if label == "" {
		label = status
	}
	// O "nome do pedido" para o cliente é o código curto (#7K2V), o mesmo
	// que aparece na tela de acompanhamento.
	nomePedido := trackingCode
	if len(nomePedido) > 0 && nomePedido[0] != '#' {
		nomePedido = "#" + nomePedido
	}
	subject := fmt.Sprintf("Seu pedido %s — %s — %s", nomePedido, label, storeName)
	body := fmt.Sprintf("Seu pedido %s na %s foi %s.\n", nomePedido, storeName, label)
	params := &sendEmailRequest{
		From:    m.from,
		To:      []string{to},
		Subject: subject,
		Html: "<p>Seu pedido <strong>" + html.EscapeString(nomePedido) + "</strong> na " +
			html.EscapeString(storeName) + " foi <strong>" + html.EscapeString(label) + "</strong>.</p>",
		Text: body,
	}
	if err := m.client.SendWithContext(ctx, params); err != nil {
		return fmt.Errorf("enviar aviso de pedido pelo Resend: %w", err)
	}
	return nil
}

// formatarReais formata centavos em "R$ 49,90" para os textos dos
// lembretes de cobranca (sem depender de locale no servidor).
func formatarReais(centavos int64) string {
	sinal := ""
	if centavos < 0 {
		sinal = "-"
		centavos = -centavos
	}
	return fmt.Sprintf("%sR$ %d,%02d", sinal, centavos/100, centavos%100)
}

// SendBillingReminder avisa o lojista da mensalidade da plataforma:
// due_soon = vence em poucos dias; overdue = prazo passou e a loja
// fica suspensa ate o pagamento em aberto ser regularizado.
func (m *ResendMailer) SendBillingReminder(ctx context.Context, to, storeName, kind string, dueDate time.Time, amountCents, paidCents int64) error {
	if m.apiKey == "" {
		return ErrNotConfigured
	}
	vence := dueDate.Format("02/01/2006")
	emAberto := amountCents - paidCents

	var subject, texto, htmlBody string
	nome := html.EscapeString(storeName)
	if kind == "overdue" {
		subject = fmt.Sprintf("Mensalidade vencida — %s", storeName)
		texto = fmt.Sprintf("Sua mensalidade da plataforma venceu dia %s.\nValor em aberto: %s.\nSua loja ficará suspensa até o pagamento ser regularizado.\nRegularize pelo meio de pagamento combinado com a plataforma.\n", vence, formatarReais(emAberto))
		htmlBody = "<p>Sua mensalidade da plataforma <strong>venceu dia " + vence + "</strong>.</p>" +
			"<p>Valor em aberto: <strong>" + formatarReais(emAberto) + "</strong>.</p>" +
			"<p>Sua loja " + nome + " ficará <strong>suspensa até o pagamento ser regularizado</strong>.</p>"
	} else {
		subject = fmt.Sprintf("Sua mensalidade vence dia %s — %s", vence, storeName)
		texto = fmt.Sprintf("Lembrete: sua mensalidade da plataforma vence dia %s.\nValor: %s%s.\n", vence, formatarReais(amountCents), extraPago(paidCents))
		htmlBody = "<p>Lembrete: sua mensalidade da plataforma <strong>vence dia " + vence + "</strong>.</p>" +
			"<p>Valor: <strong>" + formatarReais(amountCents) + "</strong>" + extraPagoHTML(paidCents) + ".</p>" +
			"<p>Regularize pelo meio de pagamento combinado com a plataforma para não ter a loja suspensa.</p>"
	}

	params := &sendEmailRequest{
		From:    m.from,
		To:      []string{to},
		Subject: subject,
		Html:    htmlBody,
		Text:    texto,
	}
	if err := m.client.SendWithContext(ctx, params); err != nil {
		return fmt.Errorf("enviar lembrete de cobranca pelo Resend: %w", err)
	}
	return nil
}

func extraPago(paidCents int64) string {
	if paidCents <= 0 {
		return ""
	}
	return fmt.Sprintf(" (ja recebido: %s)", formatarReais(paidCents))
}

func extraPagoHTML(paidCents int64) string {
	if paidCents <= 0 {
		return ""
	}
	return " (ja recebido: " + formatarReais(paidCents) + ")"
}
