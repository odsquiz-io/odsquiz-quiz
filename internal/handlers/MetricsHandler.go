package handlers

import (
	"encoding/json"

	"github.com/gofiber/fiber/v3"
	"github.com/kauanpecanha/odsquiz-quiz/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-quiz/internal/models"
	"github.com/kauanpecanha/odsquiz-quiz/internal/repositories"
)

// MetricsHandler serves the internal routes, called only by the admin service.
type MetricsHandler struct {
	Repo repositories.MetricsRepository
}

func (h *MetricsHandler) Overview(c fiber.Ctx) error {
	return metricsRespond(c, h.Repo.Overview)
}

func (h *MetricsHandler) Series(c fiber.Ctx) error {
	return metricsRespond(c, h.Repo.Series)
}

func (h *MetricsHandler) Goals(c fiber.Ctx) error {
	return metricsRespond(c, h.Repo.Goals)
}

func (h *MetricsHandler) Questions(c fiber.Ctx) error {
	return metricsRespond(c, h.Repo.QuestionOptions)
}

func (h *MetricsHandler) Count(c fiber.Ctx) error {
	return metricsRespond(c, h.Repo.CountResponses)
}

func (h *MetricsHandler) Profile(c fiber.Ctx) error {
	return metricsRespond(c, h.Repo.ProfileValues)
}

func (h *MetricsHandler) Places(c fiber.Ctx) error {
	return metricsRespond(c, h.Repo.Places)
}

func metricsRespond[T any](c fiber.Ctx, load func(models.MetricsFilter) (T, error)) error {
	var filter models.MetricsFilter
	if err := json.Unmarshal(c.Body(), &filter); err != nil {
		return respondError(c, apperrors.BadRequest(apperrors.CodeInvalidRequest, err))
	}

	result, err := load(filter)
	if err != nil {
		return respondError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(result)
}
