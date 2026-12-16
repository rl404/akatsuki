package cache_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/rl404/akatsuki/internal/domain/user_anime/entity"
	"github.com/rl404/akatsuki/internal/domain/user_anime/repository/cache"
	mockCacher "github.com/rl404/akatsuki/tests/mocks/cacher"
	mockRepository "github.com/rl404/akatsuki/tests/mocks/domain/user_anime"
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

func (suite *testSuite) TestGet() {
	ctx := context.Background()
	data := entity.GetUserAnimeRequest{Username: "rl404"}
	userAnime := []*entity.UserAnime{{ID: 1}}

	suite.repoMock.On("Get", ctx, data).Return(userAnime, 1, http.StatusOK, nil).Once()

	res, total, code, err := suite.cache.Get(ctx, data)
	suite.Equal(userAnime, res)
	suite.Equal(1, total)
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}

func (suite *testSuite) TestUpdate() {
	ctx := context.Background()
	data := entity.UserAnime{Username: "rl404"}

	suite.repoMock.On("Update", ctx, data).Return(http.StatusOK, nil).Once()

	code, err := suite.cache.Update(ctx, data)
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}

func (suite *testSuite) TestIsOld() {
	ctx := context.Background()

	suite.repoMock.On("IsOld", ctx, "rl404").Return(true, http.StatusOK, nil).Once()

	res, code, err := suite.cache.IsOld(ctx, "rl404")
	suite.Equal(true, res)
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}

func (suite *testSuite) TestGetOldUsernames() {
	ctx := context.Background()

	suite.repoMock.On("GetOldUsernames", ctx).Return([]string{"rl404"}, http.StatusOK, nil).Once()

	res, code, err := suite.cache.GetOldUsernames(ctx)
	suite.Equal([]string{"rl404"}, res)
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}

func (suite *testSuite) TestDeleteNotInList() {
	ctx := context.Background()

	suite.repoMock.On("DeleteNotInList", ctx, "rl404", []int64{1}, entity.StatusCompleted).Return(http.StatusOK, nil).Once()

	code, err := suite.cache.DeleteNotInList(ctx, "rl404", []int64{1}, entity.StatusCompleted)
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}

func (suite *testSuite) TestDeleteByAnimeID() {
	ctx := context.Background()

	suite.repoMock.On("DeleteByAnimeID", ctx, int64(1)).Return(http.StatusOK, nil).Once()

	code, err := suite.cache.DeleteByAnimeID(ctx, 1)
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}

func (suite *testSuite) TestDeleteByUsername() {
	ctx := context.Background()

	suite.repoMock.On("DeleteByUsername", ctx, "rl404").Return(http.StatusOK, nil).Once()

	code, err := suite.cache.DeleteByUsername(ctx, "rl404")
	suite.Equal(http.StatusOK, code)
	suite.Nil(err)
}
