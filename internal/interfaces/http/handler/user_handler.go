package handler

import (
	"errors"
	"net/http"

	"caramelo_core_api/internal/application/service"
	"caramelo_core_api/internal/interfaces/http/response"
	"caramelo_core_api/pkg/logger"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Error("invalid request body: "+err.Error(), "INVALID_REQUEST"))
		return
	}

	res, err := h.service.Register(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrUserAlreadyExists) {
			c.JSON(http.StatusConflict, response.Error(err.Error(), "USER_ALREADY_EXISTS"))
			return
		}
		
		logger.Error("failed to register user", "error", err)
		c.JSON(http.StatusInternalServerError, response.Error("internal server error", "INTERNAL_ERROR"))
		return
	}

	c.JSON(http.StatusCreated, response.Success("user created successfully", res))
}

func (h *UserHandler) Me(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.Error("unauthorized", "UNAUTHORIZED"))
		return
	}

	res, err := h.service.GetMe(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, response.Error(err.Error(), "USER_NOT_FOUND"))
			return
		}

		logger.Error("failed to get current user profile", "error", err)
		c.JSON(http.StatusInternalServerError, response.Error("internal server error", "INTERNAL_ERROR"))
		return
	}

	c.JSON(http.StatusOK, response.Success("user profile retrieved successfully", res))
}
