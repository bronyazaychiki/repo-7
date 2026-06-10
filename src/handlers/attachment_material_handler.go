package handler

import (
	"net/http"
	"strconv"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/services"

	"github.com/labstack/echo/v4"
)

type AttachmentMaterialHandler struct {
	service *services.AttachmentMaterialService
}

func NewAttachmentMaterialHandler(service *services.AttachmentMaterialService) *AttachmentMaterialHandler {
	return &AttachmentMaterialHandler{service: service}
}

func (h *AttachmentMaterialHandler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.GET("/code/:code", h.GetByCode)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/upload", h.MarkAsUploaded)
	g.POST("/:id/verify", h.MarkAsVerified)
	g.POST("/:id/missing", h.MarkAsMissing)
	g.POST("/:id/status", h.TransitionStatus)
	g.POST("/check-missing", h.CheckMissingExceptions)
	g.GET("/package/:package_id", h.ListByPackageID)
	g.GET("/status/:status", h.ListByStatus)
	g.GET("/period/:period", h.ListByPeriod)
}

func (h *AttachmentMaterialHandler) Create(c echo.Context) error {
	var req dto.AttachmentMaterialCreate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	attachment, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to create attachment material",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, dto.BaseResponse{
		Success: true,
		Message: "Attachment material created successfully",
		Data:    toAttachmentMaterialResponse(attachment),
	})
}

func (h *AttachmentMaterialHandler) Update(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.AttachmentMaterialUpdate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	attachment, err := h.service.Update(uint(id), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to update attachment material",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Attachment material updated successfully",
		Data:    toAttachmentMaterialResponse(attachment),
	})
}

func (h *AttachmentMaterialHandler) Delete(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	err := h.service.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to delete attachment material",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Attachment material deleted successfully",
	})
}

func (h *AttachmentMaterialHandler) GetByID(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	attachment, err := h.service.GetByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Attachment material not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Attachment material retrieved successfully",
		Data:    toAttachmentMaterialResponse(attachment),
	})
}

func (h *AttachmentMaterialHandler) GetByCode(c echo.Context) error {
	code := c.Param("code")

	attachment, err := h.service.GetByCode(code)
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Attachment material not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Attachment material retrieved successfully",
		Data:    toAttachmentMaterialResponse(attachment),
	})
}

func (h *AttachmentMaterialHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	attachments, total, err := h.service.List(page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list attachment materials",
			Error:   err.Error(),
		})
	}

	items := make([]dto.AttachmentMaterialResponse, 0)
	for _, att := range attachments {
		items = append(items, toAttachmentMaterialResponse(&att))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Attachment materials retrieved successfully",
		Data:    map[string]interface{}{
			"total":     total,
			"page":      page,
			"page_size": pageSize,
			"items":     items,
		},
	})
}

func (h *AttachmentMaterialHandler) MarkAsUploaded(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.MarkAsUploaded(uint(id), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to mark as uploaded",
			Error:   err.Error(),
		})
	}

	attachment, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Attachment marked as uploaded successfully",
		Data:    toAttachmentMaterialResponse(attachment),
	})
}

func (h *AttachmentMaterialHandler) MarkAsVerified(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.MarkAsVerified(uint(id), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to mark as verified",
			Error:   err.Error(),
		})
	}

	attachment, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Attachment marked as verified successfully",
		Data:    toAttachmentMaterialResponse(attachment),
	})
}

func (h *AttachmentMaterialHandler) MarkAsMissing(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		req.Operator = "system"
	}

	err := h.service.MarkAsMissing(uint(id), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to mark as missing",
			Error:   err.Error(),
		})
	}

	attachment, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Attachment marked as missing successfully",
		Data:    toAttachmentMaterialResponse(attachment),
	})
}

func (h *AttachmentMaterialHandler) TransitionStatus(c echo.Context) error {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	err := h.service.TransitionStatus(uint(id), models.AttachmentMaterialStatus(req.ToStatus), req.Operator)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to transition status",
			Error:   err.Error(),
		})
	}

	attachment, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Status transitioned successfully",
		Data:    toAttachmentMaterialResponse(attachment),
	})
}

func (h *AttachmentMaterialHandler) CheckMissingExceptions(c echo.Context) error {
	var req dto.AttachmentMissingCheckRequest
	if err := c.Bind(&req); err != nil {
		req = dto.AttachmentMissingCheckRequest{}
	}

	result, err := h.service.CheckMissingExceptions(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to check missing exceptions",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Missing exceptions check completed",
		Data:    result,
	})
}

func (h *AttachmentMaterialHandler) ListByPackageID(c echo.Context) error {
	packageID, _ := strconv.ParseUint(c.Param("package_id"), 10, 32)

	attachments, err := h.service.ListByPackageID(uint(packageID))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list attachment materials by package",
			Error:   err.Error(),
		})
	}

	items := make([]dto.AttachmentMaterialResponse, 0)
	for _, att := range attachments {
		items = append(items, toAttachmentMaterialResponse(&att))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Attachment materials retrieved successfully",
		Data:    items,
	})
}

func (h *AttachmentMaterialHandler) ListByStatus(c echo.Context) error {
	status := models.AttachmentMaterialStatus(c.Param("status"))

	attachments, err := h.service.ListByStatus(status)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list attachment materials by status",
			Error:   err.Error(),
		})
	}

	items := make([]dto.AttachmentMaterialResponse, 0)
	for _, att := range attachments {
		items = append(items, toAttachmentMaterialResponse(&att))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Attachment materials retrieved successfully",
		Data:    items,
	})
}

func (h *AttachmentMaterialHandler) ListByPeriod(c echo.Context) error {
	period := c.Param("period")

	attachments, err := h.service.repo.FindByPeriod(period)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list attachment materials by period",
			Error:   err.Error(),
		})
	}

	items := make([]dto.AttachmentMaterialResponse, 0)
	for _, att := range attachments {
		items = append(items, toAttachmentMaterialResponse(&att))
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Attachment materials retrieved successfully",
		Data:    items,
	})
}

func toAttachmentMaterialResponse(attachment *models.AttachmentMaterial) dto.AttachmentMaterialResponse {
	return dto.AttachmentMaterialResponse{
		ID:            attachment.ID,
		Code:          attachment.Code,
		Name:          attachment.Name,
		Status:        string(attachment.Status),
		Owner:         attachment.Owner,
		Period:        attachment.Period,
		FilePath:      attachment.FilePath,
		FileSize:      attachment.FileSize,
		UploadedAt:    attachment.UploadedAt,
		VerifiedAt:    attachment.VerifiedAt,
		MissingHours:  attachment.MissingHours,
		Remark:        attachment.Remark,
		PackageID:     attachment.PackageID,
		CreatedAt:     attachment.CreatedAt,
		UpdatedAt:     attachment.UpdatedAt,
	}
}