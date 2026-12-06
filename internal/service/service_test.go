package service_test

import (
	"testing"

	mockAnime "github.com/rl404/akatsuki/tests/mocks/domain/anime"
	mockEmptyID "github.com/rl404/akatsuki/tests/mocks/domain/empty_id"
	mockGenre "github.com/rl404/akatsuki/tests/mocks/domain/genre"
	mockPublisher "github.com/rl404/akatsuki/tests/mocks/domain/publisher"
	mockStudio "github.com/rl404/akatsuki/tests/mocks/domain/studio"
	"github.com/stretchr/testify/suite"
)

type testSuite struct {
	suite.Suite
	animeMock     *mockAnime.Repository
	emptyIDMock   *mockEmptyID.Repository
	genreMock     *mockGenre.Repository
	studioMock    *mockStudio.Repository
	publisherMock *mockPublisher.Repository
}

func TestService(t *testing.T) {
	suite.Run(t, &testSuite{
		animeMock:     new(mockAnime.Repository),
		emptyIDMock:   new(mockEmptyID.Repository),
		genreMock:     new(mockGenre.Repository),
		studioMock:    new(mockStudio.Repository),
		publisherMock: new(mockPublisher.Repository),
	})
}
