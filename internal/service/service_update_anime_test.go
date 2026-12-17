package service_test

import (
	"context"
	"net/http"
)

func (suite *testSuite) TestUpdateAnimeByID() {
	ctx := context.Background()

	tests := []struct {
		name          string
		id            int64
		publishError  error
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error",
			id:            1,
			publishError:  errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errDummy,
		},
		{
			name:          "ok",
			id:            1,
			publishError:  nil,
			expectedCode:  http.StatusAccepted,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.publisherMock.On("PublishParseAnime", ctx, test.id, true).Return(test.publishError).Once()

			code, err := suite.service.UpdateAnimeByID(ctx, test.id)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}

}
