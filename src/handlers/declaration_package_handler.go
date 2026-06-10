package handler

import (
	"net/http"
	"strconv"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/services"

	"github.com/labstack/echo/v4"
)

type DeclarationPackageHandler struct {
	service *services.DeclarationPackageService
}

func NewDeclarationPackageHandler(service *services.DeclarationPackageService) *DeclarationPackageHandler {
	return &DeclarationPackageHandler{service: service}
}

func (h *DeclarationPackageHandler) RegisterRoutes(g *echo.Group) {
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)
	g.GET("/code/:code", h.GetByCode)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/status", h.TransitionStatus)
	g.GET("/:id/history", h.GetHistory)
	g.GET("/status/:status", h.ListByStatus)
	g.GET("/owner/:owner", h.ListByOwner)
	g.GET("/period/:period", h.ListByPeriod)
}

func (h *DeclarationPackageHandler) Create(c echo.Context) error {
	var req dto.DeclarationPackageCreate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	pkg, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to create declaration package",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, dto.BaseResponse{
		Success: true,
		Message: "Declaration package created successfully",
		Data:    dto.DeclarationPackageResponse{
			ID:        pkg.ID,
			Code:      pkg.Code,
			Name:      pkg.Name,
			Status:    string(pkg.Status),
			Owner:     pkg.Owner,
			Period:    pkg.Period,
			Remark:    pkg.Remark,
			CreatedAt: pkg.CreatedAt,
			UpdatedAt: pkg.UpdatedAt,
		},
	})
}

func (h *DeclarationPackageHandler) Update(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid ID",
		})
	}

	var req dto.DeclarationPackageUpdate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	pkg, err := h.service.Update(uint(id), &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to update declaration package",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Declaration package updated successfully",
		Data:    dto.DeclarationPackageResponse{
			ID:        pkg.ID,
			Code:      pkg.Code,
			Name:      pkg.Name,
			Status:    string(pkg.Status),
			Owner:     pkg.Owner,
			Period:    pkg.Period,
			Remark:    pkg.Remark,
			CreatedAt: pkg.CreatedAt,
			UpdatedAt: pkg.UpdatedAt,
		},
	})
}

func (h *DeclarationPackageHandler) Delete(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid ID",
		})
	}

	err = h.service.Delete(uint(id))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to delete declaration package",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Declaration package deleted successfully",
	})
}

func (h *DeclarationPackageHandler) GetByID(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid ID",
		})
	}

	pkg, err := h.service.GetByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Declaration package not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Declaration package retrieved successfully",
		Data:    dto.DeclarationPackageResponse{
			ID:        pkg.ID,
			Code:      pkg.Code,
			Name:      pkg.Name,
			Status:    string(pkg.Status),
			Owner:     pkg.Owner,
			Period:    pkg.Period,
			Remark:    pkg.Remark,
			CreatedAt: pkg.CreatedAt,
			UpdatedAt: pkg.UpdatedAt,
		},
	})
}

func (h *DeclarationPackageHandler) GetByCode(c echo.Context) error {
	code := c.Param("code")

	pkg, err := h.service.GetByCode(code)
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: "Declaration package not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Declaration package retrieved successfully",
		Data:    dto.DeclarationPackageResponse{
			ID:        pkg.ID,
			Code:      pkg.Code,
			Name:      pkg.Name,
			Status:    string(pkg.Status),
			Owner:     pkg.Owner,
			Period:    pkg.Period,
			Remark:    pkg.Remark,
			CreatedAt: pkg.CreatedAt,
			UpdatedAt: pkg.UpdatedAt,
		},
	})
}

