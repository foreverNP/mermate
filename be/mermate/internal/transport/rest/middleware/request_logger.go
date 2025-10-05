package middleware

import (
	"encoding/json"
	"strings"
	"time"

	"mermate/internal/lib/context"
	"mermate/internal/lib/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

var sensitiveKeys = map[string]struct{}{
	// TODO: Add more sensitive keys as needed
	"password": {}, "passwd": {}, "pass": {}, "token": {},
}

const (
	maxResponseSize = 4000
)

func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := context.FromContext(c.Context())

		start := time.Now()

		requestId := uuid.New().String()
		ctx.SetRequestId(requestId)
		c.SetUserContext(ctx)

		err := c.Next()

		latency := time.Since(start)

		logger.New(context.FromContext(c.UserContext())).Info().
			Str("method", c.Method()).
			Str("path", c.Path()).
			Str("request", maskSensitiveData(string(c.Request().Body()))).
			Int("status_code", c.Response().StatusCode()).
			Str("latency", latency.String()).
			Str("response", string(c.Response().Body())).
			Msgf("%d - %s %s", c.Response().StatusCode(), c.Method(), c.Path())

		return err
	}
}

func maskSensitiveData(requestBody string) string {
	if len(requestBody) == 0 {
		return requestBody
	}

	var data interface{}
	err := json.Unmarshal([]byte(requestBody), &data)
	if err != nil {
		return requestBody
	}

	filtered := maskSensitiveDataInJSON(data)

	filteredJSON, err := json.Marshal(filtered)
	if err != nil {
		return requestBody
	}

	return string(filteredJSON)
}

func maskSensitiveDataInJSON(data interface{}) interface{} {
	switch v := data.(type) {
	case map[string]interface{}:
		for key, val := range v {
			if _, ok := sensitiveKeys[strings.ToLower(key)]; ok {
				v[key] = "xxx"
			} else {
				v[key] = maskSensitiveDataInJSON(val)
			}
		}
		return v
	case []interface{}:
		for i, val := range v {
			v[i] = maskSensitiveDataInJSON(val)
		}
		return v
	default:

		return v
	}
}
