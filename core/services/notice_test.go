package services_test

import (
	"context"
	"demo-notice-service/core/domains"
	"demo-notice-service/core/services"
	"demo-notice-service/mocks"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGetNotice(t *testing.T) {
	testCases := []struct {
		name     string
		stub     func(cbc *mocks.MockNoticeRepository)
		expected domains.Notice
		err      error
	}{
		{
			name: "success",
			stub: func(cbc *mocks.MockNoticeRepository) {
				cbc.On("GetNotice", mock.Anything).Return(&domains.Notice{Name: "hello"}, nil)
			},
			expected: domains.Notice{Name: "hello"},
			err:      nil,
		},
		{
			name: "failure",
			stub: func(cbc *mocks.MockNoticeRepository) {
				cbc.On("GetNotice", mock.Anything).Return(nil, errors.New("repository error"))
			},
			expected: domains.Notice{},
			err:      errors.New("repository error"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			nt := mocks.NewMockNoticeRepository(t)
			tc.stub(nt)
			svc := services.NewNoticeService(nt)
			result, err := svc.GetNotice(context.Background())
			assert.Equal(t, tc.expected, result)
			assert.Equal(t, tc.err, err)
		})
	}
}
