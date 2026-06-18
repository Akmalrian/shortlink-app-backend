package controller

import (
	"errors"
	"net/http"
	"strconv"

	"shortlink-app-backend/internal/apperror"
	"shortlink-app-backend/internal/dto"
	"shortlink-app-backend/internal/response"
	"shortlink-app-backend/internal/service"
	"shortlink-app-backend/pkg"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type LinkController struct {
	linkService *service.LinkService
}

func NewLinkController(linkService *service.LinkService) *LinkController {
	return &LinkController{linkService: linkService}
}

// @Summary      Create Short Link
// @Description  Create a shortened URL, optionally with a custom slug
// @Tags         Links
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        request body dto.CreateLinkRequest true "Create Link Payload"
// @Success      201 {object} response.ResponseSuccess{data=dto.LinkResponse} "Link created successfully"
// @Failure      400 {object} response.ResponseError "Invalid input or slug constraints violated"
// @Failure      401 {object} response.ResponseError "Unauthorized"
// @Failure      409 {object} response.ResponseError "Slug already taken"
// @Failure      500 {object} response.ResponseError "Internal server error"
// @Router       /links [post]
func (c *LinkController) CreateLink(ctx *gin.Context) {
	var req dto.CreateLinkRequest
	if err := ctx.ShouldBindWith(&req, binding.JSON); err != nil {
		response.Error(ctx, http.StatusBadRequest, "original_url is required and must be a valid URL")
		return
	}

	token, exist := ctx.Get("claims")
	if !exist {
		response.Error(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized.Error())
		return
	}
	claims := token.(*pkg.Claims)

	res, err := c.linkService.CreateLink(ctx.Request.Context(), claims.Id, req)
	if err != nil {
		switch {
		case errors.Is(err, apperror.ErrSlugTaken):
			response.Error(ctx, http.StatusConflict, err.Error())
		case errors.Is(err, apperror.ErrSlugInvalid), errors.Is(err, apperror.ErrSlugReserved), errors.Is(err, apperror.ErrInvalidURL):
			response.Error(ctx, http.StatusBadRequest, err.Error())
		default:
			response.Error(ctx, http.StatusInternalServerError, apperror.ErrInternalServer.Error())
		}
		return
	}

	response.Success(ctx, http.StatusCreated, "Link created successfully", res)
}

// @Summary      Get User's Links
// @Description  Retrieve all short links created by the authenticated user
// @Tags         Links
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200 {object} response.ResponseSuccess{data=dto.LinkListResponse} "Links retrieved successfully"
// @Failure      401 {object} response.ResponseError "Unauthorized"
// @Failure      500 {object} response.ResponseError "Internal server error"
// @Router       /links [get]
func (c *LinkController) GetUserLinks(ctx *gin.Context) {
	token, exist := ctx.Get("claims")
	if !exist {
		response.Error(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized.Error())
		return
	}
	claims := token.(*pkg.Claims)

	res, err := c.linkService.GetUserLinks(ctx.Request.Context(), claims.Id)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, apperror.ErrInternalServer.Error())
		return
	}

	response.Success(ctx, http.StatusOK, "Links retrieved successfully", res)
}

// @Summary      Delete a Link
// @Description  Soft-delete a short link owned by the authenticated user
// @Tags         Links
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id path int true "Link ID"
// @Success      200 {object} response.ResponseSuccess "Link deleted successfully"
// @Failure      400 {object} response.ResponseError "Invalid link id"
// @Failure      401 {object} response.ResponseError "Unauthorized"
// @Failure      404 {object} response.ResponseError "Link not found"
// @Failure      500 {object} response.ResponseError "Internal server error"
// @Router       /links/{id} [delete]
func (c *LinkController) DeleteLink(ctx *gin.Context) {
	token, exist := ctx.Get("claims")
	if !exist {
		response.Error(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized.Error())
		return
	}
	claims := token.(*pkg.Claims)

	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		response.Error(ctx, http.StatusBadRequest, "invalid link id")
		return
	}

	if err := c.linkService.DeleteLink(ctx.Request.Context(), id, claims.Id); err != nil {
		if errors.Is(err, apperror.ErrLinkNotFound) {
			response.Error(ctx, http.StatusNotFound, err.Error())
			return
		}
		response.Error(ctx, http.StatusInternalServerError, apperror.ErrInternalServer.Error())
		return
	}

	response.Success(ctx, http.StatusOK, "Link deleted successfully", nil)
}

// RedirectToOriginal adalah endpoint publik di root path (bukan di bawah /api),
// jadi nggak masuk swagger BasePath. Didaftarkan langsung di router/main.route.go.
func (c *LinkController) RedirectToOriginal(ctx *gin.Context) {
	slug := ctx.Param("slug")

	originalURL, err := c.linkService.GetOriginalURL(ctx.Request.Context(), slug)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, apperror.ErrLinkNotFound.Error())
		return
	}

	ctx.Redirect(http.StatusMovedPermanently, originalURL)
}
