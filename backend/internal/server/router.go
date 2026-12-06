package server

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/FGPF0307/omnishelf/backend/internal/config"
	"github.com/FGPF0307/omnishelf/backend/internal/handler"
	"github.com/FGPF0307/omnishelf/backend/internal/middleware"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
	"github.com/FGPF0307/omnishelf/backend/internal/ratelimit"
	"github.com/FGPF0307/omnishelf/backend/internal/repository"
	"github.com/FGPF0307/omnishelf/backend/internal/service"
	"github.com/FGPF0307/omnishelf/backend/internal/token"
)

const (
	maxLoginFailures = 5
	loginWindow      = 15 * time.Minute
)

func NewRouter(pool *pgxpool.Pool, cfg *config.Config) (http.Handler, error) {
	setupRepo := repository.NewSetupRepository(pool)
	userRepo := repository.NewUserRepository(pool)

	setupSvc := service.NewSetupService(setupRepo, cfg.SetupToken)
	tokens := token.NewManager(cfg.JWTSecret)
	authSvc, err := service.NewAuthService(userRepo, setupRepo, tokens)
	if err != nil {
		return nil, err
	}

	limiter := ratelimit.NewLoginLimiter(maxLoginFailures, loginWindow)

	healthHandler := handler.NewHealthHandler(pool)
	setupHandler := handler.NewSetupHandler(setupSvc)
	authHandler := handler.NewAuthHandler(authSvc, limiter, cfg.AppEnv == "production")
	authMW := middleware.NewAuth(authSvc)

	r := chi.NewRouter()
	r.Route("/api", func(api chi.Router) {
		api.Method(http.MethodGet, "/health", healthHandler)

		api.Get("/setup/status", setupHandler.Status)
		api.Post("/setup", setupHandler.Create)

		api.Route("/auth", func(a chi.Router) {
			a.Post("/register", authHandler.Register)
			a.Post("/login", authHandler.Login)

			a.Group(func(logged chi.Router) {
				logged.Use(authMW.RequireAuth)
				logged.Post("/logout", authHandler.Logout)
				logged.Get("/me", authHandler.Me)
			})
		})

		api.Route("/admin", func(admin chi.Router) {
			admin.Use(authMW.RequireAuth, middleware.RequireRole(model.RoleAdmin))
			admin.Get("/ping", handler.AdminPing)
		})
	})
	return r, nil
}
