package handler

import (
	"net/http"
	"strconv"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/services"

	"github.com/labstack/echo/v4"
)

type InvoiceSummaryHandler struct {
	service *services.InvoiceSummaryService
}

func NewInvoiceSummaryHandler(service *services.InvoiceSummaryService) *InvoiceSummaryHandler {
	return &InvoiceSummaryHandler{service: service}
}

func (h *InvoiceSummaryHandler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.GET("/code/:code", h.GetByCode)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/status", h.TransitionStatus)
	g.GET("/:id/history", h.GetHistory)
	g.GET("/package/:package_id", h.ListByPackageID)
	g.GET("/status/:status", h.ListByStatus)
}

func (h *InvoiceSummaryHandler) Create(c echo.Context) error {
	var req dto.InvoiceSummaryCreate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	invoice, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to create invoice summary",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, dto.BaseResponse{
		Success: true,
		Message: "Invoice summary created successfully",
		Data:    toInvoiceSummaryResponse(invoice),
	})
}

func (h *InvoiceSummaryHandler) Update(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.InvoiceSummaryUpdate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	invoice, err := h.service.Update(uint(id), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to update invoice summary",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Invoice summary updated successfully",
		Data:    toInvoiceSummaryResponse(invoice),
	})
}

func (h *InvoiceSummaryHandler) Delete(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	err := h.service.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to delete invoice summary",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Invoice summary deleted successfully",
	})
}

func (h *InvoiceSummaryHandler) GetByID(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	invoice, err := h.service.GetByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Invoice summary not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Invoice summary retrieved successfully",
		Data:    toInvoiceSummaryResponse(invoice),
	})
}

func (h *InvoiceSummaryHandler) GetByCode(c echo.Context) error {
	code := c.Param("code")

	invoice, err := h.service.GetByCode(code)
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Invoice summary not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Invoice summary retrieved successfully",
		Data:    toInvoiceSummaryResponse(invoice),
	})
}

func (h *InvoiceSummaryHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	invoices, total, err := h.service.List(page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list invoice summaries",
			Error:   err.Error(),
		})
	}

	items := make([]dto.InvoiceSummaryResponse, 0)
	for _, inv := range invoices {
		items = append(items, toInvoiceSummaryResponse(&inv))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Invoice summaries retrieved successfully",
		Data:    map[string]interface{}{
			"total":     total,
			"page":      page,
			"page_size": pageSize,
			"items":     items,
		},
	})
}

func (h *InvoiceSummaryHandler) ListByPackageID(c echo.Context) error {
	packageID, _ := strconv.ParseUint(c.Param("package_id"), 10, 32)

	invoices, err := h.service.ListByPackageID(uint(packageID))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list invoice summaries by package",
			Error:   err.Error(),
		})
	}

	items := make([]dto.InvoiceSummaryResponse, 0)
	for _, inv := range invoices {
		items = append(items, toInvoiceSummaryResponse(&inv))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Invoice summaries retrieved successfully",
		Data:    items,
	})
}

func (h *InvoiceSummaryHandler) ListByStatus(c echo.Context) error {
	status := models.InvoiceSummaryStatus(c.Param("status"))

	invoices, err := h.service.ListByStatus(status)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list invoice summaries by status",
			Error:   err.Error(),
		})
	}

	items := make([]dto.InvoiceSummaryResponse, 0)
	for _, inv := range invoices {
		items = append(items, toInvoiceSummaryResponse(&inv))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Invoice summaries retrieved successfully",
		Data:    items,
	})
}

func (h *InvoiceSummaryHandler) TransitionStatus(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	err := h.service.TransitionStatus(uint(id), models.InvoiceSummaryStatus(req.ToStatus), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to transition status",
			Error:   err.Error(),
		})
	}

	invoice, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Status transitioned successfully",
		Data:    toInvoiceSummaryResponse(invoice),
	})
}

func (h *InvoiceSummaryHandler) GetHistory(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	history, err := h.service.GetOperationHistory(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to get operation history",
			Error:   err.Error(),
		})
	}

	items := make([]dto.OperationHistoryItem, 0)
	for _, h := range history {
		items = append(items, dto.OperationHistoryItem{
			ID:         h.ID,
			Entity:     h.Entity,
			EntityID:   h.EntityID,
			Action:     h.Action,
			FromStatus: h.FromStatus,
			ToStatus:   h.ToStatus,
			Operator:   h.Operator,
			CreatedAt:  h.CreatedAt,
			Remark:     h.Remark,
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Operation history retrieved successfully",
		Data:    items,
	})
}

func toInvoiceSummaryResponse(invoice *models.InvoiceSummary) dto.InvoiceSummaryResponse {
	return dto.InvoiceSummaryResponse{
		ID:            invoice.ID,
		Code:          invoice.Code,
		Name:          invoice.Name,
		Status:        string(invoice.Status),
		Owner:         invoice.Owner,
		OutputSummary: invoice.OutputSummary,
		InputSummary:  invoice.InputSummary,
		TotalAmount:   invoice.TotalAmount,
		Remark:        invoice.Remark,
		PackageID:     invoice.PackageID,
		CreatedAt:     invoice.CreatedAt,
		UpdatedAt:     invoice.UpdatedAt,
	}
}