package i18n

import (
	"fmt"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

var (
	locales   map[string]map[string]string
	once      sync.Once
)

// Init initializes the i18n locale store
func Init() {
	once.Do(func() {
		locales = map[string]map[string]string{
			"en": enUS,
			"zh": zhCN,
		}
	})
}

// T translates a message key using the locale from gin.Context.
// Falls back to English if locale is not set or key is not found.
func T(c *gin.Context, key string, args ...interface{}) string {
	locale := "en"
	if c != nil {
		if loc := c.GetString("locale"); loc != "" {
			locale = loc
		}
	}

	messages, ok := locales[locale]
	if !ok {
		messages = locales["en"]
	}

	msg, ok := messages[key]
	if !ok {
		// Fallback to English
		if locale != "en" {
			if enMessages, ok := locales["en"]; ok {
				if enMsg, ok := enMessages[key]; ok {
					msg = enMsg
				} else {
					return key
				}
			} else {
				return key
			}
		} else {
			return key
		}
	}

	if len(args) > 0 {
		return fmt.Sprintf(msg, args...)
	}
	return msg
}

// ParseLocale normalizes an Accept-Language header value to a supported locale code.
// Returns "en" by default if no match is found.
func ParseLocale(acceptLang string) string {
	if acceptLang == "" {
		return "en"
	}

	// Parse: "zh-CN,zh;q=0.9,en;q=0.8" → take first tag
	locale := strings.Split(acceptLang, ",")[0]
	locale = strings.Split(locale, ";")[0]
	locale = strings.TrimSpace(locale)
	locale = strings.ToLower(locale)

	// Normalize
	switch {
	case strings.HasPrefix(locale, "zh"):
		return "zh"
	case strings.HasPrefix(locale, "en"):
		return "en"
	default:
		return "en"
	}
}
