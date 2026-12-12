package router

import (
	"e-vendas/internal/config"
	"e-vendas/internal/handler"
	"e-vendas/internal/mailer"
	"e-vendas/internal/middleware"
	"e-vendas/internal/repository/postgres"
	"e-vendas/internal/responses"
	"e-vendas/internal/usecase"

	storehandler "e-vendas/internal/handler/stores"
	repositorypostgre "e-vendas/internal/repository/postgres/stores"
	storeusecase "e-vendas/internal/usecase/stores"
	
	productrepository "e-vendas/internal/repository/postgres/products"
	productusecase "e-vendas/internal/usecase/products"
	producthandler "e-vendas/internal/handler/products"

	categoryrepository "e-vendas/internal/repository/postgres/categories"
	categoryusecase "e-vendas/internal/usecase/categories"
	categoryhandler "e-vendas/internal/handler/categories"

	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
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
	
	
	productRepository := productrepository.NewProductRepository(db)
	productUsecase := productusecase.NewProductUseCase(productRepository)
	productHandler := producthandler.NewProductHandler(productUsecase)
	r.HandleFunc("POST /api/v1/stores/{store_id}/products", auth(middleware.RequireStoreMember(storeRepository)(productHandler.CreateProduct)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/products", auth(middleware.RequireStoreMember(storeRepository) (productHandler.ListProducts)))
	r.HandleFunc("PUT /api/v1/stores/{store_id}/products/{product_id}", auth(middleware.RequireStoreMember(storeRepository)(productHandler.UpdateProduct)))
	r.HandleFunc("GET /api/v1/stores/{store_id}/products/{product_id}", auth(middleware.RequireStoreMember(storeRepository)(productHandler.GetProductByID)))
	r.HandleFunc("DELETE /api/v1/stores/{store_id}/products/{product_id}", auth(middleware.RequireStoreMember(storeRepository)(productHandler.DeleteProduct)))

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
