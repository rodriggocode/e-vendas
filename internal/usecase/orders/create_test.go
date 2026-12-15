package orders

import "testing"

// Mesmo produto em cores/formas diferentes NAO funde; identico funde.
func TestMergeItemsSeparaVariacoes(t *testing.T) {
	items := []CreateItemInput{
		{ProductID: "p1", Quantity: 1, Color: "Preta", Size: "M", FulfillmentType: "delivery"},
		{ProductID: "p1", Quantity: 2, Color: "preta", Size: "m", FulfillmentType: "delivery"},
		{ProductID: "p1", Quantity: 1, Color: "Vermelha", Size: "M", FulfillmentType: "delivery"},
		{ProductID: "p1", Quantity: 1, Color: "Preta", Size: "M", FulfillmentType: "pickup"},
		{ProductID: "p2", Quantity: 3, FulfillmentType: "delivery"},
	}
	out := mergeItems(items)
	if len(out) != 4 {
		t.Fatalf("esperado 4 itens mesclados, veio %d: %+v", len(out), out)
	}
	if out[0].Quantity != 3 {
		t.Fatalf("primeiro item (mesma variacao) deveria somar 3, veio %d", out[0].Quantity)
	}
	if out[1].Color != "Vermelha" || out[2].FulfillmentType != "pickup" {
		t.Fatalf("ordem/variacao errada: %+v", out)
	}
}
