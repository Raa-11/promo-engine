package presentation

import (
	"fmt"
	"net/http"

	"promo-engine/business"
	"promo-engine/business/ratelimiter"
	"promo-engine/presentation/middleware"

	"github.com/go-chi/chi/v5"
)

type Presenter struct {
	voucherService business.VoucherService
}

type Dependency struct {
	VoucherService business.VoucherService
}

type PresenterConfig struct {
	Port         int
	RateLimiter  ratelimiter.RateLimiter
	DocsUser     string
	DocsPassword string
	Dependency   *Dependency
}

func NewPresenter(cfg PresenterConfig) (*http.Server, error) {
	p := &Presenter{
		voucherService: cfg.Dependency.VoucherService,
	}

	router := chi.NewRouter()
	router.Use(middleware.CanonicalLog)

	router.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})

	docsAuth := middleware.BasicAuth(cfg.DocsUser, cfg.DocsPassword)
	router.With(docsAuth).Get("/docs", http.RedirectHandler("/docs/", http.StatusMovedPermanently).ServeHTTP)
	router.With(docsAuth).Handle("/docs/*", docsHandler())

	router.Route("/api/v1", func(r chi.Router) {
		r.Route("/vouchers", func(r chi.Router) {
			r.Post("/", p.createVoucher)
			r.Get("/report/summary", p.getSummary)
			r.Get("/{code}", p.getVoucher)
			r.With(middleware.RateLimit(cfg.RateLimiter)).Post("/{code}/claim", p.claimVoucher)
			r.Get("/{code}/claims", p.listClaims)
			r.Post("/{code}/redeem", p.redeemVoucher)
		})
	})

	return &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: router,
	}, nil
}
