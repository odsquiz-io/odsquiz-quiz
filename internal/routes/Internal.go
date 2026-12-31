package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/kauanpecanha/odsquiz-quiz/internal/handlers"
	"github.com/kauanpecanha/odsquiz-quiz/internal/middleware"
	"github.com/kauanpecanha/odsquiz-quiz/internal/repositories"
	"github.com/kauanpecanha/odsquiz-quiz/pkg/database"
)

// SetupInternal registers the routes of the admin service. It must run before RequireOrigin: these
// calls come straight from Cloud Run, and the Worker never forwards /internal.
func SetupInternal(app *fiber.App, serviceToken string) {
	handler := &handlers.MetricsHandler{Repo: repositories.NewMetricsRepo(database.DB.Db)}

	metrics := app.Group("/internal/metrics", middleware.RequireService(serviceToken))
	metrics.Post("/overview", handler.Overview)
	metrics.Post("/timeseries", handler.Series)
	metrics.Post("/ods", handler.Goals)
	metrics.Post("/questions", handler.Questions)
	metrics.Post("/responses", handler.Count)
	metrics.Post("/profile", handler.Profile)
	metrics.Post("/places", handler.Places)
}
