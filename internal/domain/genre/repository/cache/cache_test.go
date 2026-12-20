package cache_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/rl404/akatsuki/internal/domain/genre/entity"
	"github.com/rl404/akatsuki/internal/domain/genre/repository/cache"
	mockCacher "github.com/rl404/akatsuki/tests/mocks/cacher"
	mockRepository "github.com/rl404/akatsuki/tests/mocks/domain/genre"
	"github.com/stretchr/testify/suite"
)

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

func (suite *testSuite) TestBatchUpdate() {
	ctx := context.Background()
	data := []entity.Genre{{ID: 1, Name: "action"}}

	suite.repoMock.On("BatchUpdate", ctx, data).Return(http.StatusOK, nil).Once()

	code, err := suite.cache.BatchUpdate(ctx, data)
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}

func (suite *testSuite) TestGetByIDs() {
	ctx := context.Background()
	ids := []int64{1, 2}
	genres := []*entity.Genre{{ID: 1, Name: "action"}}

	suite.repoMock.On("GetByIDs", ctx, ids).Return(genres, http.StatusOK, nil).Once()

	res, code, err := suite.cache.GetByIDs(ctx, ids)
	suite.Equal(genres, res)
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}

func (suite *testSuite) TestGet() {
	ctx := context.Background()
	request := entity.GetRequest{Name: "action", Page: 2, Limit: 10}
	genres := []*entity.Genre{{ID: 1, Name: "action"}}

	suite.repoMock.On("Get", ctx, request).Return(genres, 1, http.StatusOK, nil).Once()

	res, total, code, err := suite.cache.Get(ctx, request)
	suite.Equal(genres, res)
	suite.Equal(1, total)
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}

func (suite *testSuite) TestGetByID() {
	ctx := context.Background()
	genre := &entity.Genre{ID: 1, Name: "action"}

	suite.repoMock.On("GetByID", ctx, int64(1)).Return(genre, http.StatusOK, nil).Once()

	res, code, err := suite.cache.GetByID(ctx, 1)
	suite.Equal(genre, res)
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}

func (suite *testSuite) TestGetHistories() {
	ctx := context.Background()
	request := entity.GetHistoriesRequest{GenreID: 1, StartYear: 2020, EndYear: 2022}
	histories := []entity.History{{Year: 2020, Month: 1, Rank: 1}}

	suite.repoMock.On("GetHistories", ctx, request).Return(histories, http.StatusOK, nil).Once()

	res, code, err := suite.cache.GetHistories(ctx, request)
	suite.Equal(histories, res)
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}
