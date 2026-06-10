package handler

import (
	"net/http"
	"strconv"
	"time"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/services"

	"github.com/labstack/echo/v4"
)

type CaliberDescriptionHandler struct {
	service *services.CaliberDescriptionService
}

func NewCaliberDescriptionHandler(service *services.CaliberDescriptionService) *CaliberDescriptionHandler {
	return &CaliberDescriptionHandler{service: service}
}

func (h *CaliberDescriptionHandler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.GET("/code/:code", h.GetByCode)
	g.POST("", h.Create)
	g.POST("/batch-import", h.BatchImport)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/status", h.TransitionStatus)
	g.GET("/:id/check-mismatch", h.CheckPeriodMismatch)
	g.GET("/package/:package_id", h.ListByPackageID)
	g.GET("/period/:period_id", h.ListByPeriodID)
}

func (h *CaliberDescriptionHandler) Create(c echo.Context) error {
	var req dto.CaliberDescriptionCreate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	caliber, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to create caliber description",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, dto.BaseResponse{
		Success: true,
		Message: "Caliber description created successfully",
		Data:    toCaliberDescriptionResponse(caliber),
	})
}

func (h *CaliberDescriptionHandler) BatchImport(c echo.Context) error {
	var req dto.CaliberImportRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	result, err := h.service.BatchImport(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to batch import caliber descriptions",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Batch import completed",
		Data:    result,
	})
}

func (h *CaliberDescriptionHandler) Update(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.CaliberDescriptionUpdate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	caliber, err := h.service.Update(uint(id), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to update caliber description",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Caliber description updated successfully",
		Data:    toCaliberDescriptionResponse(caliber),
	})
}

func (h *CaliberDescriptionHandler) Delete(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	err := h.service.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to delete caliber description",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Caliber description deleted successfully",
	})
}

func (h *CaliberDescriptionHandler) GetByID(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	caliber, err := h.service.GetByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Caliber description not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Caliber description retrieved successfully",
		Data:    toCaliberDescriptionResponse(caliber),
	})
}

func (h *CaliberDescriptionHandler) GetByCode(c echo.Context) error {
	code := c.Param("code")

	caliber, err := h.service.GetByCode(code)
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Caliber description not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Caliber description retrieved successfully",
		Data:    toCaliberDescriptionResponse(caliber),
	})
}

func (h *CaliberDescriptionHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	calibers, total, err := h.service.List(page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list caliber descriptions",
			Error:   err.Error(),
		})
	}

	items := make([]dto.CaliberDescriptionResponse, 0)
	for _, cal := range calibers {
		items = append(items, toCaliberDescriptionResponse(&cal))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Caliber descriptions retrieved successfully",
		Data:    map[string]interface{}{
			"total":     total,
			"page":      page,
			"page_size": pageSize,
			"items":     items,
		},
	})
}

func (h *CaliberDescriptionHandler) TransitionStatus(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	err := h.service.TransitionStatus(uint(id), models.CaliberDescriptionStatus(req.ToStatus), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to transition status",
			Error:   err.Error(),
		})
	}

	caliber, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Status transitioned successfully",
		Data:    toCaliberDescriptionResponse(caliber),
	})
}

func (h *CaliberDescriptionHandler) CheckPeriodMismatch(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	result, err := h.service.CheckPeriodMismatch(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to check period mismatch",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Period mismatch check completed",
		Data:    result,
	})
}

func (h *CaliberDescriptionHandler) ListByPackageID(c echo.Context) error {
	packageID, _ := strconv.ParseUint(c.Param("package_id"), 10, 32)

	calibers, err := h.service.repo.FindByPackageID(uint(packageID))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list caliber descriptions by package",
			Error:   err.Error(),
		})
	}

	items := make([]dto.CaliberDescriptionResponse, 0)
	for _, cal := range calibers {
		items = append(items, toCaliberDescriptionResponse(&cal))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Caliber descriptions retrieved successfully",
		Data:    items,
	})
}

func (h *CaliberDescriptionHandler) ListByPeriodID(c echo.Context) error {
	periodID, _ := strconv.ParseUint(c.Param("period_id"), 10, 32)

	calibers, err := h.service.repo.FindByPeriodID(uint(periodID))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list caliber descriptions by period",
			Error:   err.Error(),
		})
	}

	items := make([]dto.CaliberDescriptionResponse, 0)
	for _, cal := range calibers {
		items = append(items, toCaliberDescriptionResponse(&cal))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Caliber descriptions retrieved successfully",
		Data:    items,
	})
}

func toCaliberDescriptionResponse(caliber *models.CaliberDescription) dto.CaliberDescriptionResponse {
	return dto.CaliberDescriptionResponse{
		ID:             caliber.ID,
		Code:           caliber.Code,
		Name:           caliber.Name,
		Status:         string(caliber.Status),
		Owner:          caliber.Owner,
		CaliberContent: caliber.CaliberContent,
		MatchRule:      caliber.MatchRule,
		Remark:         caliber.Remark,
		PackageID:      caliber.PackageID,
		PeriodID:       caliber.PeriodID,
		CreatedAt:      caliber.CreatedAt,
		UpdatedAt:      caliber.UpdatedAt,
	}
}

func parseTime(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s)
}