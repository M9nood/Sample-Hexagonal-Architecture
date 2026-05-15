package api

import "github.com/labstack/echo/v5"

func (h *NoticeHandler) RegisterRoutes(e *echo.Echo) {
	private := e.Group("/private")
	private.Use(Auth())
	private.GET("/api/v1/notice", h.GetNotice)
}
