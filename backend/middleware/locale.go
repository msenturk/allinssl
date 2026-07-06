package middleware

import (
	"ALLinSSL/backend/i18n"
	"github.com/gin-gonic/gin"
)

func LocaleMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		acceptLang := c.GetHeader("Accept-Language")
		locale := i18n.ParseLocale(acceptLang)
		c.Set("locale", locale)
		c.Next()
	}
}
