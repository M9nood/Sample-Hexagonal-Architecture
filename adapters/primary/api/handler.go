package api

import (
	"net/http"

	"demo-notice-service/core/services"

	"github.com/labstack/echo/v5"
)

type NoticeHandler struct {
	noticeService *services.NoticeService
}

func NewNoticeHandler(noticeService *services.NoticeService) *NoticeHandler {
	return &NoticeHandler{noticeService: noticeService}
}

func (h *NoticeHandler) GetNotice(c *echo.Context) error {
	payload, err := h.noticeService.GetNotice(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, payload)
}
