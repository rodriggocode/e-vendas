package stores

import "testing"

// Vetores conferidos com implementacao independente do CRC16/BR Code:
// chave aleatoria com valor, e chave de e-mail sem valor (reutilizavel).
func TestBuildPixBRCodeComValor(t *testing.T) {
	amount := int64(1000)
	got, err := BuildPixBRCode("123e4567-e89b-12d3-a456-426614174000", "Fulano de Tal", "Brasília", &amount)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	want := "00020101021126580014br.gov.bcb.pix0136123e4567-e89b-12d3-a456-426614174000520400005303986540510.005802BR5913FULANO DE TAL6008BRASILIA62070103***63045408"
	if got != want {
		t.Fatalf("\n got: %s\nwant: %s", got, want)
	}
}

func TestBuildPixBRCodeSemValor(t *testing.T) {
	got, err := BuildPixBRCode("loja@exemplo.com", "Lanches da Rita", "São Luís", nil)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	want := "00020101021126380014br.gov.bcb.pix0116loja@exemplo.com5204000053039865802BR5915LANCHES DA RITA6008SAO LUIS62070103***63048B50"
	if got != want {
		t.Fatalf("\n got: %s\nwant: %s", got, want)
	}
}

func TestBuildPixBRCodeErros(t *testing.T) {
	if _, err := BuildPixBRCode("", "Loja", "São Luís", nil); err == nil {
		t.Fatal("chave vazia deveria dar erro")
	}
	zero := int64(0)
	if _, err := BuildPixBRCode("loja@exemplo.com", "Loja", "São Luís", &zero); err == nil {
		t.Fatal("valor zero deveria dar erro")
	}
}
