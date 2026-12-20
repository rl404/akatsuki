package pubsub_test

import (
	"context"
	"encoding/json"
	_errors "errors"
	"testing"

	"github.com/rl404/akatsuki/internal/domain/publisher/repository/pubsub"
	"github.com/rl404/akatsuki/internal/errors"
	mockPubsub "github.com/rl404/akatsuki/tests/mocks/pubsub"
	"github.com/stretchr/testify/assert"
)

var errDummy = _errors.New("dummy error")

func TestPublishParseAnime(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name          string
		id            int64
		forced        bool
		jsonMarshal   func(any) ([]byte, error)
		pubsubMock    *mockPubsub.PubSub
		pubsubMessage []byte
		pubsubError   error
		expectedError error
	}{
		{
			name:   "error-marshal",
			id:     1,
			forced: true,
			jsonMarshal: func() func(any) ([]byte, error) {
				return func(a any) ([]byte, error) {
					return nil, errDummy
				}
			}(),
			expectedError: errors.ErrInternalServer,
		},
		{
			name:   "error-publish",
			id:     1,
			forced: true,
			jsonMarshal: func() func(any) ([]byte, error) {
				return func(any) ([]byte, error) {
					return []byte(`{}`), nil
				}
			}(),
			pubsubMock: func() *mockPubsub.PubSub {
				m := mockPubsub.PubSub{}
				m.On("Publish", ctx, "topic", []byte(`{}`)).Return(errDummy)
				return &m
			}(),
			expectedError: errors.ErrInternalServer,
		},
		{
			name:        "ok",
			id:          1,
			forced:      true,
			jsonMarshal: json.Marshal,
			pubsubMock: func() *mockPubsub.PubSub {
				m := mockPubsub.PubSub{}
				m.On("Publish", ctx, "topic", []byte(`{"type":"parse-anime","id":1,"username":"","status":"","forced":true}`)).Return(nil)
				return &m
			}(),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := pubsub.New(test.pubsubMock, "topic")
			p.JsonMarshal = test.jsonMarshal

			err := p.PublishParseAnime(ctx, test.id, test.forced)
			assert.ErrorIs(t, test.expectedError, err)

			if test.pubsubMock != nil {
				test.pubsubMock.AssertExpectations(t)
			}
		})
	}
}

func TestPublishParseUserAnime(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name          string
		username      string
		status        string
		forced        bool
		jsonMarshal   func(any) ([]byte, error)
		pubsubMock    *mockPubsub.PubSub
		pubsubMessage []byte
		pubsubError   error
		expectedError error
	}{
		{
			name:     "error-marshal",
			username: "rl404",
			status:   "COMPLETED",
			forced:   true,
			jsonMarshal: func() func(any) ([]byte, error) {
				return func(a any) ([]byte, error) {
					return nil, errDummy
				}
			}(),
			expectedError: errors.ErrInternalServer,
		},
		{
			name:     "error-publish",
			username: "rl404",
			status:   "COMPLETED",
			forced:   true,
			jsonMarshal: func() func(any) ([]byte, error) {
				return func(any) ([]byte, error) {
					return []byte(`{}`), nil
				}
			}(),
			pubsubMock: func() *mockPubsub.PubSub {
				m := mockPubsub.PubSub{}
				m.On("Publish", ctx, "topic", []byte(`{}`)).Return(errDummy)
				return &m
			}(),
			expectedError: errors.ErrInternalServer,
		},
		{
			name:        "ok",
			username:    "rl404",
			status:      "COMPLETED",
			forced:      true,
			jsonMarshal: json.Marshal,
			pubsubMock: func() *mockPubsub.PubSub {
				m := mockPubsub.PubSub{}
				m.On("Publish", ctx, "topic", []byte(`{"type":"parse-user-anime","id":0,"username":"rl404","status":"COMPLETED","forced":true}`)).Return(nil)
				return &m
			}(),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := pubsub.New(test.pubsubMock, "topic")
			p.JsonMarshal = test.jsonMarshal

			err := p.PublishParseUserAnime(ctx, test.username, test.status, test.forced)
			assert.ErrorIs(t, test.expectedError, err)

			if test.pubsubMock != nil {
				test.pubsubMock.AssertExpectations(t)
			}
		})
	}
}