func (h *DeclarationPackageHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	packages, total, err := h.service.List(page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list declaration packages",
			Error:   err.Error(),
		})
	}

	items := make([]dto.DeclarationPackageResponse, 0)
	for _, pkg := range packages {
		items = append(items, dto.DeclarationPackageResponse{
			ID:        pkg.ID,
			Code:      pkg.Code,
			Name:      pkg.Name,
			Status:    string(pkg.Status),
			Owner:     pkg.Owner,
			Period:    pkg.Period,
			Remark:    pkg.Remark,
			CreatedAt: pkg.CreatedAt,
			UpdatedAt: pkg.UpdatedAt,
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Declaration packages retrieved successfully",
		Data:    dto.DeclarationPackageListResponse{
			PaginationResponse: dto.PaginationResponse{
				Total:    total,
				Page:     page,
				PageSize: pageSize,
			},
			Items: items,
		},
	})
}

func (h *DeclarationPackageHandler) ListByStatus(c echo.Context) error {
	status := models.DeclarationPackageStatus(c.Param("status"))

	packages, err := h.service.ListByStatus(status)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list declaration packages by status",
			Error:   err.Error(),
		})
	}

	items := make([]dto.DeclarationPackageResponse, 0)
	for _, pkg := range packages {
		items = append(items, dto.DeclarationPackageResponse{
			ID:        pkg.ID,
			Code:      pkg.Code,
			Name:      pkg.Name,
			Status:    string(pkg.Status),
			Owner:     pkg.Owner,
			Period:    pkg.Period,
			Remark:    pkg.Remark,
			CreatedAt: pkg.CreatedAt,
			UpdatedAt: pkg.UpdatedAt,
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Declaration packages retrieved successfully",
		Data:    items,
	})
}

func (h *DeclarationPackageHandler) ListByOwner(c echo.Context) error {
	owner := c.Param("owner")

	packages, err := h.service.ListByOwner(owner)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list declaration packages by owner",
			Error:   err.Error(),
		})
	}

	items := make([]dto.DeclarationPackageResponse, 0)
	for _, pkg := range packages {
		items = append(items, dto.DeclarationPackageResponse{
			ID:        pkg.ID,
			Code:      pkg.Code,
			Name:      pkg.Name,
			Status:    string(pkg.Status),
			Owner:     pkg.Owner,
			Period:    pkg.Period,
			Remark:    pkg.Remark,
			CreatedAt: pkg.CreatedAt,
			UpdatedAt: pkg.UpdatedAt,
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Declaration packages retrieved successfully",
		Data:    items,
	})
}

func (h *DeclarationPackageHandler) ListByPeriod(c echo.Context) error {
	period := c.Param("period")

	packages, err := h.service.ListByPeriod(period)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: "Failed to list declaration packages by period",
			Error:   err.Error(),
		})
	}

	items := make([]dto.DeclarationPackageResponse, 0)
	for _, pkg := range packages {
		items = append(items, dto.DeclarationPackageResponse{
			ID:        pkg.ID,
			Code:      pkg.Code,
			Name:      pkg.Name,
			Status:    string(pkg.Status),
			Owner:     pkg.Owner,
			Period:    pkg.Period,
			Remark:    pkg.Remark,
			CreatedAt: pkg.CreatedAt,
			UpdatedAt: pkg.UpdatedAt,
		})
	}

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Declaration packages retrieved successfully",
		Data:    items,
	})
}

func (h *DeclarationPackageHandler) TransitionStatus(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid ID",
		})
	}

	var req dto.StatusTransitionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	err = h.service.TransitionStatus(uint(id), &req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Failed to transition status",
			Error:   err.Error(),
		})
	}

	pkg, _ := h.service.GetByID(uint(id))

	return c.JSON(http.StatusOK, dto.BaseResponse{
		Success: true,
		Message: "Status transitioned successfully",
		Data:    dto.DeclarationPackageResponse{
			ID:        pkg.ID,
			Code:      pkg.Code,
			Name:      pkg.Name,
			Status:    string(pkg.Status),
			Owner:     pkg.Owner,
			Period:    pkg.Period,
			Remark:    pkg.Remark,
			CreatedAt: pkg.CreatedAt,
			UpdatedAt: pkg.UpdatedAt,
		},
	})
}

func (h *DeclarationPackageHandler) GetHistory(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid ID",
		})
	}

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