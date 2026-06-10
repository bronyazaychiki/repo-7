package handler

import (
	"net/http"
	"strconv"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/services"

	"github.com/labstack/echo/v4"
)

type SubmissionRecordHandler struct {
	service *services.SubmissionRecordService
}

func NewSubmissionRecordHandler(service *services.SubmissionRecordService) *SubmissionRecordHandler {
	return &SubmissionRecordHandler{service: service}
}

func (h *SubmissionRecordHandler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/submit", h.Submit)
	g.POST("/:id/accept", h.Accept)
	g.POST("/:id/reject", h.Reject)
	g.GET("/package/:package_id", h.ListByPackageID)
}

func (h *SubmissionRecordHandler) Create(c echo.Context) error {
	var req dto.SubmissionRecordCreate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	record, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to create submission record",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, dto.BaseResponse{
		Success: true,
		Message: "Submission record created successfully",
		Data:    toSubmissionRecordResponse(record),
	})
}

func (h *SubmissionRecordHandler) Update(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.SubmissionRecordUpdate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	record, err := h.service.Update(uint(id), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to update submission record",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Submission record updated successfully",
		Data:    toSubmissionRecordResponse(record),
	})
}

func (h *SubmissionRecordHandler) Delete(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	err := h.service.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to delete submission record",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Submission record deleted successfully",
	})
}

func (h *SubmissionRecordHandler) GetByID(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	record, err := h.service.GetByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Submission record not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Submission record retrieved successfully",
		Data:    toSubmissionRecordResponse(record),
	})
}

func (h *SubmissionRecordHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	records, total, err := h.service.List(page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list submission records",
			Error:   err.Error(),
		})
	}

	items := make([]dto.SubmissionRecordResponse, 0)
	for _, r := range records {
		items = append(items, toSubmissionRecordResponse(&r))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Submission records retrieved successfully",
		Data:    map[string]interface{}{
			"total":     total,
			"page":      page,
			"page_size": pageSize,
			"items":     items,
		},
	})
}

func (h *SubmissionRecordHandler) Submit(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.Submit(uint(id), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to submit record",
			Error:   err.Error(),
		})
	}

	record, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Submission record submitted successfully",
		Data:    toSubmissionRecordResponse(record),
	})
}

func (h *SubmissionRecordHandler) Accept(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.Accept(uint(id), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to accept record",
			Error:   err.Error(),
		})
	}

	record, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Submission record accepted successfully",
		Data:    toSubmissionRecordResponse(record),
	})
}

func (h *SubmissionRecordHandler) Reject(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req struct {
		Operator string `json:"operator"`
		Remark   string `json:"remark"`
	}
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.Reject(uint(id), req.Operator, req.Remark)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to reject record",
			Error:   err.Error(),
		})
	}

	record, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Submission record rejected successfully",
		Data:    toSubmissionRecordResponse(record),
	})
}

func (h *SubmissionRecordHandler) ListByPackageID(c echo.Context) error {
	packageID, _ := strconv.ParseUint(c.Param("package_id"), 10, 32)

	records, err := h.service.ListByPackageID(uint(packageID))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list submission records by package",
			Error:   err.Error(),
		})
	}

	items := make([]dto.SubmissionRecordResponse, 0)
	for _, r := range records {
		items = append(items, toSubmissionRecordResponse(&r))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Submission records retrieved successfully",
		Data:    items,
	})
}

func toSubmissionRecordResponse(record *models.SubmissionRecord) dto.SubmissionRecordResponse {
	return dto.SubmissionRecordResponse{
		ID:            record.ID,
		Code:          record.Code,
		Name:          record.Name,
		Status:        string(record.Status),
		Owner:         record.Owner,
		OutputSummary: record.OutputSummary,
		SubmittedAt:   record.SubmittedAt,
		Remark:        record.Remark,
		PackageID:     record.PackageID,
		CreatedAt:     record.CreatedAt,
		UpdatedAt:     record.UpdatedAt,
	}
}

