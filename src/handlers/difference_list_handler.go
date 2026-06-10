package handler

import (
	"net/http"
	"strconv"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/services"

	"github.com/labstack/echo/v4"
)

type DifferenceListHandler struct {
	service *services.DifferenceListService
}

func NewDifferenceListHandler(service *services.DifferenceListService) *DifferenceListHandler {
	return &DifferenceListHandler{service: service}
}

func (h *DifferenceListHandler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.GET("/code/:code", h.GetByCode)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/resolve", h.Resolve)
	g.POST("/:id/close", h.Close)
	g.POST("/trace", h.Trace)
	g.GET("/package/:package_id", h.ListByPackageID)
	g.GET("/status/:status", h.ListByStatus)
	g.GET("/close-rate", h.GetCloseRateBreakdown)
}

func (h *DifferenceListHandler) Create(c echo.Context) error {
	var req dto.DifferenceListCreate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	diff, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to create difference list",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, dto.BaseResponse{
		Success: true,
		Message: "Difference list created successfully",
		Data:    toDifferenceListResponse(diff),
	})
}

func (h *DifferenceListHandler) Update(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.DifferenceListUpdate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	diff, err := h.service.Update(uint(id), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to update difference list",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Difference list updated successfully",
		Data:    toDifferenceListResponse(diff),
	})
}

func (h *DifferenceListHandler) Delete(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	err := h.service.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to delete difference list",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Difference list deleted successfully",
	})
}

func (h *DifferenceListHandler) GetByID(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	diff, err := h.service.GetByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Difference list not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Difference list retrieved successfully",
		Data:    toDifferenceListResponse(diff),
	})
}

func (h *DifferenceListHandler) GetByCode(c echo.Context) error {
	code := c.Param("code")

	diff, err := h.service.GetByCode(code)
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Difference list not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Difference list retrieved successfully",
		Data:    toDifferenceListResponse(diff),
	})
}

func (h *DifferenceListHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	diffs, total, err := h.service.List(page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list difference lists",
			Error:   err.Error(),
		})
	}

	items := make([]dto.DifferenceListResponse, 0)
	for _, d := range diffs {
		items = append(items, toDifferenceListResponse(&d))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Difference lists retrieved successfully",
		Data:    map[string]interface{}{
			"total":     total,
			"page":      page,
			"page_size": pageSize,
			"items":     items,
		},
	})
}

func (h *DifferenceListHandler) Resolve(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req struct {
		CloseType string `json:"close_type"`
		Operator  string `json:"operator"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	closeType := models.CloseTypeNormal
	if req.CloseType != "" {
		closeType = models.DifferenceCloseType(req.CloseType)
	}

	err := h.service.Resolve(uint(id), closeType, req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to resolve difference list",
			Error:   err.Error(),
		})
	}

	diff, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Difference list resolved successfully",
		Data:    toDifferenceListResponse(diff),
	})
}

func (h *DifferenceListHandler) Close(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.Close(uint(id), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to close difference list",
			Error:   err.Error(),
		})
	}

	diff, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Difference list closed successfully",
		Data:    toDifferenceListResponse(diff),
	})
}

func (h *DifferenceListHandler) Trace(c echo.Context) error {
	var req dto.DifferenceTraceRequest
	if err := c.Bind(&req); err != nil {
		req = dto.DifferenceTraceRequest{}
	}

	result, err := h.service.Trace(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to trace difference lists",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Difference list trace completed",
		Data:    result,
	})
}

func (h *DifferenceListHandler) ListByPackageID(c echo.Context) error {
	packageID, _ := strconv.ParseUint(c.Param("package_id"), 10, 32)

	diffs, err := h.service.ListByPackageID(uint(packageID))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list difference lists by package",
			Error:   err.Error(),
		})
	}

	items := make([]dto.DifferenceListResponse, 0)
	for _, d := range diffs {
		items = append(items, toDifferenceListResponse(&d))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Difference lists retrieved successfully",
		Data:    items,
	})
}

func (h *DifferenceListHandler) ListByStatus(c echo.Context) error {
	status := models.DifferenceListStatus(c.Param("status"))

	diffs, err := h.service.ListByStatus(status)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list difference lists by status",
			Error:   err.Error(),
		})
	}

	items := make([]dto.DifferenceListResponse, 0)
	for _, d := range diffs {
		items = append(items, toDifferenceListResponse(&d))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Difference lists retrieved successfully",
		Data:    items,
	})
}

func (h *DifferenceListHandler) GetCloseRateBreakdown(c echo.Context) error {
	breakdown, err := h.service.GetCloseRateBreakdown()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to get close rate breakdown",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Close rate breakdown retrieved successfully",
		Data:    breakdown,
	})
}

func toDifferenceListResponse(diff *models.DifferenceList) dto.DifferenceListResponse {
	return dto.DifferenceListResponse{
		ID:              diff.ID,
		Code:            diff.Code,
		Name:            diff.Name,
		Status:          string(diff.Status),
		Owner:           diff.Owner,
		DifferenceType:  diff.DifferenceType,
		DifferenceValue: diff.DifferenceValue,
		CloseType:       string(diff.CloseType),
		AttachmentPack:  diff.AttachmentPack,
		Remark:          diff.Remark,
		PackageID:       diff.PackageID,
		ResolvedAt:      diff.ResolvedAt,
		CreatedAt:       diff.CreatedAt,
		UpdatedAt:       diff.UpdatedAt,
	}
}