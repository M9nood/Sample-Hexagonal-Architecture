package ports

import (
	"context"
	"demo-notice-service/core/domains"
)

type NoticeRepository interface {
	GetNotice(ctx context.Context) (*domains.Notice, error)
}
