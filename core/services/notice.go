package services

import (
	"context"
	"fmt"

	"demo-notice-service/core/domains"
	"demo-notice-service/core/ports"
)

type NoticeService struct {
	noticeRepository ports.NoticeRepository
}

func NewNoticeService(noticeRepository ports.NoticeRepository) *NoticeService {
	return &NoticeService{noticeRepository: noticeRepository}
}

func (s *NoticeService) GetNotice(ctx context.Context) (domains.Notice, error) {
	notice, err := s.noticeRepository.GetNotice(ctx)
	if err != nil {
		fmt.Printf("failed to get notice: %v\n", err)
		return domains.Notice{}, err
	}
	return *notice, nil
}