type ProcessRecordHandler struct {
	service *services.ProcessRecordService
}

func NewProcessRecordHandler(service *services.ProcessRecordService) *ProcessRecordHandler {
	return &ProcessRecordHandler{service: service}
}

func (h *ProcessRecordHandler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/start", h.StartProcessing)
	g.POST("/:id/complete", h.Complete)
	g.POST("/:id/fail", h.Fail)
	g.GET("/package/:package_id", h.ListByPackageID)
}

func (h *ProcessRecordHandler) Create(c echo.Context) error {
	var req dto.ProcessRecordCreate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	record, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to create process record",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, dto.BaseResponse{
		Success: true,
		Message: "Process record created successfully",
		Data:    toProcessRecordResponse(record),
	})
}

func (h *ProcessRecordHandler) Update(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.ProcessRecordUpdate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	record, err := h.service.Update(uint(id), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to update process record",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Process record updated successfully",
		Data:    toProcessRecordResponse(record),
	})
}

func (h *ProcessRecordHandler) Delete(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	err := h.service.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to delete process record",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Process record deleted successfully",
	})
}

func (h *ProcessRecordHandler) GetByID(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	record, err := h.service.GetByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Process record not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Process record retrieved successfully",
		Data:    toProcessRecordResponse(record),
	})
}

func (h *ProcessRecordHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	records, total, err := h.service.List(page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list process records",
			Error:   err.Error(),
		})
	}

	items := make([]dto.ProcessRecordResponse, 0)
	for _, r := range records {
		items = append(items, toProcessRecordResponse(&r))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Process records retrieved successfully",
		Data:    map[string]interface{}{
			"total":     total,
			"page":      page,
			"page_size": pageSize,
			"items":     items,
		},
	})
}

func (h *ProcessRecordHandler) StartProcessing(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.StartProcessing(uint(id), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to start processing",
			Error:   err.Error(),
		})
	}

	record, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Processing started successfully",
		Data:    toProcessRecordResponse(record),
	})
}

func (h *ProcessRecordHandler) Complete(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req struct {
		Result   string `json:"result"`
		Operator string `json:"operator"`
	}
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.Complete(uint(id), req.Result, req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to complete processing",
			Error:   err.Error(),
		})
	}

	record, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Processing completed successfully",
		Data:    toProcessRecordResponse(record),
	})
}

func (h *ProcessRecordHandler) Fail(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req struct {
		Reason   string `json:"reason"`
		Operator string `json:"operator"`
	}
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.Fail(uint(id), req.Reason, req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to mark as failed",
			Error:   err.Error(),
		})
	}

	record, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Processing marked as failed successfully",
		Data:    toProcessRecordResponse(record),
	})
}

func (h *ProcessRecordHandler) ListByPackageID(c echo.Context) error {
	packageID, _ := strconv.ParseUint(c.Param("package_id"), 10, 32)

	records, err := h.service.ListByPackageID(uint(packageID))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list process records by package",
			Error:   err.Error(),
		})
	}

	items := make([]dto.ProcessRecordResponse, 0)
	for _, r := range records {
		items = append(items, toProcessRecordResponse(&r))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Process records retrieved successfully",
		Data:    items,
	})
}

func toProcessRecordResponse(record *models.ProcessRecord) dto.ProcessRecordResponse {
	return dto.ProcessRecordResponse{
		ID:            record.ID,
		Code:          record.Code,
		Name:          record.Name,
		Status:        string(record.Status),
		Owner:         record.Owner,
		InputList:     record.InputList,
		ProcessResult: record.ProcessResult,
		CompletedAt:   record.CompletedAt,
		Remark:        record.Remark,
		PackageID:     record.PackageID,
		CreatedAt:     record.CreatedAt,
		UpdatedAt:     record.UpdatedAt,
	}
}