package router

import (
	"e-vendas/internal/config"
	"e-vendas/internal/handler"
	"e-vendas/internal/mailer"
	"e-vendas/internal/middleware"
	"e-vendas/internal/repository/postgres"
	"e-vendas/internal/responses"
	"e-vendas/internal/security"
	"e-vendas/internal/usecase"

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

	customerhandler "e-vendas/internal/handler/customers"
	customerrepository "e-vendas/internal/repository/postgres/customers"
	customerusecase "e-vendas/internal/usecase/customers"

	storeinvitehandler "e-vendas/internal/handler/store_invites"
	storeinviterepository "e-vendas/internal/repository/postgres/store_invites"
	storeinviteusecase "e-vendas/internal/usecase/store_invites"


	"net/http"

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
	loginRepsitory := postgres.NewLoginRepository(db)
	loginUsecase := usecase.NewLoginUseCase(loginRepsitory, cfg.SecretKey)
	loginHandler := handler.NewLoginHandler(loginUsecase)
	passwordResetRepository := postgres.NewPasswordResetRepository(db)
	passwordResetUsecase := usecase.NewPasswordResetUseCase(loginRepsitory, passwordResetRepository, mailer.NewResendMailer(cfg.ResendAPIKey, cfg.ResendFromEmail), cfg.FrontURL)
	passwordResetHandler := handler.NewPasswordResetHandler(passwordResetUsecase)

	admin := middleware.RequireAdmin(userRepository)

	r.HandleFunc("POST /api/v1/auth/register", limitRegister(userHandler.Register))
	r.HandleFunc("GET /api/v1/users", auth(admin(userHandler.GetUsers)))
	r.HandleFunc("POST /api/v1/login", limitLogin(loginHandler.Login))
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
	storeUsecase := storeusecase.NewStoreUseCase(storeRepository)
	storeHandler := storehandler.NewStoreHandler(storeUsecase)
	r.HandleFunc("POST /api/v1/stores", auth(storeHandler.CreateStore))
	r.HandleFunc("GET /api/v1/me/stores", auth(storeHandler.ListByUser))
	r.HandleFunc("PUT /api/v1/stores/{store_id}", auth(middleware.RequireStoreMember(storeRepository)(storeHandler.UpdateStore)))
	r.HandleFunc("DELETE /api/v1/stores/{store_id}", auth(middleware.RequireStoreMember(storeRepository)(storeHandler.DeleteStore)))
	r.HandleFunc("GET /api/v1/stores/{store_id}", auth(middleware.RequireStoreMember(storeRepository)(storeHandler.GetStoreByID)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/pix-qr", auth(middleware.RequireStoreMember(storeRepository)(storeHandler.GetStorePixQR)))
	r.HandleFunc("PUT /api/v1/stores/{store_id}/pix", auth(middleware.RequireStoreMember(storeRepository)(storeHandler.UpdateStorePix)))
	r.HandleFunc("GET /api/v1/public/stores", storeHandler.ListPublicStores)
	r.HandleFunc("GET /api/v1/public/stores/{slug}", storeHandler.GetStoreBySlug)

	productRepository := productrepository.NewProductRepository(db)
	productUsecase := productusecase.NewProductUseCase(productRepository)
	productHandler := producthandler.NewProductHandler(productUsecase)
	r.HandleFunc("POST /api/v1/stores/{store_id}/products", auth(middleware.RequireStoreMember(storeRepository)(productHandler.CreateProduct)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/products", auth(middleware.RequireStoreMember(storeRepository)(productHandler.ListProducts)))
	r.HandleFunc("PUT /api/v1/stores/{store_id}/products/{product_id}", auth(middleware.RequireStoreMember(storeRepository)(productHandler.UpdateProduct)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/products/{product_id}", auth(middleware.RequireStoreMember(storeRepository)(productHandler.GetProductByID)))
	r.HandleFunc("DELETE /api/v1/stores/{store_id}/products/{product_id}", auth(middleware.RequireStoreMember(storeRepository)(productHandler.DeleteProduct)))
	r.HandleFunc("GET /api/v1/public/stores/{slug}/products", productHandler.ListPublicProductsBySlug)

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
	orderHandler := orderhandler.NewOrderHandler(orderUsecase)
	r.HandleFunc("POST /api/v1/stores/{store_id}/orders", auth(orderHandler.CreateOrder))
	r.HandleFunc("GET /api/v1/me/orders", auth(orderHandler.ListMyOrders))
	r.HandleFunc("GET /api/v1/me/orders/{order_id}", auth(orderHandler.GetMyOrder))
	r.HandleFunc("GET /api/v1/stores/{store_id}/orders", auth(middleware.RequireStoreMember(storeRepository)(orderHandler.ListStoreOrders)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/orders/{order_id}", auth(middleware.RequireStoreMember(storeRepository)(orderHandler.GetStoreOrder)))
	r.HandleFunc("PATCH /api/v1/stores/{store_id}/orders/{order_id}/status", auth(middleware.RequireStoreMember(storeRepository)(orderHandler.UpdateOrderStatus)))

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
	r.HandleFunc("GET /api/v1/categories", categoryHandler.ListActiveCategories)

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
