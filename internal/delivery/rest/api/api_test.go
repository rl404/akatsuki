package api_test

import (
	"errors"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/rl404/akatsuki/internal/delivery/rest/api"
	mockService "github.com/rl404/akatsuki/tests/mocks/service"
	"github.com/stretchr/testify/suite"
)

var errDummy = errors.New("dummy error")

type testSuite struct {
	suite.Suite
	serviceMock *mockService.Service
	api         *api.API
}

func TestAPI(t *testing.T) {
	suite.Run(t, new(testSuite))
}

func (suite *testSuite) SetupSuite() {
	suite.serviceMock = new(mockService.Service)
	suite.api = api.New(suite.serviceMock, nil)
}

func (suite *testSuite) TearDownSuite() {
	suite.serviceMock.AssertExpectations(suite.T())
}

func (suite *testSuite) TestRegister() {
	suite.api.Register(chi.NewMux())
}
