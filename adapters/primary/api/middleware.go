package api

import (
	"demo-notice-service/core/domains"

	"github.com/labstack/echo/v5"
)

func Auth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if c.Request().Header.Get("Finno-User-ID") == "" {
				return domains.ErrUnauthorized("Unauthorized")
			}

			return next(c)
		}
	}
}
