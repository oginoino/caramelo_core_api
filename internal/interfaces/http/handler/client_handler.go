package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"caramelo_core_api/internal/application/service"
	"caramelo_core_api/internal/interfaces/http/response"
)

type ClientHandler struct {
	service *service.ClientService
}

func NewClientHandler(service *service.ClientService) *ClientHandler {
	return &ClientHandler{
		service: service,
	}
}

// Create godoc
// @Summary Create a new client
// @Tags clients
// @Accept json
// @Produce json
// @Param request body service.CreateClientRequest true "Create Client Request"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /clients [post]
func (h *ClientHandler) Create(c *gin.Context) {
	var req service.CreateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Error("invalid request body: "+err.Error(), "INVALID_REQUEST"))
		return
	}

	client, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(err.Error(), "INTERNAL_ERROR"))
		return
	}

	c.JSON(http.StatusCreated, response.Success("client created successfully", client))
}

// List godoc
// @Summary List clients
// @Tags clients
// @Accept json
// @Produce json
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} response.Response
// @Router /clients [get]
func (h *ClientHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	clients, total, err := h.service.List(c.Request.Context(), page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(err.Error(), "INTERNAL_ERROR"))
		return
	}

	res := response.Success("clients retrieved successfully", clients)
	res.WithPagination(page, limit, total)
	c.JSON(http.StatusOK, res)
}

// GetByID godoc
// @Summary Get client by ID
// @Tags clients
// @Accept json
// @Produce json
// @Param id path string true "Client ID"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /clients/{id} [get]
func (h *ClientHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	client, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == service.ErrClientNotFound {
			c.JSON(http.StatusNotFound, response.Error("client not found", "NOT_FOUND"))
			return
		}
		c.JSON(http.StatusInternalServerError, response.Error(err.Error(), "INTERNAL_ERROR"))
		return
	}

	c.JSON(http.StatusOK, response.Success("client retrieved successfully", client))
}

// Update godoc
// @Summary Update client
// @Tags clients
// @Accept json
// @Produce json
// @Param id path string true "Client ID"
// @Param request body service.UpdateClientRequest true "Update Client Request"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /clients/{id} [put]
func (h *ClientHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req service.UpdateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Error("invalid request body: "+err.Error(), "INVALID_REQUEST"))
		return
	}

	client, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		if err == service.ErrClientNotFound {
			c.JSON(http.StatusNotFound, response.Error("client not found", "NOT_FOUND"))
			return
		}
		c.JSON(http.StatusInternalServerError, response.Error(err.Error(), "INTERNAL_ERROR"))
		return
	}

	c.JSON(http.StatusOK, response.Success("client updated successfully", client))
}

// Delete godoc
// @Summary Delete client (soft delete)
// @Tags clients
// @Accept json
// @Produce json
// @Param id path string true "Client ID"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /clients/{id} [delete]
func (h *ClientHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	err := h.service.Delete(c.Request.Context(), id)
	if err != nil {
		if err == service.ErrClientNotFound {
			c.JSON(http.StatusNotFound, response.Error("client not found", "NOT_FOUND"))
			return
		}
		c.JSON(http.StatusInternalServerError, response.Error(err.Error(), "INTERNAL_ERROR"))
		return
	}

	c.JSON(http.StatusOK, response.Success("client deleted successfully", nil))
}
