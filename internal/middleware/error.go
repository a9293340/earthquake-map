package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last()

			switch err.Type {
			case gin.ErrorTypeBind:
				c.JSON(http.StatusBadRequest, ErrorResponse{
					Error:   "validation_error",
					Code:    "INVALID_INPUT",
					Message: "請求參數格式錯誤",
					Details: err.Error(),
				})
			case gin.ErrorTypePublic:
				c.JSON(http.StatusBadRequest, ErrorResponse{
					Error:   "client_error",
					Code:    "CLIENT_ERROR",
					Message: err.Error(),
				})
			default:
				c.JSON(http.StatusInternalServerError, ErrorResponse{
					Error:   "internal_error",
					Code:    "INTERNAL_ERROR",
					Message: "系統內部錯誤",
				})
			}
		}
	}
}