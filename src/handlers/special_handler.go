package handler

import (
	"net/http"
	"time"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/services"

	"github.com/labstack/echo/v4"
)

type CompletenessHandler struct {
	service *services.CompletenessService
}

func NewCompletenessHandler(service *services.CompletenessService) *CompletenessHandler {
	return &CompletenessHandler{service: service}
}

func (h *CompletenessHandler) RegisterRoutes(g *echo.Group) {
	g.POST("/calculate", h.Calculate)
	g.POST("/batch-recalculate", h.BatchRecalculate)
}

func (h *CompletenessHandler) Calculate(c echo.Context) error {
	var req dto.CompletenessCalculateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	result, err := h.service.CalculateCompleteness(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to calculate completeness",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Completeness calculated successfully",
		Data:    result,
	})
}

func (h *CompletenessHandler) BatchRecalculate(c echo.Context) error {
	var req dto.BatchRecalculateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	result, err := h.service.BatchRecalculate(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to batch recalculate",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Batch recalculation completed",
		Data:    result,
	})
}

type StatisticsHandler struct {
	service *services.StatisticsService
}

func NewStatisticsHandler(service *services.StatisticsService) *StatisticsHandler {
	return &StatisticsHandler{service: service}
}

func (h *StatisticsHandler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.GetStatistics)
	g.GET("/summary", h.GetSummary)
	g.GET("/by-date", h.GetByDateRange)
	g.GET("/by-role/:role", h.GetByRole)
	g.GET("/by-type/:type", h.GetByExceptionType)
}

func (h *StatisticsHandler) GetStatistics(c echo.Context) error {
	var req dto.StatisticsRequest
	if err := c.Bind(&req); err != nil {
		req = dto.StatisticsRequest{}
	}

	result, err := h.service.GetStatistics(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to get statistics",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Statistics retrieved successfully",
		Data:    result,
	})
}

func (h *StatisticsHandler) GetSummary(c echo.Context) error {
	result, err := h.service.GetSummary()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to get statistics summary",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Statistics summary retrieved successfully",
		Data:    result,
	})
}

func (h *StatisticsHandler) GetByDateRange(c echo.Context) error {
	startStr := c.QueryParam("start")
	endStr := c.QueryParam("end")

	start, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid start time format",
			Error:   err.Error(),
		})
	}

	end, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid end time format",
			Error:   err.Error(),
		})
	}

	result, err := h.service.GetStatisticsByDateRange(start, end)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to get statistics by date range",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Statistics by date range retrieved successfully",
		Data:    result,
	})
}

func (h *StatisticsHandler) GetByRole(c echo.Context) error {
	role := c.Param("role")

	result, err := h.service.GetStatisticsByRole(role)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to get statistics by role",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Statistics by role retrieved successfully",
		Data:    result,
	})
}

func (h *StatisticsHandler) GetByExceptionType(c echo.Context) error {
	exceptionType := c.Param("type")

	result, err := h.service.GetStatisticsByExceptionType(exceptionType)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to get statistics by exception type",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Statistics by exception type retrieved successfully",
		Data:    result,
	})
}

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.Check)
}

func (h *HealthHandler) Check(c echo.Context) error {
	return c.JSON(http.StatusOK, dto.HealthCheckResponse{
		Status:    "healthy",
		Timestamp: time.Now().Format(time.RFC3339),
		Database:  "connected",
	})
}

type ArchiveHandler struct {
	packageSvc *services.DeclarationPackageService
}

func NewArchiveHandler(packageSvc *services.DeclarationPackageService) *ArchiveHandler {
	return &ArchiveHandler{packageSvc: packageSvc}
}

func (h *ArchiveHandler) RegisterRoutes(g *echo.Group) {
	g.POST("/snapshot", h.CreateSnapshot)
}

func (h *ArchiveHandler) CreateSnapshot(c echo.Context) error {
	var req dto.ArchiveSnapshotRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	pkg, err := h.packageSvc.GetByID(req.PackageID)
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Package not found",
			Error:   err.Error(),
		})
	}

	if pkg.Status != models.StatusClosed {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Package must be closed before archiving",
		})
	}

	err = h.packageSvc.TransitionStatus(req.PackageID, &dto.StatusTransitionRequest{
		ToStatus: string(models.StatusArchived),
		Operator: req.Operator,
		Remark:   req.Remark,
	})
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to archive package",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Archive snapshot created successfully",
		Data: dto.ArchiveSnapshotResponse{
			PackageID:    req.PackageID,
			PackageCode:  pkg.Code,
			SnapshotTime: time.Now(),
			Operator:     req.Operator,
			Status:       string(models.StatusArchived),
		},
	})
}