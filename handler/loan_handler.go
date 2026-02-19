package handler

import (
	"errors"

	"github.com/banking-superapp/loans-service/model"
	"github.com/banking-superapp/loans-service/service"
	"github.com/gofiber/fiber/v2"
)

type LoanHandler struct {
	svc service.LoanService
}

func NewLoanHandler(svc service.LoanService) *LoanHandler {
	return &LoanHandler{svc: svc}
}

func (h *LoanHandler) GetOffers(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	offers, err := h.svc.GetOffers(c.Context(), userID)
	if err != nil {
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}
	return respond(c, fiber.StatusOK, offers, "")
}

func (h *LoanHandler) ApplyLoan(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	var req model.ApplyLoanRequest
	if err := c.BodyParser(&req); err != nil {
		return respond(c, fiber.StatusBadRequest, nil, "invalid request body")
	}
	loan, err := h.svc.ApplyLoan(c.Context(), userID, &req)
	if err != nil {
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}
	return respond(c, fiber.StatusCreated, loan, "")
}

func (h *LoanHandler) UploadDocument(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	var req model.UploadDocumentRequest
	if err := c.BodyParser(&req); err != nil {
		return respond(c, fiber.StatusBadRequest, nil, "invalid request body")
	}
	req.LoanID = c.Params("id")
	doc, err := h.svc.UploadDocument(c.Context(), userID, &req)
	if err != nil {
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}
	return respond(c, fiber.StatusCreated, doc, "")
}

func (h *LoanHandler) GetLoans(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	loans, err := h.svc.GetLoans(c.Context(), userID)
	if err != nil {
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}
	return respond(c, fiber.StatusOK, loans, "")
}

func (h *LoanHandler) GetLoan(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	loanID := c.Params("id")
	loan, err := h.svc.GetLoan(c.Context(), userID, loanID)
	if err != nil {
		if errors.Is(err, service.ErrLoanNotFound) {
			return respond(c, fiber.StatusNotFound, nil, "loan not found")
		}
		if errors.Is(err, service.ErrUnauthorized) {
			return respond(c, fiber.StatusForbidden, nil, "forbidden")
		}
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}
	return respond(c, fiber.StatusOK, loan, "")
}

func (h *LoanHandler) GetEMISchedule(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	loanID := c.Params("id")
	schedule, err := h.svc.GetEMISchedule(c.Context(), userID, loanID)
	if err != nil {
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}
	return respond(c, fiber.StatusOK, schedule, "")
}

func (h *LoanHandler) Foreclose(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	loanID := c.Params("id")
	result, err := h.svc.Foreclose(c.Context(), userID, loanID)
	if err != nil {
		if errors.Is(err, service.ErrLoanNotFound) {
			return respond(c, fiber.StatusNotFound, nil, "loan not found")
		}
		if errors.Is(err, service.ErrInvalidLoan) {
			return respond(c, fiber.StatusBadRequest, nil, err.Error())
		}
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}
	return respond(c, fiber.StatusOK, result, "")
}

func respond(c *fiber.Ctx, status int, data interface{}, errMsg string) error {
	if errMsg != "" {
		return c.Status(status).JSON(fiber.Map{"success": false, "error": errMsg})
	}
	return c.Status(status).JSON(fiber.Map{"success": true, "data": data})
}
