package utils

import "github.com/gin-gonic/gin"

const (
	ContextErrorKey = "ctx_error"
)

func SetError(c *gin.Context, err error) {
	c.Set(ContextErrorKey, err)
}

