package cron_test

import (
	"github.com/stretchr/testify/mock"
)

func (suite *testSuite) TestFill() {
	tests := []struct {
		name          string
		limit         int
		serviceReturn []interface{}
		expectedError error
	}{
		{
			name:          "error",
			limit:         1,
			serviceReturn: []interface{}{0, 0, errDummy},
			expectedError: errDummy,
		},
		{
			name:          "ok",
			limit:         1,
			serviceReturn: []interface{}{1, 0, nil},
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.serviceMock.On("QueueMissingAnime", mock.Anything, 1).Return(test.serviceReturn...).Once()
			err := suite.cron.Fill(test.limit)
			suite.Equal(test.expectedError, err)
		})
	}
}
