package middleware

import (
	"bytes"
	"io"
	"net/http"
	"github.com/labstack/echo/v4"
)

// BodyCache returns a middleware that caches the request body so it can be read multiple times.
func BodyCache(limit int64) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Request().Body == nil {
				return next(c)
			}

			body, err := io.ReadAll(io.LimitReader(c.Request().Body, limit+1))
			if err != nil {
				return err
			}

			if int64(len(body)) > limit {
				return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "request body too large")
			}

			c.Request().Body = io.NopCloser(bytes.NewBuffer(body))
			return next(c)
		}
	}
}