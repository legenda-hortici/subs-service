package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	_ "github.com/legenda-hortici/subs-service/docs"
	"github.com/legenda-hortici/subs-service/internal/handlers"
	swagger "github.com/swaggo/fiber-swagger"
)

type Router struct {
	Handlers handlers.Handlers
}

func NewRouter(r *Router) *fiber.App {
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:3000",
		AllowMethods:     "GET, POST, PUT, DELETE",
		AllowHeaders:     "Accept, Authorization, Content-Type, X-CSRF-Token, X-REQUEST-SomeID",
		ExposeHeaders:    "Link",
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Роут для Swagger UI
	app.Get("/swagger/*", swagger.WrapHandler)

	api := app.Group("/api")
	{
		api.Post("/subscriptions", r.Handlers.Subscription)
		api.Get("/subscriptions", r.Handlers.GetSubscriptions)
		api.Get("/subscriptions/total", r.Handlers.GetTotalAmount)
		api.Get("/subscriptions/:id", r.Handlers.GetSubscription)
		api.Put("/subscriptions/:id", r.Handlers.UpdateSubscription)
		api.Delete("/subscriptions/:id", r.Handlers.DeleteSubscription)
	}

	return app
}
