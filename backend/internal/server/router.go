package server

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/FGPF0307/omnishelf/backend/internal/config"
	"github.com/FGPF0307/omnishelf/backend/internal/handler"
	"github.com/FGPF0307/omnishelf/backend/internal/metrics"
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
	return NewRouterWithMetrics(pool, cfg, metrics.NewRegistry())
}

func NewRouterWithMetrics(pool *pgxpool.Pool, cfg *config.Config, reg *metrics.Registry) (http.Handler, error) {
	setupRepo := repository.NewSetupRepository(pool)
	userRepo := repository.NewUserRepository(pool)
	storeRepo := repository.NewStoreRepository(pool)
	catalogRepo := repository.NewCatalogRepository(pool)
	stockRepo := repository.NewStockRepository(pool)
	saleRepo := repository.NewSaleRepository(pool)
	orderRepo := repository.NewOrderRepository(pool)
	reportRepo := repository.NewReportRepository(pool)

	setupSvc := service.NewSetupService(setupRepo, cfg.SetupToken)
	tokens := token.NewManager(cfg.JWTSecret)
	authSvc, err := service.NewAuthService(userRepo, setupRepo, tokens)
	if err != nil {
		return nil, err
	}
	storeSvc := service.NewStoreService(storeRepo)
	catalogSvc := service.NewCatalogService(catalogRepo)
	stockSvc := service.NewStockService(stockRepo)
	saleSvc := service.NewSaleService(saleRepo)
	orderSvc := service.NewOrderService(orderRepo)
	reportSvc := service.NewReportService(reportRepo)

	limiter := ratelimit.NewLoginLimiter(maxLoginFailures, loginWindow)

	healthHandler := handler.NewHealthHandler(pool)
	setupHandler := handler.NewSetupHandler(setupSvc)
	authHandler := handler.NewAuthHandler(authSvc, limiter, cfg.AppEnv == "production")
	storeHandler := handler.NewStoreHandler(storeSvc, cfg.UploadDir)
	catalogHandler := handler.NewCatalogHandler(catalogSvc)
	stockHandler := handler.NewStockHandler(stockSvc)
	saleHandler := handler.NewSaleHandler(saleSvc, reg)
	orderHandler := handler.NewOrderHandler(orderSvc, cfg.UploadDir, reg)
	reportHandler := handler.NewReportHandler(reportSvc)
	authMW := middleware.NewAuth(authSvc)

	r := chi.NewRouter()
	r.Use(middleware.ObserveRequests(reg))

	if reg != nil {
		r.Get("/metrics", reg.Handler)
	}

	r.Route("/api", func(api chi.Router) {
		api.Method(http.MethodGet, "/health", healthHandler)
		if reg != nil {
			api.Get("/metrics", reg.Handler)
		}

		api.Get("/setup/status", setupHandler.Status)
		api.Post("/setup", setupHandler.Create)

		api.Get("/store", storeHandler.Get)
		api.Get("/uploads/qris/{filename}", storeHandler.ServeQRIS)
		api.Get("/categories", catalogHandler.ListPublicCategories)
		api.Get("/products", catalogHandler.ListPublicProducts)
		api.Get("/products/{id}", catalogHandler.GetPublicProduct)

		api.Route("/auth", func(a chi.Router) {
			a.Post("/register", authHandler.Register)
			a.Post("/login", authHandler.Login)

			a.Group(func(logged chi.Router) {
				logged.Use(authMW.RequireAuth)
				logged.Post("/logout", authHandler.Logout)
				logged.Get("/me", authHandler.Me)
			})
		})

		// Rute pesanan online untuk pengguna yang sudah login.
		api.Group(func(authed chi.Router) {
			authed.Use(authMW.RequireAuth)
			authed.Post("/orders", orderHandler.Create)
			authed.Get("/orders/mine", orderHandler.ListMine)
			authed.Post("/orders/{id}/cancel", orderHandler.CancelMine)
			authed.Post("/orders/{id}/proof", orderHandler.UploadProof)
			authed.Get("/orders/{id}/proof", orderHandler.ViewProof)
		})

		api.Route("/admin", func(admin chi.Router) {
			admin.Use(authMW.RequireAuth, middleware.RequireRole(model.RoleAdmin))
			admin.Get("/ping", handler.AdminPing)

			admin.Get("/store", storeHandler.Get)
			admin.Put("/store", storeHandler.Update)
			admin.Post("/store/qris", storeHandler.UploadQRIS)

			admin.Get("/categories", catalogHandler.ListAdminCategories)
			admin.Post("/categories", catalogHandler.CreateCategory)
			admin.Put("/categories/{id}", catalogHandler.UpdateCategory)
			admin.Delete("/categories/{id}", catalogHandler.DeleteCategory)

			admin.Get("/products", catalogHandler.ListAdminProducts)
			admin.Post("/products", catalogHandler.CreateProduct)
			admin.Put("/products/{id}", catalogHandler.UpdateProduct)
			admin.Delete("/products/{id}", catalogHandler.DeleteProduct)

			admin.Post("/stock/in", stockHandler.StockIn)
			admin.Post("/stock/adjust", stockHandler.StockAdjust)
			admin.Get("/stock/movements", stockHandler.ListMovements)

			admin.Get("/sales", saleHandler.List)
			admin.Post("/sales", saleHandler.Create)

			admin.Get("/orders", orderHandler.ListAdmin)
			admin.Post("/orders/{id}/confirm", orderHandler.Confirm)
			admin.Post("/orders/{id}/reject", orderHandler.Reject)
			admin.Post("/orders/{id}/cancel", orderHandler.CancelAdmin)
			admin.Post("/pickup/redeem", orderHandler.RedeemPickup)

			admin.Get("/reports/summary", reportHandler.Summary)
			admin.Get("/reports/sales", reportHandler.DailySales)
			admin.Get("/reports/top-products", reportHandler.TopProducts)

			admin.Get("/customers", reportHandler.ListCustomers)
			admin.Post("/customers/{id}/reset-password", reportHandler.ResetCustomerPassword)
		})
	})
	return r, nil
}
