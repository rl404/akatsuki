package consumer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/rl404/akatsuki/internal/delivery/consumer"
	"github.com/rl404/akatsuki/internal/domain/publisher/entity"
	mockPubsub "github.com/rl404/akatsuki/tests/mocks/pubsub"
	mockService "github.com/rl404/akatsuki/tests/mocks/service"
	"github.com/rl404/fairy/pubsub"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

var errDummy = errors.New("dummy error")

type testSuite struct {
	suite.Suite
	pubsubMock  *mockPubsub.PubSub
	serviceMock *mockService.Service
	consumer    *consumer.Consumer
}

func TestConsumer(t *testing.T) {
	suite.Run(t, new(testSuite))
}

func (suite *testSuite) SetupSuite() {
	suite.pubsubMock = new(mockPubsub.PubSub)
	suite.pubsubMock.On("Use", mock.Anything).Times(3)
	suite.serviceMock = new(mockService.Service)
	suite.consumer = consumer.New(suite.serviceMock, suite.pubsubMock, "topic")
}

func (suite *testSuite) TearDownSuite() {
	suite.pubsubMock.AssertExpectations(suite.T())
	suite.serviceMock.AssertExpectations(suite.T())
}

func (suite *testSuite) TestSubscribe() {
	ctx := context.Background()

	tests := []struct {
		name          string
		message       []byte
		serviceCalled bool
		serviceError  error
		pubsubError   error
		expectedErr   bool
	}{
		{
			name:        "error-unmarshal",
			message:     []byte("{"),
			expectedErr: true,
		},
		{
			name:          "error-service",
			message:       []byte(`{"id":1}`),
			serviceCalled: true,
			serviceError:  errDummy,
			expectedErr:   true,
		},
		{
			name:          "ok",
			message:       []byte(`{"id":1}`),
			serviceCalled: true,
			serviceError:  nil,
			expectedErr:   false,
		},
	}

	for _, test := range tests {
		if test.serviceCalled {
			suite.serviceMock.On("ConsumeMessage", ctx, entity.Message{ID: 1}).Return(test.serviceError).Once()
		}

		suite.pubsubMock.On("Subscribe", ctx, "topic", mock.Anything).
			Return(func(ctx context.Context, topic string, handlerFunc pubsub.HandlerFunc) error {
				return handlerFunc(ctx, test.message)
			}).Once()

		err := suite.consumer.Subscribe()
		suite.Equal(test.expectedErr, err != nil)
	}
}

func (suite *testSuite) TestClose() {
	tests := []struct {
		name          string
		pubsubError   error
		expectedError error
	}{
		{
			name:          "error",
			pubsubError:   errDummy,
			expectedError: errDummy,
		},
		{
			name:          "ok",
			pubsubError:   nil,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.pubsubMock.On("Close").Return(test.pubsubError).Once()
		err := suite.consumer.Close()
		suite.Equal(test.expectedError, err)
	}
}
