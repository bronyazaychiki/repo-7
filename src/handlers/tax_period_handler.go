package handler

import (
	"net/http"
	"strconv"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/services"

	"github.com/labstack/echo/v4"
)

type TaxPeriodHandler struct {
	service *services.TaxPeriodService
}

func NewTaxPeriodHandler(service *services.TaxPeriodService) *TaxPeriodHandler {
	return &TaxPeriodHandler{service: service}
}

func (h *TaxPeriodHandler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.GET("/code/:code", h.GetByCode)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/occupy", h.OccupyResource)
	g.POST("/:id/release", h.ReleaseResource)
	g.POST("/:id/close", h.Close)
	g.GET("/status/:status", h.ListByStatus)
	g.POST("/check-conflict", h.CheckResourceConflict)
}

func (h *TaxPeriodHandler) Create(c echo.Context) error {
	var req dto.TaxPeriodCreate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	period, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to create tax period",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, dto.BaseResponse{
		Success: true,
		Message: "Tax period created successfully",
		Data:    toTaxPeriodResponse(period),
	})
}

func (h *TaxPeriodHandler) Update(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.TaxPeriodUpdate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	period, err := h.service.Update(uint(id), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to update tax period",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Tax period updated successfully",
		Data:    toTaxPeriodResponse(period),
	})
}

func (h *TaxPeriodHandler) Delete(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	err := h.service.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to delete tax period",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Tax period deleted successfully",
	})
}

func (h *TaxPeriodHandler) GetByID(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	period, err := h.service.GetByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Tax period not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Tax period retrieved successfully",
		Data:    toTaxPeriodResponse(period),
	})
}

func (h *TaxPeriodHandler) GetByCode(c echo.Context) error {
	code := c.Param("code")

	period, err := h.service.GetByCode(code)
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Tax period not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Tax period retrieved successfully",
		Data:    toTaxPeriodResponse(period),
	})
}

func (h *TaxPeriodHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	periods, total, err := h.service.List(page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list tax periods",
			Error:   err.Error(),
		})
	}

	items := make([]dto.TaxPeriodResponse, 0)
	for _, p := range periods {
		items = append(items, toTaxPeriodResponse(&p))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Tax periods retrieved successfully",
		Data:    map[string]interface{}{
			"total":     total,
			"page":      page,
			"page_size": pageSize,
			"items":     items,
		},
	})
}

func (h *TaxPeriodHandler) ListByStatus(c echo.Context) error {
	status := models.TaxPeriodStatus(c.Param("status"))

	periods, err := h.service.ListByStatus(status)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list tax periods by status",
			Error:   err.Error(),
		})
	}

	items := make([]dto.TaxPeriodResponse, 0)
	for _, p := range periods {
		items = append(items, toTaxPeriodResponse(&p))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Tax periods retrieved successfully",
		Data:    items,
	})
}

func (h *TaxPeriodHandler) OccupyResource(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.OccupyResource(uint(id), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to occupy resource",
			Error:   err.Error(),
		})
	}

	period, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Resource occupied successfully",
		Data:    toTaxPeriodResponse(period),
	})
}

func (h *TaxPeriodHandler) ReleaseResource(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.ReleaseResource(uint(id), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to release resource",
			Error:   err.Error(),
		})
	}

	period, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Resource released successfully",
		Data:    toTaxPeriodResponse(period),
	})
}

func (h *TaxPeriodHandler) Close(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.Close(uint(id), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to close tax period",
			Error:   err.Error(),
		})
	}

	period, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Tax period closed successfully",
		Data:    toTaxPeriodResponse(period),
	})
}

func (h *TaxPeriodHandler) CheckResourceConflict(c echo.Context) error {
	var req struct {
		StartTime string `json:"start_time"`
		EndTime   string `json:"end_time"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	start, err := parseTime(req.StartTime)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid start time format",
			Error:   err.Error(),
		})
	}

	end, err := parseTime(req.EndTime)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid end time format",
			Error:   err.Error(),
		})
	}

	result, err := h.service.CheckResourceConflict(start, end)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to check resource conflict",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Resource conflict check completed",
		Data:    result,
	})
}

func toTaxPeriodResponse(period *models.TaxPeriod) dto.TaxPeriodResponse {
	return dto.TaxPeriodResponse{
		ID:           period.ID,
		Code:         period.Code,
		Name:         period.Name,
		Status:       string(period.Status),
		Owner:        period.Owner,
		PeriodStart:  period.PeriodStart,
		PeriodEnd:    period.PeriodEnd,
		InputList:    period.InputList,
		Remark:       period.Remark,
		ResourceLock: period.ResourceLock,
		CreatedAt:    period.CreatedAt,
		UpdatedAt:    period.UpdatedAt,
	}
}