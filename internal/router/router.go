package router

import (
	"e-vendas/internal/config"
	"e-vendas/internal/handler"
	"e-vendas/internal/handler/payments"
	"e-vendas/internal/mailer"
	"e-vendas/internal/middleware"
	"e-vendas/internal/repository/postgres"
	"e-vendas/internal/responses"
	"e-vendas/internal/security"
	"e-vendas/internal/usecase"
	"e-vendas/internal/usecase/mp"

	storehandler "e-vendas/internal/handler/stores"
	repositorypostgre "e-vendas/internal/repository/postgres/stores"
	storeusecase "e-vendas/internal/usecase/stores"

	producthandler "e-vendas/internal/handler/products"
	productrepository "e-vendas/internal/repository/postgres/products"
	productusecase "e-vendas/internal/usecase/products"

	categoryhandler "e-vendas/internal/handler/categories"
	categoryrepository "e-vendas/internal/repository/postgres/categories"
	categoryusecase "e-vendas/internal/usecase/categories"

	productextrahandler "e-vendas/internal/handler/product_extras"
	productextrarepository "e-vendas/internal/repository/postgres/product_extras"
	productextrausecase "e-vendas/internal/usecase/product_extras"

	orderhandler "e-vendas/internal/handler/orders"
	orderrepository "e-vendas/internal/repository/postgres/orders"
	orderusecase "e-vendas/internal/usecase/orders"

	loginhandler "e-vendas/internal/handler/login"
	loginrepository "e-vendas/internal/repository/postgres/login"
	loginusecase "e-vendas/internal/usecase/login"

	customerhandler "e-vendas/internal/handler/customers"
	customerrepository "e-vendas/internal/repository/postgres/customers"
	customerusecase "e-vendas/internal/usecase/customers"

	storeinvitehandler "e-vendas/internal/handler/store_invites"
	storeinviterepository "e-vendas/internal/repository/postgres/store_invites"
	storeinviteusecase "e-vendas/internal/usecase/store_invites"

	adminhandler "e-vendas/internal/handler/admin"
	adminrepository "e-vendas/internal/repository/postgres/admin"
	adminusecase "e-vendas/internal/usecase/admin"

	storepaymenthandler "e-vendas/internal/handler/store_payments"
	storepaymentrepository "e-vendas/internal/repository/postgres/store_payments"
	storepaymentusecase "e-vendas/internal/usecase/store_payments"

	addresshandler "e-vendas/internal/handler/addresses"
	addressrepository "e-vendas/internal/repository/postgres/addresses"
	addressusecase "e-vendas/internal/usecase/addresses"

	storeuserhandler "e-vendas/internal/handler/store_users"
	storeuserrepository "e-vendas/internal/repository/postgres/store_users"
	storeuserusecase "e-vendas/internal/usecase/store_users"

	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Router monta a API. Ordem dos middlewares (DEV-24):
// RequestID → AccessLog → Recover → SecurityHeaders → CORS → mux; o rate
// limit fica por rota, então /healthz nunca leva 429.
func Router(db *pgxpool.Pool, cfg *config.Config) http.Handler {
	r := http.NewServeMux()

	rl := middleware.RateLimitConfig{
		IPPerMin:       cfg.RateLimitIPPerMin,
		IPBurst:        cfg.RateLimitIPBurst,
		EmailPerMin:    cfg.RateLimitEmailPerMin,
		EmailBurst:     cfg.RateLimitEmailBurst,
		TrustedProxies: cfg.TrustedProxies,
	}

	limitRegister := middleware.RateLimit(rl, "register")
	limitLogin := middleware.RateLimit(rl, "login")
	limitUpadate := middleware.RateLimit(rl, "update-profile")
	limitDelete := middleware.RateLimit(rl, "delete-account")
	limitPassword := middleware.RateLimitUser(cfg.RateLimitEmailPerMin, cfg.RateLimitEmailBurst, "password")
	limitForgot := middleware.RateLimit(rl, "forgot-password")
	limitReset := middleware.RateLimit(rl, "reset-password")
	limitInviteAccept := middleware.RateLimit(rl, "store-invite-accept")

	userRepository := postgres.NewUserRepository(db)
	auth := middleware.Authentication(cfg.SecretKey, userRepository)
	userUsecase := usecase.NewUserUsecase(userRepository)
	userHandler := handler.NewUserHandler(userUsecase)
	loginRepsitory := loginrepository.NewLoginRepository(db)
	loginUsecase := loginusecase.NewLoginUseCase(loginRepsitory, cfg.SecretKey)
	secureCookie := !strings.HasPrefix(cfg.FrontURL, "http://localhost") && !strings.HasPrefix(cfg.FrontURL, "http://127.0.0.1")
	if cfg.CookieSecure != nil {
		secureCookie = *cfg.CookieSecure
	}
	loginHandler := loginhandler.NewLoginHandler(loginUsecase, secureCookie, cfg)
	passwordResetRepository := postgres.NewPasswordResetRepository(db)
	passwordResetUsecase := usecase.NewPasswordResetUseCase(loginRepsitory, passwordResetRepository, mailer.NewResendMailer(cfg.ResendAPIKey, cfg.ResendFromEmail), cfg.FrontURL)
	passwordResetHandler := handler.NewPasswordResetHandler(passwordResetUsecase)

	admin := middleware.RequireAdmin(userRepository)

	r.HandleFunc("POST /api/v1/auth/register", limitRegister(userHandler.Register))
	r.HandleFunc("GET /api/v1/users", auth(admin(userHandler.GetUsers)))
	r.HandleFunc("POST /api/v1/login", limitLogin(loginHandler.Login))
	// Login de funcionário: somente código de 7 dígitos (users.login_code),
	// nunca e-mail. Rota própria para não misturar com login de cliente.
	r.HandleFunc("POST /api/v1/auth/funcionario/login", limitLogin(loginHandler.LoginFuncionario))
	// Login com Google (OAuth2): inicia o fluxo e recebe o callback do Google.
	// O callback é GET porque é assim que o Google redireciona após consentimento.
	r.HandleFunc("GET /api/v1/auth/google", limitLogin(loginHandler.LoginGoogle))
	r.HandleFunc("GET /api/v1/auth/google/callback", limitLogin(loginHandler.LoginGoogleCallback))
	// Logout revoga o jti do token atual (blacklist em memoria do
	// processo): sem isso, o Bearer continuaria valido ate o exp
	// mesmo depois do usuario sair.
	r.HandleFunc("POST /api/v1/auth/logout", auth(func(w http.ResponseWriter, r *http.Request) {
		if err := security.RevokeCurrentToken(r, cfg.SecretKey); err != nil {
			responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
			return
		}
		responses.JSON(w, http.StatusNoContent, nil)
	}))
	r.HandleFunc("POST /api/v1/auth/forgot-password", limitForgot(passwordResetHandler.ForgotPassword))
	r.HandleFunc("POST /api/v1/auth/reset-password", limitReset(passwordResetHandler.ResetPassword))
	r.HandleFunc("PUT /api/v1/users/me", auth(limitUpadate(limitPassword(userHandler.UpdateUser))))
	r.HandleFunc("DELETE /api/v1/users/me", auth(limitDelete(limitPassword(userHandler.DeleteMe))))
	r.HandleFunc("GET /api/v1/users/me", auth(userHandler.GetMe))
	r.HandleFunc("GET /api/v1/users/{id}", auth(admin(userHandler.GetUserByID)))

	storeRepository := repositorypostgre.NewStoreRepository(db)
	storeUsecase := storeusecase.NewStoreUseCase(storeRepository, cfg.UploadDir)
	storeHandler := storehandler.NewStoreHandler(storeUsecase)
	r.HandleFunc("POST /api/v1/stores", auth(storeHandler.CreateStore))
	r.HandleFunc("GET /api/v1/me/stores", auth(storeHandler.ListByUser))
	r.HandleFunc("PUT /api/v1/stores/{store_id}", auth(middleware.RequireStoreMember(storeRepository)(storeHandler.UpdateStore)))
	// Sem DELETE do dono: excluir loja e papel do admin (decisao do
	// Rodrigo, 2026-12-15) — o dono so cria e edita a loja dele.
	r.HandleFunc("GET /api/v1/stores/{store_id}", auth(middleware.RequireStoreMember(storeRepository)(storeHandler.GetStoreByID)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/pix-qr", auth(middleware.RequireStoreMember(storeRepository)(storeHandler.GetStorePixQR)))
	r.HandleFunc("PUT /api/v1/stores/{store_id}/pix", auth(middleware.RequireStoreMember(storeRepository)(storeHandler.UpdateStorePix)))
	r.HandleFunc("PUT /api/v1/stores/{store_id}/pause", auth(middleware.RequireStoreMember(storeRepository)(storeHandler.UpdateStorePause)))
	// Aprovacao de loja (admin da plataforma): fila ?status=pending e
	// mudanca de situacao; aprovada, a loja entra no catalogo publico.
	r.HandleFunc("GET /api/v1/admin/stores", auth(admin(storeHandler.ListAdminStores)))
	r.HandleFunc("PATCH /api/v1/admin/stores/{store_id}/status", auth(admin(storeHandler.UpdateStoreStatus)))
	// Pausar (ex.: falta de pagamento) e excluir tambem ficam com o
	// admin: PUT pause liga/desliga "loja fechada"; DELETE apaga a
	// loja quando ela nao tem pedidos (com pedidos responde 409).
	r.HandleFunc("PUT /api/v1/admin/stores/{store_id}/pause", auth(admin(storeHandler.AdminPauseStore)))
	r.HandleFunc("DELETE /api/v1/admin/stores/{store_id}", auth(admin(storeHandler.AdminDeleteStore)))
	r.HandleFunc("GET /api/v1/public/stores", storeHandler.ListPublicStores)
	r.HandleFunc("GET /api/v1/public/stores/{store_id}/pix-qr", storeHandler.GetStorePixQRPublic)
	r.HandleFunc("GET /api/v1/public/stores/{slug}", storeHandler.GetStoreBySlug)

	// Vendedores/funcionarios da loja: CRUD por loja (dono cadastra,
	// dono edita/exclui, membro da loja lista). Rotas sob
	// /api/v1/stores/{store_id}/vendedores.
	storeUserRepository := storeuserrepository.NewRepository(db)
	storeUserUsecase := storeuserusecase.NewUseCase(storeUserRepository)
	storeUserHandler := storeuserhandler.NewStoreUserHandler(storeUserUsecase)
	r.HandleFunc("POST /api/v1/stores/{store_id}/vendedores", auth(middleware.RequireStoreMember(storeRepository)(storeUserHandler.CreateStoreUser)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/vendedores", auth(middleware.RequireStoreMember(storeRepository)(storeUserHandler.ListStoreUsers)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/vendedores/{user_id}", auth(middleware.RequireStoreMember(storeRepository)(storeUserHandler.GetStoreUser)))
	r.HandleFunc("PUT /api/v1/stores/{store_id}/vendedores/{user_id}", auth(middleware.RequireStoreMember(storeRepository)(storeUserHandler.UpdateStoreUser)))
	r.HandleFunc("DELETE /api/v1/stores/{store_id}/vendedores/{user_id}", auth(middleware.RequireStoreMember(storeRepository)(storeUserHandler.DeleteStoreUser)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/vendedores/vendas", auth(middleware.RequireStoreMember(storeRepository)(storeUserHandler.SalesReport)))

	productRepository := productrepository.NewProductRepository(db)
	productUsecase := productusecase.NewProductUseCase(productRepository, cfg.UploadDir)
	productHandler := producthandler.NewProductHandler(productUsecase)
	r.HandleFunc("POST /api/v1/stores/{store_id}/products", auth(middleware.RequireStoreMember(storeRepository)(productHandler.CreateProduct)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/products", auth(middleware.RequireStoreMember(storeRepository)(productHandler.ListProducts)))
	r.HandleFunc("PUT /api/v1/stores/{store_id}/products/{product_id}", auth(middleware.RequireStoreMember(storeRepository)(productHandler.UpdateProduct)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/products/{product_id}", auth(middleware.RequireStoreMember(storeRepository)(productHandler.GetProductByID)))
	r.HandleFunc("DELETE /api/v1/stores/{store_id}/products/{product_id}", auth(middleware.RequireStoreMember(storeRepository)(productHandler.DeleteProduct)))
	r.HandleFunc("GET /api/v1/public/stores/{slug}/products", productHandler.ListPublicProductsBySlug)
	// Foto do produto: lojista envia o arquivo (multipart "file") e
	// recebe a URL curta para images[]; o arquivo e servido
	// publicamente em /uploads/ (o catalogo do cliente exibe a foto).
	r.HandleFunc("POST /api/v1/stores/{store_id}/products/images", auth(middleware.RequireStoreMember(storeRepository)(productHandler.UploadProductImage)))

	// Adicionais por produto (product_extras): CRUD do lojista.
	productExtraRepository := productextrarepository.NewProductExtraRepository(db)
	productExtraUsecase := productextrausecase.NewProductExtraUseCase(productExtraRepository)
	productExtraHandler := productextrahandler.NewProductExtraHandler(productExtraUsecase)
	r.HandleFunc("POST /api/v1/stores/{store_id}/products/{product_id}/extras", auth(middleware.RequireStoreMember(storeRepository)(productExtraHandler.CreateProductExtra)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/products/{product_id}/extras", auth(middleware.RequireStoreMember(storeRepository)(productExtraHandler.ListProductExtras)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/products/{product_id}/extras/{extra_id}", auth(middleware.RequireStoreMember(storeRepository)(productExtraHandler.GetProductExtraByID)))
	r.HandleFunc("PUT /api/v1/stores/{store_id}/products/{product_id}/extras/{extra_id}", auth(middleware.RequireStoreMember(storeRepository)(productExtraHandler.UpdateProductExtra)))
	r.HandleFunc("DELETE /api/v1/stores/{store_id}/products/{product_id}/extras/{extra_id}", auth(middleware.RequireStoreMember(storeRepository)(productExtraHandler.DeleteProductExtra)))

	// Pedidos: cliente logado cria e acompanha; lojista vê o painel e
	// avança o status. Histórico (me/orders) ≠ acompanhamento (me/orders/{id}).
	orderRepository := orderrepository.NewOrderRepository(db)
	orderUsecase := orderusecase.NewOrderUseCase(orderRepository)
	orderHandler := orderhandler.NewOrderHandler(orderUsecase, orderRepository, storeRepository, cfg.UploadDir)
	r.HandleFunc("POST /api/v1/stores/{store_id}/orders", auth(orderHandler.CreateOrder))
	r.HandleFunc("GET /api/v1/me/orders", auth(orderHandler.ListMyOrders))
	r.HandleFunc("GET /api/v1/me/orders/{order_id}", auth(orderHandler.GetMyOrder))
	r.HandleFunc("POST /api/v1/me/orders/{order_id}/receipt", auth(orderHandler.UploadReceipt))
	r.HandleFunc("GET /api/v1/stores/{store_id}/orders", auth(middleware.RequireStoreMember(storeRepository)(orderHandler.ListStoreOrders)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/orders/{order_id}", auth(middleware.RequireStoreMember(storeRepository)(orderHandler.GetStoreOrder)))
	r.HandleFunc("PATCH /api/v1/stores/{store_id}/orders/{order_id}/status", auth(middleware.RequireStoreMember(storeRepository)(orderHandler.UpdateOrderStatus)))
	r.HandleFunc("PATCH /api/v1/stores/{store_id}/orders/{order_id}/payment", auth(middleware.RequireStoreMember(storeRepository)(orderHandler.ConfirmPixPayment)))
	// Pedidos de um vendedor (user_id) na loja: histórico com itens e
	// timeline, para o fluxo de caixa por funcionário/vendedor.
	r.HandleFunc("GET /api/v1/stores/{store_id}/vendedores/{user_id}/pedidos", auth(middleware.RequireStoreMember(storeRepository)(orderHandler.ListVendedorPedidos)))

	// Clientes da loja: cadastro do lojista (o vínculo com a conta de
	// login nasce no primeiro pedido do cliente logado).
	customerRepository := customerrepository.NewCustomerRepository(db)
	customerUsecase := customerusecase.NewCustomerUseCase(customerRepository)
	customerHandler := customerhandler.NewCustomerHandler(customerUsecase)
	r.HandleFunc("POST /api/v1/stores/{store_id}/customers", auth(middleware.RequireStoreMember(storeRepository)(customerHandler.CreateCustomer)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/customers", auth(middleware.RequireStoreMember(storeRepository)(customerHandler.ListCustomers)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/customers/{customer_id}", auth(middleware.RequireStoreMember(storeRepository)(customerHandler.GetCustomerByID)))
	r.HandleFunc("PUT /api/v1/stores/{store_id}/customers/{customer_id}", auth(middleware.RequireStoreMember(storeRepository)(customerHandler.UpdateCustomer)))
	r.HandleFunc("DELETE /api/v1/stores/{store_id}/customers/{customer_id}", auth(middleware.RequireStoreMember(storeRepository)(customerHandler.DeleteCustomer)))

	// Convites de loja: admin cria/list/revoga (link unico com
	// expiracao); o aceite publico cria conta + loja pending + dono.
	storeInviteRepository := storeinviterepository.NewStoreInviteRepository(db)
	storeInviteUsecase := storeinviteusecase.NewStoreInviteUseCase(storeInviteRepository)
	storeInviteHandler := storeinvitehandler.NewStoreInviteHandler(storeInviteUsecase)
	r.HandleFunc("POST /api/v1/admin/store-invites", auth(admin(storeInviteHandler.CreateStoreInvite)))
	r.HandleFunc("GET /api/v1/admin/store-invites", auth(admin(storeInviteHandler.ListStoreInvites)))
	r.HandleFunc("DELETE /api/v1/admin/store-invites/{invite_id}", auth(admin(storeInviteHandler.RevokeStoreInvite)))
	r.HandleFunc("POST /api/v1/public/store-invites/{token}/accept", limitInviteAccept(storeInviteHandler.AcceptStoreInvite))

	categoryRepository := categoryrepository.NewCategoryRepository(db)
	categoryUsecase := categoryusecase.NewCategoryUseCase(categoryRepository)
	categoryHandler := categoryhandler.NewCategoryHandler(categoryUsecase)
	r.HandleFunc("POST /api/v1/admin/categories", auth(admin(categoryHandler.CreateCategory)))
	r.HandleFunc("GET /api/v1/admin/categories", auth(admin(categoryHandler.ListCategories)))
	r.HandleFunc("GET /api/v1/admin/categories/{id}", auth(admin(categoryHandler.GetCategoryByID)))
	r.HandleFunc("PUT /api/v1/admin/categories/{id}", auth(admin(categoryHandler.UpdateCategory)))
	r.HandleFunc("DELETE /api/v1/admin/categories/{id}", auth(admin(categoryHandler.DeleteCategory)))
	r.HandleFunc("GET /api/v1/categories", categoryHandler.ListActiveCategories)

	// Visao geral do admin: contadores agregados da plataforma numa
	// resposta so (lojas por situacao, categorias, produtos, pedidos,
	// usuarios) para a tela inicial do painel.
	adminRepository := adminrepository.NewAdminRepository(db)
	adminUsecase := adminusecase.NewAdminUseCase(adminRepository)
	adminHandler := adminhandler.NewAdminHandler(adminUsecase)
	r.HandleFunc("GET /api/v1/admin/overview", auth(admin(adminHandler.GetOverview)))

	// Financeiro da plataforma: o que cada lojista paga AO admin
	// (mensalidade + recebimentos lancados manualmente). So admin.
	storePaymentRepository := storepaymentrepository.NewStorePaymentRepository(db)
	storePaymentUsecase := storepaymentusecase.NewStorePaymentUseCase(storePaymentRepository)
	storePaymentHandler := storepaymenthandler.NewStorePaymentHandler(storePaymentUsecase)
	r.HandleFunc("PUT /api/v1/admin/stores/{store_id}/monthly-fee", auth(admin(storePaymentHandler.SetMonthlyFee)))
	r.HandleFunc("PUT /api/v1/admin/stores/{store_id}/payment-due-day", auth(admin(storePaymentHandler.SetPaymentDueDay)))
	r.HandleFunc("POST /api/v1/admin/stores/{store_id}/payments", auth(admin(storePaymentHandler.CreateStorePayment)))
	r.HandleFunc("GET /api/v1/admin/finance/payments", auth(admin(storePaymentHandler.ListStorePayments)))
	r.HandleFunc("DELETE /api/v1/admin/finance/payments/{id}", auth(admin(storePaymentHandler.DeleteStorePayment)))
	r.HandleFunc("GET /api/v1/admin/finance/overview", auth(admin(storePaymentHandler.GetFinanceOverview)))
	// Mercado Pago
	mpUsecase := mp.NewMercadoPagoUsecase(storeRepository, cfg)
	mpHandler := payments.NewMercadoPagoHandler(cfg, mpUsecase)
	r.HandleFunc("POST /api/v1/mp/preference", auth(mpHandler.CreatePreferenceHandler))
	r.HandleFunc("POST /api/v1/mp/webhook", mpHandler.WebhookHandler)

	addressRepository := addressrepository.NewAddressRepository(db)
	addressUsecase := addressusecase.NewAddressUseCase(addressRepository)
	addressHandler := addresshandler.NewAddressHandler(addressUsecase, db)

	r.HandleFunc("POST /api/v1/customers/{customer_id}/addresses", auth(addressHandler.CreateAddress))
	r.HandleFunc("GET /api/v1/customers/{customer_id}/addresses", auth(addressHandler.ListAddresses))
	r.HandleFunc("PATCH /api/v1/customers/{customer_id}/addresses/{address_id}", auth(addressHandler.UpdateAddress))
	r.HandleFunc("DELETE /api/v1/customers/{customer_id}/addresses/{address_id}", auth(addressHandler.DeleteAddress))
	r.HandleFunc("GET /api/v1/customers/{customer_id}/addresses/{address_id}", auth(addressHandler.GetAddress))
	// Fotos de produto (publico): sem listagem de diretorio — pedido
	// terminando em "/" (a pasta) responde 404.
	uploads := http.FileServer(http.Dir(cfg.UploadDir))
	r.HandleFunc("GET /uploads/", func(w http.ResponseWriter, r *http.Request) {
		for _, seg := range strings.Split(strings.Trim(r.URL.Path, "/"), "/") {
			if seg == ".." {
				responses.ResponseError(w, http.StatusNotFound, "not_found", "arquivo nao encontrado")
				return
			}
		}
		if strings.HasSuffix(r.URL.Path, "/") {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "arquivo nao encontrado")
			return
		}
		http.StripPrefix("/uploads/", uploads).ServeHTTP(w, r)
	})

	r.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		responses.JSON(w, http.StatusOK, struct {
			Status string `json:"status"`
		}{
			Status: "ok",
		})
	})
	var h http.Handler = r
	h = middleware.CORS(cfg.CORSOrigins)(h)
	h = middleware.SecurityHeaders(h)
	h = middleware.Recover(h)
	h = middleware.AccessLog(h)
	h = middleware.RequestID(h)

	return h
}
