package postgres

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"e-vendas/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
)

// capturarLogTroca captura o slog.Default() durante o teste (DEV-54).
func capturarLogTroca(t *testing.T) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })

	return &buf
}

func garantirSemVazamento(t *testing.T, contexto, texto string, proibidos []string) {
	t.Helper()
	for _, segredo := range proibidos {
		if strings.Contains(texto, segredo) {
			t.Errorf("%s vazou %q: %s", contexto, segredo, texto)
		}
	}
}

// DEV-54: um PgError pode trazer os valores da linha violada em
// Message/Detail/Hint (ex.: linha completa com password_hash num CHECK).
// Nem o erro retornado nem o log podem conter esses valores — o log guarda
// apenas op, tipo e SQLSTATE.
func TestErroDB_NaoExpoeParametrosDoPgError(t *testing.T) {
	logBuf := capturarLogTroca(t)

	hashSentinela := "$2a$10$hash-sentinel-nao-deve-vazar-dev54"
	emailSentinela := "segredo.dev54@example.com"
	telefoneSentinela := "11999990000"
	nomeSentinela := "Nome Segredo Dev54"

	pgErr := &pgconn.PgError{
		Severity: "ERROR",
		Code:     "23514",
		Message:  "violação de constraint com " + hashSentinela,
		Detail: "Failing row contains (1, " + nomeSentinela + ", " + emailSentinela +
			", " + telefoneSentinela + ", " + hashSentinela + ").",
		Hint:          "hint com " + emailSentinela,
		InternalQuery: "INSERT INTO users(name, email, phone, password_hash) VALUES ($1, $2, $3, $4)",
	}

	got := erroDB(context.Background(), "users.create", pgErr)

	if !errors.Is(got, domain.ErrDB) {
		t.Fatalf("erro = %v, esperado domain.ErrDB", got)
	}
	if errors.Is(got, pgErr) {
		t.Fatal("erro retornado encadeia o erro original do pgx (cadeia %w)")
	}

	proibidos := []string{
		hashSentinela, emailSentinela, telefoneSentinela, nomeSentinela,
		"INSERT INTO", "Failing row", "violação de constraint",
	}
	garantirSemVazamento(t, "erro retornado", got.Error(), append(proibidos, "23514"))
	garantirSemVazamento(t, "log", logBuf.String(), proibidos)

	if !strings.Contains(logBuf.String(), "users.create") {
		t.Errorf("log deveria conter a operação: %s", logBuf.String())
	}
	if !strings.Contains(logBuf.String(), "23514") {
		t.Errorf("log filtrado deveria conter o SQLSTATE: %s", logBuf.String())
	}
}

// DEV-54: erro genérico do driver com valores na mensagem também não vaza.
func TestErroDB_NaoExpoeMensagemGenerica(t *testing.T) {
	logBuf := capturarLogTroca(t)

	hashSentinela := "hash-sentinel-generico-dev54"
	errOriginal := fmt.Errorf("falha ao gravar %s para segredo.dev54@example.com", hashSentinela)

	got := erroDB(context.Background(), "users.login", errOriginal)

	if !errors.Is(got, domain.ErrDB) {
		t.Fatalf("erro = %v, esperado domain.ErrDB", got)
	}
	if errors.Is(got, errOriginal) {
		t.Fatal("erro retornado encadeia o erro original")
	}

	proibidos := []string{hashSentinela, "segredo.dev54@example.com", "falha ao gravar"}
	garantirSemVazamento(t, "erro retornado", got.Error(), proibidos)
	garantirSemVazamento(t, "log", logBuf.String(), proibidos)
}

// Cancelamento de context é sentinela segura (mensagem não contém
// parâmetros): é preservada para o chamador, sem a mensagem original.
func TestErroDB_PreservaCancelamentoSemMensagemOriginal(t *testing.T) {
	logBuf := capturarLogTroca(t)

	hashSentinela := "hash-sentinel-contexto-dev54"
	errOriginal := fmt.Errorf("query com %s: %w", hashSentinela, context.Canceled)

	got := erroDB(context.Background(), "users.create", errOriginal)

	if !errors.Is(got, context.Canceled) {
		t.Fatalf("erro = %v, esperado context.Canceled", got)
	}
	if errors.Is(got, domain.ErrDB) {
		t.Fatal("cancelamento não deveria virar ErrDB")
	}

	garantirSemVazamento(t, "erro retornado", got.Error(), []string{hashSentinela})
	garantirSemVazamento(t, "log", logBuf.String(), []string{hashSentinela})
}
