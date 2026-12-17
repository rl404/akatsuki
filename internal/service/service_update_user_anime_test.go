package service_test

import (
	"context"
	"net/http"
)

func (suite *testSuite) TestUpdateUserAnime() {
	ctx := context.Background()

	tests := []struct {
		name          string
		username      string
		publishError  error
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			username:      "rl404",
			publishError:  errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errDummy,
		},
		{
			name:          "ok",
			username:      "rl404",
			publishError:  nil,
			expectedCode:  http.StatusAccepted,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.publisherMock.On("PublishParseUserAnime", ctx, test.username, "", true).Return(test.publishError).Once()

			code, err := suite.service.UpdateUserAnime(ctx, test.username)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}

}
