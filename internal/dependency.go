package internal

import (
	"context"

	"demo-notice-service/adapters/primary/api"
	"demo-notice-service/adapters/secondary/gcs"
	"demo-notice-service/config"
	"demo-notice-service/core/services"
)

type Dependency struct {
	NoticeHandler *api.NoticeHandler
}

func NewHTTPHandler(ctx context.Context, cfg *config.Config) (*Dependency, error) {
	gcsClient, err := NewGCSClient(ctx)
	if err != nil {
		return nil, err
	}

	noticeRepository := gcs.NewNoticeRepository(gcsClient, cfg.NoticeBucket)
	noticeService := services.NewNoticeService(noticeRepository)
	noticeHandler := api.NewNoticeHandler(noticeService)

	return &Dependency{
		NoticeHandler: noticeHandler,
	}, nil
}
