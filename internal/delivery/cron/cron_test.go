package cron_test

import (
	"errors"
	"testing"

	"github.com/newrelic/go-agent/v3/newrelic"
	"github.com/rl404/akatsuki/internal/delivery/cron"
	"github.com/rl404/akatsuki/internal/utils"
	mockService "github.com/rl404/akatsuki/tests/mocks/service"
	"github.com/stretchr/testify/suite"
)

var errDummy = errors.New("dummy error")

type testSuite struct {
	suite.Suite
	serviceMock *mockService.Service
	cron        *cron.Cron
}

func TestConsumer(t *testing.T) {
	suite.Run(t, new(testSuite))
}

func (suite *testSuite) SetupSuite() {
	utils.InitLog(7, true, false)
	suite.serviceMock = new(mockService.Service)
	nr, _ := newrelic.NewApplication(newrelic.ConfigEnabled(false))
	suite.cron = cron.New(suite.serviceMock, nr)
}

func (suite *testSuite) TearDownSuite() {
	suite.serviceMock.AssertExpectations(suite.T())
}

func (suite *testSuite) TestPanic() {
	cron.New(nil, nil).Fill(1)
}
