package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func OK(c *gin.Context, v any) {
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, v)
}
func BadRequest(c *gin.Context, err error) {
	Error(c, http.StatusBadRequest, err)
}
func Error(c *gin.Context, code int, err error) {
	c.Header("Cache-Control", "no-store")
	c.JSON(code, gin.H{"error": err.Error()})
}
