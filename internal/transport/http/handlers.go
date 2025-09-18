package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"go-crud-api/internal/domain"
	"go-crud-api/internal/service"
)

type Handler struct {
	service service.ItemService
}

func NewHandler(svc service.ItemService) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) CreateItem(c *gin.Context) {
	var req CreateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.handleError(c, domain.ErrValidation, err)
		return
	}

	item, err := h.service.Create(c.Request.Context(), req.Name, req.Description, req.Price)
	if err != nil {
		h.handleError(c, err, nil)
		return
	}

	c.JSON(http.StatusCreated, toItemResponse(item))
}

func (h *Handler) GetItem(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.handleError(c, domain.ErrValidation, err)
		return
	}

	item, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err, nil)
		return
	}

	c.JSON(http.StatusOK, toItemResponse(item))
}

func (h *Handler) ListItems(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		h.handleError(c, domain.ErrValidation, err)
		return
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		h.handleError(c, domain.ErrValidation, err)
		return
	}

	items, total, err := h.service.List(c.Request.Context(), limit, offset)
	if err != nil {
		h.handleError(c, err, nil)
		return
	}

	resp := ListItemsResponse{
		Items:  make([]ItemResponse, len(items)),
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}

	for i, item := range items {
		resp.Items[i] = *toItemResponse(item)
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UpdateItem(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.handleError(c, domain.ErrValidation, err)
		return
	}

	var req UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.handleError(c, domain.ErrValidation, err)
		return
	}

	item, err := h.service.Update(c.Request.Context(), id, req.Name, req.Description, req.Price)
	if err != nil {
		h.handleError(c, err, nil)
		return
	}

	c.JSON(http.StatusOK, toItemResponse(item))
}

func (h *Handler) DeleteItem(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.handleError(c, domain.ErrValidation, err)
		return
	}

	err = h.service.Delete(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err, nil)
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (h *Handler) handleError(c *gin.Context, err error, details error) {
	var code string
	var message string
	var status int

	switch err {
	case domain.ErrNotFound:
		code = "not_found"
		message = "Item not found"
		status = http.StatusNotFound
	case domain.ErrValidation:
		code = "validation_error"
		message = "Validation failed"
		status = http.StatusBadRequest
	case domain.ErrConflict:
		code = "conflict"
		message = "Conflict occurred"
		status = http.StatusConflict
	case domain.ErrUnauthorized:
		code = "unauthorized"
		message = "Unauthorized"
		status = http.StatusUnauthorized
	case domain.ErrForbidden:
		code = "forbidden"
		message = "Forbidden"
		status = http.StatusForbidden
	default:
		code = "internal_error"
		message = "Internal server error"
		status = http.StatusInternalServerError
	}

	errorResp := domain.ErrorResponse{
		Code:    code,
		Message: message,
	}

	if details != nil {
		errorResp.Details = []domain.ValidationError{{Field: "general", Message: details.Error()}}
	}

	c.JSON(status, gin.H{"error": errorResp})
}

func (h *Handler) HealthLive(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) HealthReady(c *gin.Context) {
	err := h.service.CheckDB(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}

func toItemResponse(item *domain.Item) *ItemResponse {
	return &ItemResponse{
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		Price:       item.Price,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}
