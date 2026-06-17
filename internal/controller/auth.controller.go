package controller

import (
	"errors"
	"net/http"
	"strings"

	"shortlink-app-backend/internal/apperror"
	"shortlink-app-backend/internal/dto"
	"shortlink-app-backend/internal/response"
	"shortlink-app-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type AuthController struct {
	authService *service.AuthService
}

func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

// @Summary      Register User
// @Description  Register a new user with email and password
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body dto.RegisterRequest true "Register Payload"
// @Success      201 {object} response.ResponseSuccess{data=dto.RegisterResponse} "Registration Successful"
// @Failure      400 {object} response.ResponseError "Invalid input data"
// @Failure      409 {object} response.ResponseError "Email is already registered"
// @Failure      500 {object} response.ResponseError "Internal server error"
// @Router       /register [post]
func (c *AuthController) Register(ctx *gin.Context) {
	var req dto.RegisterRequest
	if err := ctx.ShouldBindWith(&req, binding.JSON); err != nil {
		errStr := err.Error()
		switch {
		case strings.Contains(errStr, "min=8"):
			response.Error(ctx, http.StatusBadRequest, apperror.ErrInvalidPassword.Error())
		case strings.Contains(errStr, "email"):
			response.Error(ctx, http.StatusBadRequest, apperror.ErrInvalidEmail.Error())
		default:
			response.Error(ctx, http.StatusBadRequest, apperror.ErrCredentialsRequired.Error())
		}
		return
	}

	res, err := c.authService.Register(ctx.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, apperror.ErrEmailRegistered):
			response.Error(ctx, http.StatusConflict, err.Error())
		case errors.Is(err, apperror.ErrInvalidPassword), errors.Is(err, apperror.ErrCredentialsRequired):
			response.Error(ctx, http.StatusBadRequest, err.Error())
		default:
			response.Error(ctx, http.StatusInternalServerError, apperror.ErrInternalServer.Error())
		}
		return
	}

	response.Success(ctx, http.StatusCreated, "Registration successful", res)
}

// @Summary      Login User
// @Description  Authenticate using email and password to obtain a JWT access token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginRequest true "Login Payload"
// @Success      200 {object} response.ResponseSuccess{data=dto.LoginResponse} "Login Successful"
// @Failure      400 {object} response.ResponseError "Invalid input data"
// @Failure      401 {object} response.ResponseError "Incorrect email or password"
// @Failure      500 {object} response.ResponseError "Internal server error"
// @Router       /login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindWith(&req, binding.JSON); err != nil {
		errStr := err.Error()
		switch {
		case strings.Contains(errStr, "min=8"):
			response.Error(ctx, http.StatusBadRequest, apperror.ErrInvalidPassword.Error())
		case strings.Contains(errStr, "email"):
			response.Error(ctx, http.StatusBadRequest, apperror.ErrInvalidEmail.Error())
		default:
			response.Error(ctx, http.StatusBadRequest, apperror.ErrCredentialsRequired.Error())
		}
		return
	}

	res, err := c.authService.Login(ctx.Request.Context(), req)
	if err != nil {
		if errors.Is(err, apperror.ErrInvalidCredentials) {
			response.Error(ctx, http.StatusUnauthorized, err.Error())
			return
		}
		response.Error(ctx, http.StatusInternalServerError, apperror.ErrInternalServer.Error())
		return
	}

	response.Success(ctx, http.StatusOK, "Login successful", res)
}

// @Summary      Logout
// @Description  Invalidate the current JWT access token by blacklisting it in Redis until it would naturally expire
// @Tags         Auth
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200 {object} response.ResponseSuccess "Logout successful"
// @Failure      401 {object} response.ResponseError "Unauthorized or token not found"
// @Failure      500 {object} response.ResponseError "Internal server error"
// @Router       /logout [delete]
func (c *AuthController) Logout(ctx *gin.Context) {
	rawToken, exists := ctx.Get("raw_token")
	if !exists {
		response.Error(ctx, http.StatusUnauthorized, "invalid session or token not found")
		return
	}
	tokenString, ok := rawToken.(string)
	if !ok || tokenString == "" {
		response.Error(ctx, http.StatusUnauthorized, "invalid token format")
		return
	}

	if err := c.authService.Logout(ctx.Request.Context(), tokenString); err != nil {
		response.Error(ctx, http.StatusInternalServerError, apperror.ErrInternalServer.Error())
		return
	}

	response.Success(ctx, http.StatusOK, "Logout successful", nil)
}
