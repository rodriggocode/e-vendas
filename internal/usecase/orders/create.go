package orders

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/orders"
)

// CreateOrder valida o formato, resolve a forma de recebimento por item
// (item > pedido > erro), junta itens repetidos de mesmo
// produto+cor+tamanho+forma e manda o recálculo para a transação do
// repositório. O fulfillment_type GERAL do pedido é derivado no
// repositório ('delivery' se algum item é entrega) — aqui ele so serve
// de padrão para os itens que nao trazem o proprio.
func (uc *OrderUseCase) CreateOrder(ctx context.Context, storeID string, userID int, in CreateInput) (*orders.Order, error) {
	fulfillment := strings.TrimSpace(in.FulfillmentType)
	if fulfillment != "" && fulfillment != "pickup" && fulfillment != "delivery" {
		return nil, invalid("fulfillment_type deve ser pickup ou delivery")
	}
	payment := strings.TrimSpace(in.PaymentMethod)
	if payment != "pix" && payment != "cash" && payment != "credit_card" && payment != "debit_card" && payment != "card_on_delivery" {
		return nil, invalid("payment_method invalido")
	}
	// Resolve o fulfillment efetivo de cada item antes de validar/mesclar.
	items := make([]CreateItemInput, len(in.Items))
	copy(items, in.Items)
	anyDelivery := false
	for i := range items {
		eff := strings.TrimSpace(items[i].FulfillmentType)
		if eff == "" {
			eff = fulfillment
		}
		if eff != "pickup" && eff != "delivery" {
			return nil, invalid("item sem forma de recebimento valida (entrega ou retirada)")
		}
		items[i].FulfillmentType = eff
		items[i].Color = strings.TrimSpace(items[i].Color)
		items[i].Size = strings.TrimSpace(items[i].Size)
		if eff == "delivery" {
			anyDelivery = true
		}
	}
	addr := strings.TrimSpace(string(in.ShippingAddress))
	if anyDelivery {
		if addr == "" || !json.Valid(in.ShippingAddress) || addr[0] != '{' {
			return nil, invalid("endereco de entrega obrigatorio")
		}
	}
	if in.ChangeForCents != nil && *in.ChangeForCents < 0 {
		return nil, invalid("troco para valor invalido")
	}
	if len(in.Notes) > 1000 {
		return nil, invalid("observacao deve ter no maximo 1000 caracteres")
	}
	if len(in.CustomerName) > 255 || len(in.CustomerPhone) > 30 {
		return nil, invalid("cadastro excede o tamanho permitido")
	}
	if len(items) == 0 || len(items) > 50 {
		return nil, invalid("pedido deve ter entre 1 e 50 itens")
	}
	for _, item := range items {
		if strings.TrimSpace(item.ProductID) == "" {
			return nil, invalid("item sem produto")
		}
		if item.Quantity < 1 || item.Quantity > 99 {
			return nil, invalid("quantidade do item deve estar entre 1 e 99")
		}
		if len(item.Color) > 255 || len(item.Size) > 32 {
			return nil, invalid("variacao do item excede o permitido")
		}
		for _, ex := range item.Extras {
			if strings.TrimSpace(ex.ProductExtraID) == "" {
				return nil, invalid("adicional sem identificar")
			}
			if ex.Quantity < 1 || ex.Quantity > 99 {
				return nil, invalid("quantidade do adicional deve estar entre 1 e 99")
			}
		}
	}

	merged := mergeItems(items)
	for _, item := range merged {
		if item.Quantity > 99 {
			return nil, invalid("quantidade do item deve estar entre 1 e 99")
		}
	}

	derived := "pickup"
	if anyDelivery {
		derived = "delivery"
	}
	order := &orders.Order{
		FulfillmentType: derived,
		PaymentMethod:   payment,
		ShippingAddress: in.ShippingAddress,
		ChangeForCents:  in.ChangeForCents,
		Notes:           strings.TrimSpace(in.Notes),
		CustomerName:    strings.TrimSpace(in.CustomerName),
		CustomerPhone:   strings.TrimSpace(in.CustomerPhone),
		Items:           merged,
	}
	// Código curto (#7K2V) pode colidir raramente com outro pedido; a
	// constraint UNIQUE devolve ErrConflict e a gente sorteia de novo.
	var err error
	for tentativa := 0; tentativa < 5; tentativa++ {
		tracking, terr := newTrackingCode()
		if terr != nil {
			return nil, terr
		}
		order.TrackingCode = tracking

		err = uc.repo.CreateOrder(ctx, storeID, userID, order)
		if err == nil {
			return order, nil
		}
		if !errors.Is(err, domain.ErrConflict) {
			return nil, err
		}
	}
	return nil, err
}

// mergeItems soma quantidades do mesmo produto+cor+tamanho+forma de
// recebimento (a unicidade em order_items espelha a mesma chave,
// migration 000024), preservando a ordem de aparecimento.
func mergeItems(items []CreateItemInput) []orders.OrderItem {
	sequence := make([]string, 0, len(items))
	byKey := map[string]*orders.OrderItem{}

	for _, in := range items {
		pid := strings.TrimSpace(in.ProductID)
		key := pid + "\x00" + strings.ToLower(strings.TrimSpace(in.Color)) +
			"\x00" + strings.ToLower(strings.TrimSpace(in.Size)) +
			"\x00" + strings.TrimSpace(in.FulfillmentType)
		item, ok := byKey[key]
		if !ok {
			item = &orders.OrderItem{
				ProductID:       pid,
				Notes:           strings.TrimSpace(in.Notes),
				Color:           strings.TrimSpace(in.Color),
				Size:            strings.TrimSpace(in.Size),
				FulfillmentType: strings.TrimSpace(in.FulfillmentType),
			}
			byKey[key] = item
			sequence = append(sequence, key)
		}
		item.Quantity += in.Quantity
		if item.Notes == "" {
			item.Notes = strings.TrimSpace(in.Notes)
		}
		for _, ex := range in.Extras {
			eid := strings.TrimSpace(ex.ProductExtraID)
			found := -1
			for i := range item.Extras {
				if item.Extras[i].ProductExtraID == eid {
					found = i
				}
			}
			if found == -1 {
				item.Extras = append(item.Extras, orders.OrderItemExtra{ProductExtraID: eid, Quantity: ex.Quantity})
			} else {
				item.Extras[found].Quantity += ex.Quantity
			}
		}
	}

	out := make([]orders.OrderItem, 0, len(sequence))
	for _, key := range sequence {
		out = append(out, *byKey[key])
	}
	return out
}
