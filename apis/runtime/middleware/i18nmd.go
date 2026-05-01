package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/canfire/goar/apis/constants"
)

func AcceptLanguage() gin.HandlerFunc {
	return func(c *gin.Context) {
		acceptLang := c.Request.Header.Get("Accept-Language")
		c.Set(constants.CtxKeyLang, acceptLang)
	}
}