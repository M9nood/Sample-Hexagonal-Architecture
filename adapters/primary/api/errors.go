package api

import (
	"errors"
	"net/http"

	"demo-notice-service/core/domains"

	"github.com/labstack/echo/v5"
)

// ErrorHandler is a custom error handler for Echo framework
func ErrorHandler(c *echo.Context, err error) {
	if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil {
		if resp.Committed {
			return // response has been already sent to the client by handler or some middleware
		}
	}

	if appErr, ok := domains.AsAppError(err); ok {
		c.JSON(appErr.StatusCode, appErr)
		return
	}

	code := http.StatusInternalServerError
	var sc echo.HTTPStatusCoder
	if errors.As(err, &sc) {
		if tmp := sc.StatusCode(); tmp != 0 {
			code = tmp
		}
	}

	response := &domains.AppError{
		Code:       domains.ErrCodeInternal,
		Title:      "An unexpected error occurred",
		Detail:     err.Error(),
		StatusCode: code,
		Err:        err,
	}

	c.JSON(code, response)
}
