package orders

import "testing"

// canonicalVariation: caixa/espacos nao importam; inexistente volta "".
func TestCanonicalVariation(t *testing.T) {
	list := []string{"Preta", "Vermelha"}
	if got := canonicalVariation(list, " vermelha "); got != "Vermelha" {
		t.Fatalf("esperado canonical Vermelha, veio %q", got)
	}
	if got := canonicalVariation(list, "Azul"); got != "" {
		t.Fatalf("cor inexistente deveria voltar vazio, veio %q", got)
	}
}
