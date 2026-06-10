package handler

import (
	"net/http"
	"strconv"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/services"

	"github.com/labstack/echo/v4"
)

type ExceptionEventHandler struct {
	service *services.ExceptionEventService
}

func NewExceptionEventHandler(service *services.ExceptionEventService) *ExceptionEventHandler {
	return &ExceptionEventHandler{service: service}
}

func (h *ExceptionEventHandler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.GET("/code/:code", h.GetByCode)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/handle", h.StartHandling)
	g.POST("/:id/resolve", h.Resolve)
	g.POST("/:id/close", h.Close)
	g.POST("/:id/force-close", h.ForceClose)
	g.GET("/:id/history", h.GetHistory)
	g.GET("/package/:package_id", h.ListByPackageID)
	g.GET("/status/:status", h.ListByStatus)
	g.GET("/type/:type", h.ListByEventType)
	g.GET("/priority/:priority", h.ListByPriority)
	g.GET("/high-risk", h.ListHighRisk)
}

func (h *ExceptionEventHandler) Create(c echo.Context) error {
	var req dto.ExceptionEventCreate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	event, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to create exception event",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, dto.BaseResponse{
		Success: true,
		Message: "Exception event created successfully",
		Data:    toExceptionEventResponse(event),
	})
}

func (h *ExceptionEventHandler) Update(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.ExceptionEventUpdate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	event, err := h.service.Update(uint(id), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to update exception event",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception event updated successfully",
		Data:    toExceptionEventResponse(event),
	})
}

func (h *ExceptionEventHandler) Delete(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	err := h.service.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to delete exception event",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception event deleted successfully",
	})
}

func (h *ExceptionEventHandler) GetByID(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	event, err := h.service.GetByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Exception event not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception event retrieved successfully",
		Data:    toExceptionEventResponse(event),
	})
}

func (h *ExceptionEventHandler) GetByCode(c echo.Context) error {
	code := c.Param("code")

	event, err := h.service.GetByCode(code)
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Exception event not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception event retrieved successfully",
		Data:    toExceptionEventResponse(event),
	})
}

func (h *ExceptionEventHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	events, total, err := h.service.List(page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list exception events",
			Error:   err.Error(),
		})
	}

	items := make([]dto.ExceptionEventResponse, 0)
	for _, e := range events {
		items = append(items, toExceptionEventResponse(&e))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception events retrieved successfully",
		Data:    map[string]interface{}{
			"total":     total,
			"page":      page,
			"page_size": pageSize,
			"items":     items,
		},
	})
}

func (h *ExceptionEventHandler) StartHandling(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.StartHandling(uint(id), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to start handling exception",
			Error:   err.Error(),
		})
	}

	event, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception handling started successfully",
		Data:    toExceptionEventResponse(event),
	})
}

func (h *ExceptionEventHandler) Resolve(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.Resolve(uint(id), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to resolve exception",
			Error:   err.Error(),
		})
	}

	event, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception resolved successfully",
		Data:    toExceptionEventResponse(event),
	})
}

func (h *ExceptionEventHandler) Close(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.ExceptionCloseRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	err := h.service.Close(uint(id), &req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to close exception",
			Error:   err.Error(),
		})
	}

	event, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception closed successfully",
		Data:    toExceptionEventResponse(event),
	})
}

func (h *ExceptionEventHandler) ForceClose(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.ExceptionCloseRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	err := h.service.ForceClose(uint(id), &req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to force close exception",
			Error:   err.Error(),
		})
	}

	event, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception force closed successfully",
		Data:    toExceptionEventResponse(event),
	})
}

func (h *ExceptionEventHandler) GetHistory(c echo.Context) error {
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

func (h *ExceptionEventHandler) ListByPackageID(c echo.Context) error {
	packageID, _ := strconv.ParseUint(c.Param("package_id"), 10, 32)

	events, err := h.service.ListByPackageID(uint(packageID))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list exception events by package",
			Error:   err.Error(),
		})
	}

	items := make([]dto.ExceptionEventResponse, 0)
	for _, e := range events {
		items = append(items, toExceptionEventResponse(&e))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception events retrieved successfully",
		Data:    items,
	})
}

func (h *ExceptionEventHandler) ListByStatus(c echo.Context) error {
	status := models.ExceptionEventStatus(c.Param("status"))

	events, err := h.service.ListByStatus(status)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list exception events by status",
			Error:   err.Error(),
		})
	}

	items := make([]dto.ExceptionEventResponse, 0)
	for _, e := range events {
		items = append(items, toExceptionEventResponse(&e))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception events retrieved successfully",
		Data:    items,
	})
}

func (h *ExceptionEventHandler) ListByEventType(c echo.Context) error {
	eventType := models.ExceptionEventType(c.Param("type"))

	events, err := h.service.ListByEventType(eventType)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list exception events by type",
			Error:   err.Error(),
		})
	}

	items := make([]dto.ExceptionEventResponse, 0)
	for _, e := range events {
		items = append(items, toExceptionEventResponse(&e))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception events retrieved successfully",
		Data:    items,
	})
}

func (h *ExceptionEventHandler) ListByPriority(c echo.Context) error {
	priority := models.ExceptionPriority(c.Param("priority"))

	events, err := h.service.ListByPriority(priority)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list exception events by priority",
			Error:   err.Error(),
		})
	}

	items := make([]dto.ExceptionEventResponse, 0)
	for _, e := range events {
		items = append(items, toExceptionEventResponse(&e))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Exception events retrieved successfully",
		Data:    items,
	})
}

func (h *ExceptionEventHandler) ListHighRisk(c echo.Context) error {
	minRiskLevel, _ := strconv.Atoi(c.QueryParam("min_level"))
	if minRiskLevel < 1 {
		minRiskLevel = 3
	}

	events, err := h.service.ListHighRisk(minRiskLevel)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list high risk exception events",
			Error:   err.Error(),
		})
	}

	items := make([]dto.ExceptionEventResponse, 0)
	for _, e := range events {
		items = append(items, toExceptionEventResponse(&e))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "High risk exception events retrieved successfully",
		Data:    items,
	})
}

func toExceptionEventResponse(event *models.ExceptionEvent) dto.ExceptionEventResponse {
	return dto.ExceptionEventResponse{
		ID:              event.ID,
		Code:            event.Code,
		Name:            event.Name,
		Status:          string(event.Status),
		Owner:           event.Owner,
		EventType:       string(event.EventType),
		Priority:        string(event.Priority),
		CaliberNote:     event.CaliberNote,
		RiskLevel:       event.RiskLevel,
		RiskExplanation: event.RiskExplanation,
		ResolvedAt:      event.ResolvedAt,
		Remark:          event.Remark,
		PackageID:       event.PackageID,
		AttachmentID:    event.AttachmentID,
		CreatedAt:       event.CreatedAt,
		UpdatedAt:       event.UpdatedAt,
	}
}