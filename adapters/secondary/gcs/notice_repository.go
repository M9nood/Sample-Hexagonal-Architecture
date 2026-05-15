package gcs

import (
	"context"
	"demo-notice-service/core/domains"
	"io"

	"cloud.google.com/go/storage"
)

type NoticeRepository struct {
	client *storage.Client
	bucket string
}

func NewNoticeRepository(client *storage.Client, bucket string) *NoticeRepository {
	return &NoticeRepository{
		client: client,
		bucket: bucket,
	}
}

func (r *NoticeRepository) GetNotice(ctx context.Context) (*domains.Notice, error) {
	notice := &domains.Notice{}
	reader, err := r.client.Bucket(r.bucket).Object("temp/test-notice.json").NewReader(ctx)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	raw, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	err = notice.UnmarshalJSON(raw)
	if err != nil {
		return nil, err
	}
	return notice, nil
}
