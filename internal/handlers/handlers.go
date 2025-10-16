package handlers

import (
	"context"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/legenda-hortici/subs-service/internal/dto"
	"github.com/legenda-hortici/subs-service/internal/models"
	"github.com/legenda-hortici/subs-service/internal/service"
	"github.com/legenda-hortici/subs-service/pkg/validator"
	"go.uber.org/zap"
)

type Handlers interface {
	Subscription(ctx *fiber.Ctx) error
	GetSubscription(ctx *fiber.Ctx) error
	GetSubscriptions(ctx *fiber.Ctx) error
	UpdateSubscription(ctx *fiber.Ctx) error
	DeleteSubscription(ctx *fiber.Ctx) error
	GetTotalAmount(ctx *fiber.Ctx) error
}

type HandlersSub struct {
	service service.Service
	ctx     context.Context
	log     *zap.SugaredLogger
}

func NewHandlers(ctx context.Context, service service.Service, log *zap.SugaredLogger) Handlers {
	return &HandlersSub{
		service: service,
		ctx:     ctx,
		log:     log,
	}
}

// @Summary Create subscription
// @Description Add new subscription info
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Param request body dto.SubscriptionDTO true "Add subscription"
// @Success 200 {object} dto.SubscriptionResponseDTO
// @Failure 400 {object} dto.SubscriptionResponseDTO
// @Failure 500 {object} dto.SubscriptionResponseDTO
// @Router /subscriptions [post]
func (h *HandlersSub) Subscription(
	ctx *fiber.Ctx,
) error {
	var req dto.SubscriptionDTO
	if err := ctx.BodyParser(&req); err != nil {
		h.log.Errorw("failed to parse request body", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "failed to parse request body")
	}

	if err := validator.Validate(ctx.Context(), &req); err != nil {
		h.log.Errorw("failed to validate request", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	parsedStart, err := time.Parse("01-2006", req.DateStart)
	if err != nil {
		h.log.Errorw("failed to parse start date", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid date format, expected MM-YYYY")
	}
	dateStart := time.Date(parsedStart.Year(), parsedStart.Month(), 1, 0, 0, 0, 0, time.UTC)

	parsedEnd, err := time.Parse("01-2006", req.DateEnd)
	if err != nil {
		h.log.Errorw("failed to parse end date", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid date format, expected MM-YYYY")
	}
	dateEnd := time.Date(parsedEnd.Year(), parsedEnd.Month(), 1, 0, 0, 0, 0, time.UTC)

	subscription := models.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Amount,
		UserID:      req.UserID,
		DateStart:   dateStart,
		DateEnd:     &dateEnd,
	}

	id, err := h.service.Subscription(ctx.Context(), subscription)
	if err != nil {
		h.log.Errorw("failed to add subscription", "error", err)
		return fiber.NewError(fiber.StatusInternalServerError, "failed to add subscription")
	}

	response := dto.SubscriptionResponseDTO{
		ID:      id,
		Code:    fiber.StatusCreated,
		Message: "success",
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

// @Summary Get subscription by ID
// @Description Get single subscription info by ID
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} dto.GetSubscriptionResponseDTO
// @Failure 400 {object} dto.SubscriptionResponseDTO
// @Failure 404 {object} dto.SubscriptionResponseDTO
// @Failure 500 {object} dto.SubscriptionResponseDTO
// @Router /subscriptions/{id} [get]
func (h *HandlersSub) GetSubscription(
	ctx *fiber.Ctx,
) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		h.log.Errorw("failed to get subscription id", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid subscription id")
	}

	subscription, err := h.service.GetSubscription(ctx.Context(), id)
	if err != nil {
		h.log.Errorw("failed to get subscription", "error", err)
		return fiber.NewError(fiber.StatusNotFound, "subscription not found")
	}

	response := dto.GetSubscriptionResponseDTO{
		ID:          subscription.ID,
		ServiceName: subscription.ServiceName,
		Price:       subscription.Price,
		UserID:      subscription.UserID,
		DateStart:   subscription.DateStart,
		DateEnd:     subscription.DateEnd,
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

// @Summary Get all subscriptions
// @Description Get list of all subscriptions with pagination
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Param offset query int false "Pagination offset"
// @Param limit query int false "Pagination limit"
// @Success 200 {array} dto.GetSubscriptionResponseDTO
// @Failure 400 {object} dto.SubscriptionResponseDTO
// @Failure 404 {object} dto.SubscriptionResponseDTO
// @Failure 500 {object} dto.SubscriptionResponseDTO
// @Router /subscriptions [get]
func (h *HandlersSub) GetSubscriptions(
	ctx *fiber.Ctx,
) error {
	offset, err := strconv.Atoi(ctx.Query("offset"))
	if err != nil {
		h.log.Errorw("failed to parse offset", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	limit, err := strconv.Atoi(ctx.Query("limit"))
	if err != nil {
		h.log.Errorw("failed to parse limit", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	subscriptions, err := h.service.GetSubscriptions(ctx.Context(), offset, limit)
	if err != nil {
		h.log.Errorw("failed to get subscriptions", "error", err)
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}

	response := make([]dto.GetSubscriptionResponseDTO, 0)
	for _, subscription := range subscriptions {
		response = append(response, dto.GetSubscriptionResponseDTO{
			ID:          subscription.ID,
			UserID:      subscription.UserID,
			ServiceName: subscription.ServiceName,
			Price:       subscription.Price,
			DateStart:   subscription.DateStart,
			DateEnd:     subscription.DateEnd,
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

// @Summary Update subscription
// @Description Update subscription info by ID
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param request body dto.UpdateSubscriptionRequestDTO true "Updated subscription data"
// @Success 200 {object} dto.SubscriptionResponseDTO
// @Failure 400 {object} dto.SubscriptionResponseDTO
// @Failure 404 {object} dto.SubscriptionResponseDTO
// @Failure 500 {object} dto.SubscriptionResponseDTO
// @Router /subscriptions/{id} [put]
func (h *HandlersSub) UpdateSubscription(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		h.log.Errorw("failed to parse subscription id", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid subscription id")
	}

	var req dto.UpdateSubscriptionRequestDTO
	if err = ctx.BodyParser(&req); err != nil {
		h.log.Errorw("failed to parse request body", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "failed to parse request")
	}

	if err = validator.Validate(ctx.Context(), &req); err != nil {
		h.log.Errorw("failed to validate request", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid request")
	}

	parsedStart, err := time.Parse("01-2006", req.DateStart)
	if err != nil {
		h.log.Errorw("failed to parse start date", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid date format, expected MM-YYYY")
	}
	dateStart := time.Date(parsedStart.Year(), parsedStart.Month(), 1, 0, 0, 0, 0, time.UTC)

	parsedEnd, err := time.Parse("01-2006", *req.DateEnd)
	if err != nil {
		h.log.Errorw("failed to parse end date", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid date format, expected MM-YYYY")
	}
	dateEnd := time.Date(parsedEnd.Year(), parsedEnd.Month(), 1, 0, 0, 0, 0, time.UTC)

	subscription := models.Subscription{
		UserID:      req.UserID,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		DateStart:   dateStart,
		DateEnd:     &dateEnd,
	}

	err = h.service.UpdateSubscription(ctx.Context(), subscription, id)
	if err != nil {
		h.log.Errorw("failed to update subscription", "error", err)
		return fiber.NewError(fiber.StatusInternalServerError, "failed to update subscription")
	}

	response := dto.SubscriptionResponseDTO{
		ID:      id,
		Code:    fiber.StatusOK,
		Message: "success",
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

// @Summary Delete subscription
// @Description Delete subscription by ID
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} dto.SubscriptionResponseDTO
// @Failure 400 {object} dto.SubscriptionResponseDTO
// @Failure 404 {object} dto.SubscriptionResponseDTO
// @Failure 500 {object} dto.SubscriptionResponseDTO
// @Router /subscriptions/{id} [delete]
func (h *HandlersSub) DeleteSubscription(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		h.log.Errorw("failed to parse subscription id", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid subscription id")
	}

	err = h.service.DeleteSubscription(ctx.Context(), id)
	if err != nil {
		h.log.Errorw("failed to delete subscription", "error", err)
		return fiber.NewError(fiber.StatusNotFound, "subscription not found")
	}

	response := dto.SubscriptionResponseDTO{
		ID:      id,
		Code:    fiber.StatusOK,
		Message: "success",
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

// @Summary Get total subscription amount
// @Description Get the total cost of all subscriptions for a selected period, with optional filters by user ID and service name.
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Param user_id query string false "User ID (UUID)"
// @Param service_name query string false "Service name (case-insensitive)"
// @Param date_from query string false "Start date of the period in format MM-YYYY (e.g. 07-2025)"
// @Param date_to query string false "End date of the period in format MM-YYYY (e.g. 09-2025)"
// @Success 200 {object} map[string]float64 "Returned total amount"
// @Failure 400 {object} dto.SubscriptionResponseDTO "Invalid input or wrong date format"
// @Failure 500 {object} dto.SubscriptionResponseDTO "Internal server error"
// @Router /subscriptions/total [get]
func (h *HandlersSub) GetTotalAmount(ctx *fiber.Ctx) error {
	userIDStr := ctx.Query("user_id")
	serviceName := ctx.Query("service_name")
	dateFromStr := ctx.Query("date_from")
	dateToStr := ctx.Query("date_to")

	var userID *uuid.UUID
	if userIDStr != "" {
		id, err := uuid.Parse(userIDStr)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid user_id format")
		}
		userID = &id
	}

	var dateFrom, dateTo *time.Time
	layout := "01-2006"

	if dateFromStr != "" {
		parsed, err := time.Parse(layout, dateFromStr)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid date_from format, expected MM-YYYY")
		}
		start := time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, time.UTC)
		dateFrom = &start
	}

	if dateToStr != "" {
		parsed, err := time.Parse(layout, dateToStr)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid date_to format, expected MM-YYYY")
		}
		end := time.Date(parsed.Year(), parsed.Month()+1, 0, 23, 59, 59, 0, time.UTC) // последний день месяца
		dateTo = &end
	}

	total, err := h.service.GetTotalAmount(ctx.Context(), userID, &serviceName, dateFrom, dateTo)
	if err != nil {
		h.log.Errorw("failed to get total amount", "error", err)
		return fiber.NewError(fiber.StatusInternalServerError, "failed to calculate total amount")
	}

	return ctx.JSON(fiber.Map{
		"total_amount": total,
	})
}
