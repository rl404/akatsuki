package service_test

import (
	"context"
	"net/http"
)

func (suite *testSuite) TestQueueOldReleasingAnime() {
	ctx := context.Background()

	tests := []struct {
		name           string
		limit          int
		animeReturn    []interface{}
		publishCalled  bool
		publishReturn  []interface{}
		expectedResult int
		expectedCode   int
		expectedError  error
	}{
		{
			name:          "error-anime",
			limit:         1,
			animeReturn:   []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:  http.StatusInternalServerError,
			expectedError: errDummy,
		},
		{
			name:          "error-publish",
			limit:         1,
			animeReturn:   []interface{}{[]int64{1}, http.StatusOK, nil},
			publishCalled: true,
			publishReturn: []interface{}{errDummy},
			expectedCode:  http.StatusInternalServerError,
			expectedError: errDummy,
		},
		{
			name:           "ok",
			limit:          1,
			animeReturn:    []interface{}{[]int64{1}, http.StatusOK, nil},
			publishCalled:  true,
			publishReturn:  []interface{}{nil},
			expectedResult: 1,
			expectedCode:   http.StatusOK,
			expectedError:  nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.animeMock.On("GetOldReleasingIDs", ctx).Return(test.animeReturn...).Once()

			if test.publishCalled {
				suite.publisherMock.On("PublishParseAnime", ctx, int64(1), false).Return(test.publishReturn...).Once()
			}

			res, code, err := suite.service.QueueOldReleasingAnime(ctx, test.limit)
			suite.Equal(test.expectedResult, res)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestQueueOldFinishedAnime() {
	ctx := context.Background()

	tests := []struct {
		name           string
		limit          int
		animeReturn    []interface{}
		publishCalled  bool
		publishReturn  []interface{}
		expectedResult int
		expectedCode   int
		expectedError  error
	}{
		{
			name:          "error-anime",
			limit:         1,
			animeReturn:   []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:  http.StatusInternalServerError,
			expectedError: errDummy,
		},
		{
			name:          "error-publish",
			limit:         1,
			animeReturn:   []interface{}{[]int64{1}, http.StatusOK, nil},
			publishCalled: true,
			publishReturn: []interface{}{errDummy},
			expectedCode:  http.StatusInternalServerError,
			expectedError: errDummy,
		},
		{
			name:           "ok",
			limit:          1,
			animeReturn:    []interface{}{[]int64{1}, http.StatusOK, nil},
			publishCalled:  true,
			publishReturn:  []interface{}{nil},
			expectedResult: 1,
			expectedCode:   http.StatusOK,
			expectedError:  nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.animeMock.On("GetOldFinishedIDs", ctx).Return(test.animeReturn...).Once()

			if test.publishCalled {
				suite.publisherMock.On("PublishParseAnime", ctx, int64(1), false).Return(test.publishReturn...).Once()
			}

			res, code, err := suite.service.QueueOldFinishedAnime(ctx, test.limit)
			suite.Equal(test.expectedResult, res)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestQueueOldNotYetAnime() {
	ctx := context.Background()

	tests := []struct {
		name           string
		limit          int
		animeReturn    []interface{}
		publishCalled  bool
		publishReturn  []interface{}
		expectedResult int
		expectedCode   int
		expectedError  error
	}{
		{
			name:          "error-anime",
			limit:         1,
			animeReturn:   []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:  http.StatusInternalServerError,
			expectedError: errDummy,
		},
		{
			name:          "error-publish",
			limit:         1,
			animeReturn:   []interface{}{[]int64{1}, http.StatusOK, nil},
			publishCalled: true,
			publishReturn: []interface{}{errDummy},
			expectedCode:  http.StatusInternalServerError,
			expectedError: errDummy,
		},
		{
			name:           "ok",
			limit:          1,
			animeReturn:    []interface{}{[]int64{1}, http.StatusOK, nil},
			publishCalled:  true,
			publishReturn:  []interface{}{nil},
			expectedResult: 1,
			expectedCode:   http.StatusOK,
			expectedError:  nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.animeMock.On("GetOldNotYetIDs", ctx).Return(test.animeReturn...).Once()

			if test.publishCalled {
				suite.publisherMock.On("PublishParseAnime", ctx, int64(1), false).Return(test.publishReturn...).Once()
			}

			res, code, err := suite.service.QueueOldNotYetAnime(ctx, test.limit)
			suite.Equal(test.expectedResult, res)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestQueueMissingAnime() {
	ctx := context.Background()

	tests := []struct {
		name              string
		limit             int
		animeMaxIDReturn  []interface{}
		animeGetIDsCalled bool
		animeGetIDsReturn []interface{}
		emptyIDCalled     bool
		emptyIDReturn     []interface{}
		publishCalled     bool
		publishReturn     []interface{}
		expectedResult    int
		expectedCode      int
		expectedError     error
	}{
		{
			name:             "error-anime-get-max-id",
			limit:            1,
			animeMaxIDReturn: []interface{}{int64(0), http.StatusInternalServerError, errDummy},
			expectedCode:     http.StatusInternalServerError,
			expectedError:    errDummy,
		},
		{
			name:              "error-anime-get-ids",
			limit:             1,
			animeMaxIDReturn:  []interface{}{int64(2), http.StatusOK, nil},
			animeGetIDsCalled: true,
			animeGetIDsReturn: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:      http.StatusInternalServerError,
			expectedError:     errDummy,
		},
		{
			name:              "error-empty-id-get-ids",
			limit:             1,
			animeMaxIDReturn:  []interface{}{int64(2), http.StatusOK, nil},
			animeGetIDsCalled: true,
			animeGetIDsReturn: []interface{}{[]int64{1}, http.StatusOK, nil},
			emptyIDCalled:     true,
			emptyIDReturn:     []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:      http.StatusInternalServerError,
			expectedError:     errDummy,
		},
		{
			name:              "error-publish",
			limit:             1,
			animeMaxIDReturn:  []interface{}{int64(4), http.StatusOK, nil},
			animeGetIDsCalled: true,
			animeGetIDsReturn: []interface{}{[]int64{1}, http.StatusOK, nil},
			emptyIDCalled:     true,
			emptyIDReturn:     []interface{}{[]int64{3}, http.StatusOK, nil},
			publishCalled:     true,
			publishReturn:     []interface{}{errDummy},
			expectedCode:      http.StatusInternalServerError,
			expectedError:     errDummy,
		},
		{
			name:              "ok",
			limit:             1,
			animeMaxIDReturn:  []interface{}{int64(4), http.StatusOK, nil},
			animeGetIDsCalled: true,
			animeGetIDsReturn: []interface{}{[]int64{1}, http.StatusOK, nil},
			emptyIDCalled:     true,
			emptyIDReturn:     []interface{}{[]int64{3}, http.StatusOK, nil},
			publishCalled:     true,
			publishReturn:     []interface{}{nil},
			expectedResult:    1,
			expectedCode:      http.StatusOK,
			expectedError:     nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.animeMock.On("GetMaxID", ctx).Return(test.animeMaxIDReturn...).Once()

			if test.animeGetIDsCalled {
				suite.animeMock.On("GetIDs", ctx).Return(test.animeGetIDsReturn...).Once()
			}

			if test.emptyIDCalled {
				suite.emptyIDMock.On("GetIDs", ctx).Return(test.emptyIDReturn...).Once()
			}

			if test.publishCalled {
				suite.publisherMock.On("PublishParseAnime", ctx, int64(2), false).Return(test.publishReturn...).Once()
			}

			res, code, err := suite.service.QueueMissingAnime(ctx, test.limit)
			suite.Equal(test.expectedResult, res)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestQueueOldUserAnime() {
	ctx := context.Background()

	tests := []struct {
		name            string
		limit           int
		userAnimeReturn []interface{}
		publishCalled   bool
		publishReturn   []interface{}
		expectedResult  int
		expectedCode    int
		expectedError   error
	}{
		{
			name:            "error-anime",
			limit:           1,
			userAnimeReturn: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:    http.StatusInternalServerError,
			expectedError:   errDummy,
		},
		{
			name:            "error-publish",
			limit:           1,
			userAnimeReturn: []interface{}{[]string{"rl404"}, http.StatusOK, nil},
			publishCalled:   true,
			publishReturn:   []interface{}{errDummy},
			expectedCode:    http.StatusInternalServerError,
			expectedError:   errDummy,
		},
		{
			name:            "ok",
			limit:           1,
			userAnimeReturn: []interface{}{[]string{"rl404"}, http.StatusOK, nil},
			publishCalled:   true,
			publishReturn:   []interface{}{nil},
			expectedResult:  1,
			expectedCode:    http.StatusOK,
			expectedError:   nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.userAnimeMock.On("GetOldUsernames", ctx).Return(test.userAnimeReturn...).Once()

			if test.publishCalled {
				suite.publisherMock.On("PublishParseUserAnime", ctx, "rl404", "", false).Return(test.publishReturn...).Once()
			}

			res, code, err := suite.service.QueueOldUserAnime(ctx, test.limit)
			suite.Equal(test.expectedResult, res)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}
