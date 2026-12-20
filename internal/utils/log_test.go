package utils_test

import (
	"testing"

	"github.com/rl404/akatsuki/internal/utils"
	mockLog "github.com/rl404/akatsuki/tests/mocks/log"
	"github.com/rl404/fairy/log/nop"
	"github.com/stretchr/testify/suite"
)

type logTestSuite struct {
	suite.Suite
	loggerMock *mockLog.Logger
}

func TestLog(t *testing.T) {
	suite.Run(t, new(logTestSuite))
}

func (suite *logTestSuite) SetupSuite() {
	utils.InitLog(7, true, true)
	suite.loggerMock = new(mockLog.Logger)
	utils.AddLog(suite.loggerMock)
}

func (suite *logTestSuite) TestGetLogger() {
	suite.Run("default", func() {
		l := utils.GetLogger()
		suite.NotNil(l)
	})

	suite.Run("index 1", func() {
		l := utils.GetLogger(1)
		suite.Equal(suite.loggerMock, l)
	})

	suite.Run("index -1", func() {
		l := utils.GetLogger(-1)
		suite.Equal(nop.New(), l)
	})
}

func (suite *logTestSuite) TestLog() {
	suite.loggerMock.On("Log", map[string]interface{}{
		"key": "value",
	})
	utils.Log(map[string]interface{}{
		"key": "value",
	})
}

func (suite *logTestSuite) TestInfo() {
	suite.loggerMock.On("Info", "%s", []interface{}{"info"})
	utils.Info("%s", "info")
}

func (suite *logTestSuite) TestDebug() {
	suite.loggerMock.On("Debug", "%s", []interface{}{"debug"})
	utils.Debug("%s", "debug")
}

func (suite *logTestSuite) TestError() {
	suite.loggerMock.On("Error", "%s", []interface{}{"error"})
	utils.Error("%s", "error")
}
