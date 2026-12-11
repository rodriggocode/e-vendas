package router

import (
	"e-vendas/internal/config"
	"e-vendas/internal/handler"
	"e-vendas/internal/middleware"
	"e-vendas/internal/repository/postgres"
	"e-vendas/internal/responses"
	"e-vendas/internal/usecase"

	storehandler "e-vendas/internal/handler/stores"
	repositorypostgre "e-vendas/internal/repository/postgres/stores"
	storeusecase "e-vendas/internal/usecase/stores"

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

	userRepository := postgres.NewUserRepository(db)
	auth := middleware.Authentication(cfg.SecretKey, userRepository)
	userUsecase := usecase.NewUserUsecase(userRepository)
	userHandler := handler.NewUserHandler(userUsecase)
	loginRepsitory := postgres.NewLoginRepository(db)
	loginUsecase := usecase.NewLoginUseCase(loginRepsitory, cfg.SecretKey)
	loginHandler := handler.NewLoginHandler(loginUsecase)

	admin := middleware.RequireAdmin(userRepository)

	r.HandleFunc("POST /api/v1/auth/register", limitRegister(userHandler.Register))
	r.HandleFunc("GET /api/v1/users", auth(admin(userHandler.GetUsers)))
	r.HandleFunc("POST /api/v1/login", limitLogin(loginHandler.Login))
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
