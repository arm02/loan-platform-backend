package http

import (
	"errors"
	"strconv"

	"arm02.github.io/loan-platform-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

type LoanHandler struct {
	service domain.LoanService
}

func NewLoanHandler(service domain.LoanService) *LoanHandler {
	return &LoanHandler{service: service}
}

func (h *LoanHandler) CreateLoan(c *fiber.Ctx) error {
	var req struct {
		UserID uint    `json:"user_id"`
		Amount float64 `json:"amount"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	loan, err := h.service.CreateLoan(c.Context(), req.UserID, req.Amount)

	if err != nil {
		if errors.Is(err, domain.ErrInvalidAmount) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Internal Server Error"})
	}

	return domain.SuccessResponse(c, fiber.StatusCreated, loan)
}

func (h *LoanHandler) GetLoan(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	loan, err := h.service.GetLoanByID(c.Context(), uint(id))

	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "loan not found"})
	}

	return domain.SuccessResponse(c, fiber.StatusOK, loan)
}

func (h *LoanHandler) GetLoans(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	loans, total, err := h.service.GetLoans(c.Context(), page, limit)
	if err != nil {
		return domain.ErrorResponse(c, fiber.StatusInternalServerError, err)
	}

	return domain.SuccessResponse(c, fiber.StatusOK, fiber.Map{
		"items": loans,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}
