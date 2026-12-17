package service_test

import (
	"errors"
	"testing"

	"github.com/rl404/akatsuki/internal/service"
	mockAnime "github.com/rl404/akatsuki/tests/mocks/domain/anime"
	mockEmptyID "github.com/rl404/akatsuki/tests/mocks/domain/empty_id"
	mockGenre "github.com/rl404/akatsuki/tests/mocks/domain/genre"
	mockMal "github.com/rl404/akatsuki/tests/mocks/domain/mal"
	mockPublisher "github.com/rl404/akatsuki/tests/mocks/domain/publisher"
	mockStudio "github.com/rl404/akatsuki/tests/mocks/domain/studio"
	mockUserAnime "github.com/rl404/akatsuki/tests/mocks/domain/user_anime"
	"github.com/stretchr/testify/suite"
)

var errDummy = errors.New("dummy error")

type testSuite struct {
	suite.Suite
	animeMock     *mockAnime.Repository
	emptyIDMock   *mockEmptyID.Repository
	userAnimeMock *mockUserAnime.Repository
	genreMock     *mockGenre.Repository
	studioMock    *mockStudio.Repository
	publisherMock *mockPublisher.Repository
	malMock       *mockMal.Repository
	service       service.Service
}

func TestService(t *testing.T) {
	suite.Run(t, new(testSuite))
}

func (suite *testSuite) SetupSuite() {
	suite.animeMock = new(mockAnime.Repository)
	suite.emptyIDMock = new(mockEmptyID.Repository)
	suite.userAnimeMock = new(mockUserAnime.Repository)
	suite.genreMock = new(mockGenre.Repository)
	suite.studioMock = new(mockStudio.Repository)
	suite.publisherMock = new(mockPublisher.Repository)
	suite.malMock = new(mockMal.Repository)
	suite.service = service.New(suite.animeMock, suite.genreMock, suite.studioMock, suite.userAnimeMock, suite.emptyIDMock, suite.publisherMock, suite.malMock)
}

func (suite *testSuite) TearDownSuite() {
	suite.animeMock.AssertExpectations(suite.T())
	suite.emptyIDMock.AssertExpectations(suite.T())
	suite.userAnimeMock.AssertExpectations(suite.T())
	suite.genreMock.AssertExpectations(suite.T())
	suite.studioMock.AssertExpectations(suite.T())
	suite.publisherMock.AssertExpectations(suite.T())
	suite.malMock.AssertExpectations(suite.T())
}
