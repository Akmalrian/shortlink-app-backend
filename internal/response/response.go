package response

import "github.com/gin-gonic/gin"

type ResponseSuccess struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type ResponseError struct {
	Success bool   `json:"success" example:"false"`
	Message string `json:"message"`
}

func Success(ctx *gin.Context, code int, message string, data any) {
	ctx.JSON(code, ResponseSuccess{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(ctx *gin.Context, code int, message string) {
	ctx.JSON(code, ResponseError{
		Success: false,
		Message: message,
	})
}
