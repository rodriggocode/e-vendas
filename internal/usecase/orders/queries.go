package orders

import (
	"context"
	"strings"

	"e-vendas/internal/domain/orders"
)

// ListMyOrders é o histórico de compras da conta (todas as lojas);
// active filtra só os em andamento (botao "Acompanhar pedido").
func (uc *OrderUseCase) ListMyOrders(ctx context.Context, userID, page, perPage int, active bool) ([]orders.Order, int, int, int, error) {
	page, perPage = normalizePage(page, perPage)
	items, total, err := uc.repo.ListOrdersByUser(ctx, userID, page, perPage, active)
	return items, total, page, perPage, err
}

// GetMyOrder é o acompanhamento: detalhe + timeline, só do dono.
func (uc *OrderUseCase) GetMyOrder(ctx context.Context, userID int, orderID string) (*orders.Order, error) {
	if strings.TrimSpace(orderID) == "" {
		return nil, invalid("pedido invalido")
	}
	return uc.repo.GetOrderByUser(ctx, userID, orderID)
}

// ListOrdersBySeller é o histórico de pedidos de um vendedor (user_id)
// na loja, com itens e timeline. Usado pelo fluxo de caixa por
// funcionário/vendedor.
func (uc *OrderUseCase) ListOrdersBySeller(ctx context.Context, storeID string, sellerID int) ([]orders.Order, error) {
	list, err := uc.repo.ListOrdersBySeller(ctx, storeID, sellerID)
	if err != nil {
		return nil, err
	}
	out := make([]orders.Order, 0, len(list))
	for _, o := range list {
		out = append(out, *o)
	}
	return out, nil
}

// ListStoreOrders é o painel do lojista.
func (uc *OrderUseCase) ListStoreOrders(ctx context.Context, storeID, status string, page, perPage int) ([]orders.Order, int, int, int, error) {
	status = strings.TrimSpace(status)
	if status != "" && !validStatuses[status] {
		return nil, 0, page, perPage, invalid("status invalido")
	}
	page, perPage = normalizePage(page, perPage)
	items, total, err := uc.repo.ListOrdersByStore(ctx, storeID, status, page, perPage)
	return items, total, page, perPage, err
}

// GetStoreOrder é o detalhe no painel do lojista.
func (uc *OrderUseCase) GetStoreOrder(ctx context.Context, storeID, orderID string) (*orders.Order, error) {
	if strings.TrimSpace(orderID) == "" {
		return nil, invalid("pedido invalido")
	}
	return uc.repo.GetOrderByStore(ctx, storeID, orderID)
}

// ConfirmPixPayment confirma manualmente o recebimento de um Pix
// estático no painel da loja. A regra de estado fica no repositório.
func (uc *OrderUseCase) ConfirmPixPayment(ctx context.Context, storeID, orderID string, changedByUserID int) (*orders.Order, error) {
	if strings.TrimSpace(storeID) == "" || strings.TrimSpace(orderID) == "" {
		return nil, invalid("pedido invalido")
	}
	return uc.repo.MarkPixPaymentPaid(ctx, storeID, orderID, changedByUserID)
}

// UpdateStatus avança o status (painel). A transição válida é conferida
// na transação do repositório, junto do histórico e dos avisos.
func (uc *OrderUseCase) UpdateStatus(ctx context.Context, storeID, orderID string, changedByUserID int, toStatus, note string) (*orders.Order, error) {
	toStatus = strings.TrimSpace(toStatus)
	if !validStatuses[toStatus] || toStatus == orders.StatusPending {
		return nil, invalid("status invalido")
	}
	if len(note) > 500 {
		return nil, invalid("observacao deve ter no maximo 500 caracteres")
	}
	return uc.repo.UpdateOrderStatus(ctx, storeID, orderID, changedByUserID, toStatus, strings.TrimSpace(note))
}
