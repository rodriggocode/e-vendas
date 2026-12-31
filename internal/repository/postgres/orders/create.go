package orders

import (
	"context"
	"errors"
	"strings"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/orders"
	"e-vendas/internal/repository/postgres"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// canonicalVariation devolve o nome/valor como cadastrado pelo lojista
// (comparacao sem caixa/espacos) ou "" se nao existir na lista.
func canonicalVariation(list []string, want string) string {
	want = strings.TrimSpace(want)
	for _, v := range list {
		if strings.EqualFold(strings.TrimSpace(v), want) {
			return v
		}
	}
	return ""
}

// CreateOrder é a criação do pedido (DEV-39) numa transação só:
// confere loja/produtos/adicionais ativos, recalcula tudo pelo banco
// (nunca confia no total da tela), baixa estoque controlado, grava o
// snapshot de itens/extras, o histórico inicial e os avisos (outbox).
func (repo *OrderRepository) CreateOrder(ctx context.Context, storeID string, userID int, order *orders.Order) error {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return postgres.ErroDB(ctx, "orders.create.begin", err)
	}
	defer tx.Rollback(ctx)

	// Loja: entrega/retirada, frete, pedido mínimo e pagamentos aceitos.
	var acceptsPickup, acceptsDelivery, paused bool
	var deliveryFee, minOrder int64
	var acceptedMethods []string
	err = tx.QueryRow(ctx, `
		SELECT accepts_pickup, accepts_delivery, delivery_fee_cents, COALESCE(min_order_cents, 0), paused,
			COALESCE(accepted_payment_methods, '{}')
		FROM stores WHERE id = $1::uuid`, storeID).
		Scan(&acceptsPickup, &acceptsDelivery, &deliveryFee, &minOrder, &paused, &acceptedMethods)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return mapOrderErr(ctx, "orders.create.store", err)
	}
	if paused {
		return validation("loja temporariamente fechada")
	}
	// Forma de recebimento e POR ITEM (000024): a loja precisa aceitar
	// cada forma presente nos itens; a geral do pedido e derivada abaixo.
	hasDelivery, hasPickup := false, false
	for _, item := range order.Items {
		switch item.FulfillmentType {
		case "delivery":
			hasDelivery = true
		case "pickup":
			hasPickup = true
		default:
			return validation("item sem forma de recebimento valida (entrega ou retirada)")
		}
	}
	if hasDelivery && !acceptsDelivery {
		return validation("loja nao aceita entrega")
	}
	if hasPickup && !acceptsPickup {
		return validation("loja nao aceita retirada")
	}
	order.FulfillmentType = "pickup"
	if hasDelivery {
		order.FulfillmentType = "delivery"
	}
	if len(acceptedMethods) > 0 {
		ok := false
		for _, m := range acceptedMethods {
			if m == order.PaymentMethod {
				ok = true
			}
		}
		if !ok {
			return validation("forma de pagamento nao aceita pela loja")
		}
	}

	// Cliente da loja vinculado à conta logada (único por loja+usuário).
	var userName, userEmail, userPhone string
	err = tx.QueryRow(ctx, `SELECT name, COALESCE(email, ''), COALESCE(phone, '') FROM users WHERE id = $1`, userID).
		Scan(&userName, &userEmail, &userPhone)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return mapOrderErr(ctx, "orders.create.user", err)
	}
	customerName := order.CustomerName
	if customerName == "" {
		customerName = userName
	}
	customerPhone := order.CustomerPhone
	if customerPhone == "" {
		customerPhone = userPhone
	}

	// Resolve o cliente da loja em etapas, para nao colidir com os
	// indices parciais de customers (store_id, user_id),
	// (store_id, lower(email)) e (store_id, phone):
	// 1) linha ja vinculada a esta conta de login (user_id);
	// 2) linha ja cadastrada na loja com o mesmo e-mail ou telefone
	//    (ex.: duas contas com o mesmo telefone);
	// 3) criar com ON CONFLICT DO NOTHING e reler o cliente vencedor.
	// A sincronização do cliente vinculado é best-effort: se o e-mail/telefone
	// atual já pertence a outro cadastro da loja, sincronizar só o nome não
	// pode derrubar a criação do pedido (era o 409 persistente).
	var customerID string
	vinculadoAoUsuario := false
	if userID > 0 {
		var umID string
		err = tx.QueryRow(ctx, `
			SELECT id FROM customers WHERE store_id = $1 AND user_id = $2`, storeID, userID).
			Scan(&umID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return mapOrderErr(ctx, "orders.create.customer", err)
		}
		if err == nil {
			customerID = umID
			vinculadoAoUsuario = true
		}
	}
	if customerID == "" {
		var umID string
		err = tx.QueryRow(ctx, `
			SELECT id FROM customers
			WHERE store_id = $1 AND (lower(email) = lower($2) OR phone = $3)`,
			storeID, userEmail, userPhone).Scan(&umID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return mapOrderErr(ctx, "orders.create.customer", err)
		}
		if err == nil {
			customerID = umID
		}
	}
	if customerID == "" {
		err = tx.QueryRow(ctx, `
			INSERT INTO customers (store_id, user_id, name, email, phone)
			VALUES ($1::uuid, $2, $3, NULLIF($4, ''), NULLIF($5, ''))
			ON CONFLICT DO NOTHING
			RETURNING id`, storeID, userID, customerName, userEmail, customerPhone).Scan(&customerID)
		if errors.Is(err, pgx.ErrNoRows) {
			// Corrida ou cadastro equivalente: relê por usuário/e-mail/telefone
			// em vez de propagar um 23505 de qualquer índice único.
			err = tx.QueryRow(ctx, `
				SELECT id FROM customers
				WHERE store_id = $1 AND (
					user_id = $6
					OR ($4 <> '' AND lower(email) = lower($4))
					OR ($5 <> '' AND phone = $5)
				)
				ORDER BY (user_id = $6) DESC, (lower(email) = lower($4)) DESC
				LIMIT 1`, storeID, customerName, customerPhone, userEmail, userPhone, userID).Scan(&customerID)
		}
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrConflict
			}
			return mapOrderErr(ctx, "orders.create.customer", err)
		}
	} else if vinculadoAoUsuario {
		// Sincroniza a conta logada na linha vinculada, mas sem deixar um
		// e-mail/telefone já usado por outro cliente da loja virar 409.
		// O SAVEPOINT permite recuperar a transação após o 23505 e seguir
		// apenas com o nome.
		if _, err = tx.Exec(ctx, `SAVEPOINT customer_sync`); err != nil {
			return mapOrderErr(ctx, "orders.create.customer_sync.begin", err)
		}
		_, syncErr := tx.Exec(ctx, `
			UPDATE customers SET name = $2, email = NULLIF($3, ''), phone = NULLIF($4, '')
			WHERE id = $1`, customerID, customerName, userEmail, customerPhone)
		if syncErr != nil {
			if _, rollbackErr := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT customer_sync`); rollbackErr != nil {
				return mapOrderErr(ctx, "orders.create.customer_sync.rollback", rollbackErr)
			}
			if _, err = tx.Exec(ctx, `UPDATE customers SET name = $2 WHERE id = $1`, customerID, customerName); err != nil {
				return mapOrderErr(ctx, "orders.create.customer_name", err)
			}
		}
		if _, err = tx.Exec(ctx, `RELEASE SAVEPOINT customer_sync`); err != nil {
			return mapOrderErr(ctx, "orders.create.customer_sync.release", err)
		}
	}

	// Itens: preço/nome/estoque saem do banco, item a item, com lock.
	var subtotal int64
	for i := range order.Items {
		item := &order.Items[i]
		var stock pgtype.Int4
		err := tx.QueryRow(ctx, `
			SELECT name, price_cents, stock_quantity FROM products
			WHERE id = $1::uuid AND store_id = $2::uuid AND active
			FOR UPDATE`, item.ProductID, storeID).
			Scan(&item.ProductName, &item.UnitPriceCents, &stock)
		if errors.Is(err, pgx.ErrNoRows) {
			return validation("produto nao encontrado ou indisponivel nesta loja")
		}
		if err != nil {
			return mapOrderErr(ctx, "orders.create.product", err)
		}
		if stock.Valid && int(stock.Int32) < item.Quantity {
			return validation("estoque insuficiente")
		}
		if stock.Valid {
			if _, err := tx.Exec(ctx, `
				UPDATE products SET stock_quantity = stock_quantity - $3
				WHERE id = $1::uuid AND store_id = $2::uuid`, item.ProductID, storeID, item.Quantity); err != nil {
				return mapOrderErr(ctx, "orders.create.stock", err)
			}
		}

		// Variacoes (000023): se o lojista cadastrou cores/tamanhos, o
		// item precisa escolher um deles (gravado como cadastrado); se
		// nao cadastrou, cor/tamanho nao podem vir no pedido.
		{
			colorRows, err := tx.Query(ctx, `
				SELECT name FROM product_colors WHERE product_id = $1::uuid ORDER BY sort_order, created_at`, item.ProductID)
			if err != nil {
				return mapOrderErr(ctx, "orders.create.colors", err)
			}
			var registeredColors []string
			for colorRows.Next() {
				var n string
				if err := colorRows.Scan(&n); err != nil {
					colorRows.Close()
					return mapOrderErr(ctx, "orders.create.colors.scan", err)
				}
				registeredColors = append(registeredColors, n)
			}
			colorRows.Close()
			if len(registeredColors) > 0 {
				got := canonicalVariation(registeredColors, item.Color)
				if got == "" {
					return validation("escolha uma cor valida para este produto")
				}
				item.Color = got
			} else if strings.TrimSpace(item.Color) != "" {
				return validation("produto nao tem cores cadastradas")
			}

			sizeRows, err := tx.Query(ctx, `
				SELECT size FROM product_sizes WHERE product_id = $1::uuid ORDER BY sort_order, created_at`, item.ProductID)
			if err != nil {
				return mapOrderErr(ctx, "orders.create.sizes", err)
			}
			var registeredSizes []string
			for sizeRows.Next() {
				var n string
				if err := sizeRows.Scan(&n); err != nil {
					sizeRows.Close()
					return mapOrderErr(ctx, "orders.create.sizes.scan", err)
				}
				registeredSizes = append(registeredSizes, n)
			}
			sizeRows.Close()
			if len(registeredSizes) > 0 {
				got := canonicalVariation(registeredSizes, item.Size)
				if got == "" {
					return validation("escolha um tamanho valido para este produto")
				}
				item.Size = got
			} else if strings.TrimSpace(item.Size) != "" {
				return validation("produto nao tem tamanhos cadastrados")
			}
		}

		lineExtras := int64(0)
		for j := range item.Extras {
			extra := &item.Extras[j]
			err := tx.QueryRow(ctx, `
				SELECT name, price_cents FROM product_extras
				WHERE id = $1::uuid AND product_id = $2::uuid AND store_id = $3::uuid AND active`,
				extra.ProductExtraID, item.ProductID, storeID).
				Scan(&extra.Name, &extra.UnitPriceCents)
			if errors.Is(err, pgx.ErrNoRows) {
				return validation("adicional nao encontrado ou indisponivel")
			}
			if err != nil {
				return mapOrderErr(ctx, "orders.create.extra", err)
			}
			lineExtras += extra.UnitPriceCents * int64(extra.Quantity)
		}
		subtotal += (item.UnitPriceCents + lineExtras) * int64(item.Quantity)
	}

	if minOrder > 0 && subtotal < minOrder {
		return validation("pedido abaixo do minimo da loja")
	}

	// Frete por pedido: so entra se algum item e para entregar;
	// pedido todo de retirada e gratis (000010/000024).
	shipping := int64(0)
	if hasDelivery {
		shipping = deliveryFee
	}
	total := subtotal + shipping
	if order.ChangeForCents != nil && (order.PaymentMethod != "cash" || *order.ChangeForCents < total) {
		return validation("troco para valor invalido")
	}
	if order.FulfillmentType == "delivery" && len(order.ShippingAddress) == 0 {
		return validation("endereco de entrega obrigatorio")
	}

	order.StoreID = storeID
	order.CustomerID = customerID
	order.Status = orders.StatusPending
	// Todo pedido nasce com pagamento pendente; a baixa (paid) é um ato
	// financeiro posterior (gateway/webhook ou confirmação manual).
	order.PaymentStatus = orders.PaymentStatusPending
	order.SubtotalCents = subtotal
	order.DiscountCents = 0
	order.ShippingCents = shipping
	order.TotalCents = total
	if order.PaymentMethod == "cash" && order.ChangeForCents != nil {
		troco := *order.ChangeForCents - total
		order.TrocoCents = &troco
	}

	// user_id = vendedor do pedido: o usuário autenticado que criou o
	// pedido (orders.user_id, migration 000036). Sem autenticação
	// (userID <= 0) o campo fica NULL.
	var userIDValue interface{}
	if userID > 0 {
		userIDValue = userID
	}
	var paidAt pgtype.Timestamptz
	err = tx.QueryRow(ctx, `
		INSERT INTO orders (store_id, customer_id, tracking_code, status, fulfillment_type,
			payment_method, subtotal_cents, discount_cents, shipping_cents, total_cents,
			notes, shipping_address, change_for_cents, user_id)
		VALUES ($1::uuid, $2::uuid, $3, 'pending', $4, $5, $6, 0, $7, $8,
			NULLIF($9, ''), NULLIF($10, '')::jsonb, $11, $12)
		RETURNING id, number, payment_status, paid_at, created_at, updated_at`,
		storeID, customerID, order.TrackingCode, order.FulfillmentType, order.PaymentMethod,
		subtotal, shipping, total, order.Notes, string(order.ShippingAddress), order.ChangeForCents,
		userIDValue).
		Scan(&order.ID, &order.Number, &order.PaymentStatus, &paidAt, &order.CreatedAt, &order.UpdatedAt)
	order.PaidAt = timePtr(paidAt)
	if err != nil {
		return mapOrderErr(ctx, "orders.create.order", err)
	}

	for i := range order.Items {
		item := &order.Items[i]
		item.OrderID = order.ID
		item.StoreID = storeID
		err := tx.QueryRow(ctx, `
			INSERT INTO order_items (order_id, product_id, store_id, product_name, quantity, notes, unit_price_cents, color, size, fulfillment_type)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, NULLIF($6, ''), $7, $8, $9, $10)
			RETURNING id`, order.ID, item.ProductID, storeID, item.ProductName, item.Quantity, item.Notes, item.UnitPriceCents, item.Color, item.Size, item.FulfillmentType).
			Scan(&item.ID)
		if err != nil {
			return mapOrderErr(ctx, "orders.create.item", err)
		}
		for j := range item.Extras {
			extra := &item.Extras[j]
			extra.OrderID = order.ID
			extra.OrderItemID = item.ID
			extra.StoreID = storeID
			extra.ProductID = item.ProductID
			err := tx.QueryRow(ctx, `
				INSERT INTO order_item_extras (order_id, order_item_id, store_id, product_id, product_extra_id, name, unit_price_cents, quantity)
				VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, NULLIF($5, '')::uuid, $6, $7, $8)
				RETURNING id, created_at`, order.ID, item.ID, storeID, item.ProductID,
				extra.ProductExtraID, extra.Name, extra.UnitPriceCents, extra.Quantity).
				Scan(&extra.ID, &extra.CreatedAt)
			if err != nil {
				return mapOrderErr(ctx, "orders.create.item_extra", err)
			}
		}
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO order_status_history (order_id, store_id, from_status, to_status, changed_by_user_id)
		VALUES ($1::uuid, $2::uuid, NULL, 'pending', $3)`,
		order.ID, storeID, userID); err != nil {
		return mapOrderErr(ctx, "orders.create.history", err)
	}

	// Pix estático só avisa quando o lojista confirma a baixa. Nos demais
	// métodos (dinheiro/cartão na entrega ou fluxo atual), o aviso nasce
	// junto do pedido.
	if order.PaymentMethod != "pix" {
		if err := insertNotifications(ctx, tx, order.ID, storeID, customerID, customerPhone, userEmail,
			orders.EventReceived, orders.StatusPending); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return postgres.ErroDB(ctx, "orders.create.commit", err)
	}
	return nil
}
