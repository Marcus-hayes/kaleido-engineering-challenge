package workorder

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/common"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// Create godoc
//
//		@Summary		Create a work order
//		@Description	Creates a new property maintenance work order.
//		@Tags			Work Orders
//		@Accept			json
//		@Produce		json
//		@Param			request	body		CreateRequest	true	"Work order details"
//	 @Success      201 {object} Response
//	 @Failure      400 {object} common.ErrorResponse
//	 @Failure      500 {object} common.ErrorResponse
//	 @Router       /work-orders [post]
func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, common.ErrorResponse{
			Error: "invalid request body",
		})
		return
	}

	input := CreateInput{
		PropertyAddress: req.PropertyAddress,
		Title:           req.Title,
		Description:     req.Description,
		Category:        Category(req.Category),
		Priority:        Priority(req.Priority),
	}

	order, err := h.service.Create(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, ErrInvalidInput) {
			c.JSON(http.StatusBadRequest, common.ErrorResponse{
				Error: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, common.ErrorResponse{
			Error: fmt.Sprintf("failed to create work order: %s", err),
		})
		return
	}
	c.JSON(http.StatusCreated, order.ToResponse())
}

// Get godoc
//
//			@Summary		Get a work order
//			@Description	Retrieves a work order by its UUID.
//			@Tags			Work Orders
//			@Accept			json
//			@Produce		json
//			@Param			id	path		string					true	"Work order UUID"	Format(uuid)
//	 @Success      200 {object} Response
//	 @Failure      400 {object} common.ErrorResponse
//	 @Failure      404 {object} common.ErrorResponse
//	 @Failure      500 {object} common.ErrorResponse
//	 @Router       /work-orders/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, common.ErrorResponse{
			Error: "invalid work order ID",
		})
		return
	}
	order, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			c.JSON(http.StatusBadRequest, common.ErrorResponse{
				Error: "invalid work order ID",
			})

		case errors.Is(err, ErrNotFound):
			c.JSON(http.StatusNotFound, common.ErrorResponse{
				Error: "work order not found",
			})

		default:
			c.JSON(http.StatusInternalServerError, common.ErrorResponse{
				Error: fmt.Sprintf("failed to retrieve work order: %s", err),
			})
		}
		return
	}

	c.JSON(http.StatusOK, order.ToResponse())
}

// List godoc
//
//		@Summary		List work orders
//		@Description	Retrieves all work orders.
//		@Tags			Work Orders
//		@Accept			json
//		@Produce		json
//	 @Success      200 {object} ListResponse
//	 @Failure      500 {object} common.ErrorResponse
//	 @Router       /work-orders [get]
func (h *Handler) List(c *gin.Context) {
	orders, err := h.service.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, common.ErrorResponse{
			Error: fmt.Sprintf("failed to retrieve work orders: %s", err),
		})
		return
	}

	response := ListResponse{
		Results: make([]Response, 0, len(orders)),
	}

	for _, order := range orders {
		response.Results = append(
			response.Results,
			order.ToResponse(),
		)
	}

	c.JSON(http.StatusOK, response)
}

// Update godoc
//
//		@Summary		Update a work order
//		@Description	Partially updates an existing work order.
//		@Description	Only fields supplied in the request body are updated.
//		@Tags			Work Orders
//		@Accept			json
//		@Produce		json
//		@Param			id		path		string					true	"Work order UUID"	Format(uuid)
//		@Param			request	body		UpdateInput	true	"Work order fields to update"
//	 @Success      200 {object} Response
//	 @Failure      400 {object} common.ErrorResponse
//	 @Failure      403 {object} common.ErrorResponse
//	 @Failure      404 {object} common.ErrorResponse
//	 @Failure      409 {object} common.ErrorResponse
//	 @Failure      500 {object} common.ErrorResponse
//	 @Router       /work-orders/{id} [patch]
func (h *Handler) Update(c *gin.Context) {
	var input UpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, common.ErrorResponse{
			Error: "invalid request body",
		})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, common.ErrorResponse{
			Error: "invalid work order ID",
		})
		return
	}
	order, err := h.service.Update(c.Request.Context(), id, input)
	switch {
	case errors.Is(err, ErrInvalidInput):
		c.JSON(http.StatusBadRequest, common.ErrorResponse{
			Error: err.Error()})

	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, common.ErrorResponse{
			Error: "work order not found"})

	case errors.Is(err, ErrWorkOrderNotEditable):
		c.JSON(http.StatusConflict, common.ErrorResponse{
			Error: err.Error()})

	case err != nil:
		c.JSON(http.StatusInternalServerError, common.ErrorResponse{
			Error: fmt.Sprintf("failed to update work order: %s", err),
		})

	default:
		c.JSON(http.StatusOK, order.ToResponse())
	}
}
