package cache_test

import (
	"context"
	_errors "errors"
	"net/http"
	"testing"

	"github.com/rl404/akatsuki/internal/domain/empty_id/repository/cache"
	"github.com/rl404/akatsuki/internal/errors"
	"github.com/rl404/akatsuki/internal/utils"
	mockCacher "github.com/rl404/akatsuki/tests/mocks/cacher"
	mockRepository "github.com/rl404/akatsuki/tests/mocks/domain/empty_id"
	"github.com/stretchr/testify/suite"
)

var errDummy = _errors.New("dummy error")

type testSuite struct {
	suite.Suite
	cacherMock *mockCacher.Cacher
	repoMock   *mockRepository.Repository
	cache      *cache.Cache
}

func TestCache(t *testing.T) {
	suite.Run(t, new(testSuite))
}

func (suite *testSuite) SetupSuite() {
	suite.cacherMock = new(mockCacher.Cacher)
	suite.repoMock = new(mockRepository.Repository)
	suite.cache = cache.New(suite.cacherMock, suite.repoMock)
}

func (suite *testSuite) TearDownSuite() {
	suite.cacherMock.AssertExpectations(suite.T())
	suite.repoMock.AssertExpectations(suite.T())
}

func (suite *testSuite) TestGet() {
	ctx := context.Background()

	var emptyData int64
	key := utils.GetKey("empty-id", 1)

	tests := []struct {
		name            string
		id              int64
		cacheGetParams  []interface{}
		cacherGetReturn error
		repoCalled      bool
		repoParams      []interface{}
		repoReturn      []interface{}
		cacherSetCalled bool
		cacherSetParams []interface{}
		cacherSetReturn error
		expectedReturn  int64
		expectedCode    int
		expectedError   error
	}{
		{
			name:           "from-cache",
			id:             1,
			cacheGetParams: []interface{}{ctx, key, &emptyData},
			expectedReturn: 0,
			expectedCode:   http.StatusOK,
			expectedError:  nil,
		},
		{
			name:            "error-get",
			id:              1,
			cacheGetParams:  []interface{}{ctx, key, &emptyData},
			cacherGetReturn: errDummy,
			repoCalled:      true,
			repoParams:      []interface{}{ctx, int64(1)},
			repoReturn:      []interface{}{int64(0), http.StatusInternalServerError, errDummy},
			expectedReturn:  0,
			expectedCode:    http.StatusInternalServerError,
			expectedError:   errDummy,
		},
		{
			name:            "error-set",
			id:              1,
			cacheGetParams:  []interface{}{ctx, key, &emptyData},
			cacherGetReturn: errDummy,
			repoCalled:      true,
			repoParams:      []interface{}{ctx, int64(1)},
			repoReturn:      []interface{}{int64(1), http.StatusOK, nil},
			cacherSetCalled: true,
			cacherSetParams: []interface{}{ctx, key, int64(1)},
			cacherSetReturn: errDummy,
			expectedReturn:  0,
			expectedCode:    http.StatusInternalServerError,
			expectedError:   errors.ErrInternalCache,
		},
		{
			name:            "ok",
			id:              1,
			cacheGetParams:  []interface{}{ctx, key, &emptyData},
			cacherGetReturn: errDummy,
			repoCalled:      true,
			repoParams:      []interface{}{ctx, int64(1)},
			repoReturn:      []interface{}{int64(1), http.StatusOK, nil},
			cacherSetCalled: true,
			cacherSetParams: []interface{}{ctx, key, int64(1)},
			expectedReturn:  1,
			expectedCode:    http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.cacherMock.On("Get", test.cacheGetParams...).Return(test.cacherGetReturn).Once()

			if test.repoCalled {
				suite.repoMock.On("Get", test.repoParams...).Return(test.repoReturn...).Once()
			}

			if test.cacherSetCalled {
				suite.cacherMock.On("Set", test.cacherSetParams...).Return(test.cacherSetReturn).Once()
			}

			res, code, err := suite.cache.Get(ctx, test.id)
			suite.Equal(test.expectedReturn, res)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestCreate() {
	ctx := context.Background()
	key := utils.GetKey("empty-id", 1)

	tests := []struct {
		name          string
		id            int64
		repoParams    []interface{}
		repoReturn    []interface{}
		cacherCalled  bool
		cacherParams  []interface{}
		cacherReturn  error
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error-create",
			id:            1,
			repoParams:    []interface{}{ctx, int64(1)},
			repoReturn:    []interface{}{http.StatusInternalServerError, errDummy},
			expectedCode:  http.StatusInternalServerError,
			expectedError: errDummy,
		},
		{
			name:          "error-set",
			id:            1,
			repoParams:    []interface{}{ctx, int64(1)},
			repoReturn:    []interface{}{http.StatusOK, nil},
			cacherCalled:  true,
			cacherParams:  []interface{}{ctx, key, true},
			cacherReturn:  errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalCache,
		},
		{
			name:         "ok",
			id:           1,
			repoParams:   []interface{}{ctx, int64(1)},
			repoReturn:   []interface{}{http.StatusOK, nil},
			cacherCalled: true,
			cacherParams: []interface{}{ctx, key, true},
			expectedCode: http.StatusCreated,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.repoMock.On("Create", test.repoParams...).Return(test.repoReturn...).Once()

			if test.cacherCalled {
				suite.cacherMock.On("Set", test.cacherParams...).Return(test.cacherReturn).Once()
			}

			code, err := suite.cache.Create(ctx, test.id)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestDelete() {
	ctx := context.Background()
	key := utils.GetKey("empty-id", 1)

	tests := []struct {
		name          string
		id            int64
		repoParams    []interface{}
		repoReturn    []interface{}
		cacherCalled  bool
		cacherParams  []interface{}
		cacherReturn  error
		expectedCode  int
		expectedError error
	}{
		{
			name:          "error-repo",
			id:            1,
			repoParams:    []interface{}{ctx, int64(1)},
			repoReturn:    []interface{}{http.StatusInternalServerError, errDummy},
			expectedCode:  http.StatusInternalServerError,
			expectedError: errDummy,
		},
		{
			name:          "error-delete",
			id:            1,
			repoParams:    []interface{}{ctx, int64(1)},
			repoReturn:    []interface{}{http.StatusOK, nil},
			cacherCalled:  true,
			cacherParams:  []interface{}{ctx, key},
			cacherReturn:  errDummy,
			expectedCode:  http.StatusInternalServerError,
			expectedError: errors.ErrInternalCache,
		},
		{
			name:         "ok",
			id:           1,
			repoParams:   []interface{}{ctx, int64(1)},
			repoReturn:   []interface{}{http.StatusOK, nil},
			cacherCalled: true,
			cacherParams: []interface{}{ctx, key},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.repoMock.On("Delete", test.repoParams...).Return(test.repoReturn...).Once()

			if test.cacherCalled {
				suite.cacherMock.On("Delete", test.cacherParams...).Return(test.cacherReturn).Once()
			}

			code, err := suite.cache.Delete(ctx, test.id)
			suite.Equal(test.expectedCode, code)
			suite.ErrorIs(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestGetIDs() {
	ctx := context.Background()

	suite.repoMock.On("GetIDs", ctx).Return([]int64{1}, http.StatusOK, nil).Once()

	res, code, err := suite.cache.GetIDs(ctx)
	suite.Equal([]int64{1}, res)
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}
