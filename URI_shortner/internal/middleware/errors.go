package middleware

import (
	"net/http"

	"go-url-shortener/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type errorResponse struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		errVal, ok := c.Get(utils.ContextErrorKey)
		if !ok {
			return
		}
		err, _ := errVal.(error)
		if err == nil {
			return
		}

		var resp errorResponse
		resp.Error.Message = err.Error()

		switch {
		case utils.IsNotFoundErr(err):
			c.AbortWithStatusJSON(http.StatusNotFound, resp)
		case err == utils.ErrBadRequest:
			c.AbortWithStatusJSON(http.StatusBadRequest, resp)
		case err != nil && (errVal != nil):
			// Validation errors are returned as error strings.
			// GORM record not found handled above.
			status := http.StatusBadRequest
			if err == gorm.ErrRecordNotFound {
				status = http.StatusNotFound
			}
			c.AbortWithStatusJSON(status, resp)
		default:
			c.AbortWithStatusJSON(http.StatusBadRequest, resp)
		}
	}
}

