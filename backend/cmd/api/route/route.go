package route

import (
	"log/slog"
	"net/http"

	"github.com/dioeng/ecommerce-challenge/internal/handler"
	"github.com/dioeng/ecommerce-challenge/internal/middleware"
	portsservice "github.com/dioeng/ecommerce-challenge/internal/ports/service"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

type Dependencies struct {
	Log      *slog.Logger
	Origin   string
	Tokens   portsservice.Token
	Auth     *handler.AuthHandler
	Products *handler.ProductHandler
	Checkout *handler.CheckoutHandler
	Health   *handler.HealthHandler
}

func New(deps Dependencies) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger(deps.Log))
	r.Use(middleware.CORS(deps.Origin))

	r.Get("/healthz", deps.Health.Healthz)
	r.Get("/readyz", deps.Health.Readyz)

	r.Route("/api", func(api chi.Router) {
		api.Get("/products", deps.Products.List)
		api.Get("/products/categories", deps.Products.Categories)
		api.Get("/products/{id}", deps.Products.Get)

		api.Get("/checkout/config", deps.Checkout.Config)

		api.Post("/auth/login", deps.Auth.Login)
		api.Get("/auth/me", deps.Auth.Me)

		api.Group(func(private chi.Router) {
			private.Use(middleware.Authenticate(deps.Tokens))
			private.Post("/checkout", deps.Checkout.Checkout)
			private.Get("/orders", deps.Checkout.ListOrders)
			private.Get("/orders/{id}", deps.Checkout.GetOrder)
			private.Post("/orders/{id}/confirm", deps.Checkout.Confirm)
			private.Post("/orders/{id}/cancel", deps.Checkout.Cancel)
			private.Post("/orders/{id}/refund", deps.Checkout.Refund)
			private.Post("/orders/{id}/rate", deps.Checkout.Rate)

			private.Group(func(admin chi.Router) {
				admin.Use(middleware.RequireAdmin)
				admin.Post("/products", deps.Products.Create)
				admin.Put("/products/{id}", deps.Products.Update)
				admin.Delete("/products/{id}", deps.Products.Delete)
			})
		})
	})

	return r
}
