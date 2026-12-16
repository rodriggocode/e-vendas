package products

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"e-vendas/internal/domain"
)

// MaxProductImageBytes limita a foto de produto enviada pelo lojista
// (o front comprime para ~800px; 5 MB e folga para foto direto da
// galeria sem comprimir).
const MaxProductImageBytes = 5 << 20

var extPorTipo = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// SaveProductImage grava a foto do produto em
// {uploadDir}/{store_id}/{aleatorio}.{ext} e devolve a URL RELATIVA
// ("/uploads/{store_id}/{arquivo}") para entrar em images[] do
// produto. O tipo e detectado pelo CONTEUDO (nao pelo nome nem pelo
// cabecalho): so JPEG/PNG/WebP passam, e o nome do arquivo e sempre
// aleatorio — nada do que o cliente mandou vira caminho no disco.
// O papel (owner) e conferido no handler via RequireStoreMember.
func (uc *ProductUseCase) SaveProductImage(ctx context.Context, userID int, storeID string, content []byte) (string, error) {
	if len(content) == 0 {
		return "", &domain.ValidationError{Message: "arquivo de imagem vazio"}
	}
	if len(content) > MaxProductImageBytes {
		return "", &domain.ValidationError{Message: "imagem maior que 5 MB"}
	}

	ext, ok := extPorTipo[http.DetectContentType(content)]
	if !ok {
		return "", &domain.ValidationError{Message: "formato nao suportado: envie JPEG, PNG ou WebP"}
	}

	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("gerando nome do arquivo: %w", err)
	}
	filename := hex.EncodeToString(raw) + ext

	dir := filepath.Join(uc.uploadDir, storeID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("criando pasta de upload: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, filename), content, 0o644); err != nil {
		return "", fmt.Errorf("gravando imagem: %w", err)
	}

	slog.InfoContext(ctx, "auditoria: foto de produto enviada",
		"op", "products.upload_image", "user_id", userID, "store_id", storeID, "arquivo", filename)
	return "/uploads/" + storeID + "/" + filename, nil
}
