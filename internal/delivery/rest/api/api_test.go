package api_test

import (
	"testing"

	mockService "github.com/rl404/akatsuki/tests/mocks/service"
	"github.com/stretchr/testify/suite"
)

type testSuite struct {
	suite.Suite
	serviceMock *mockService.Service
}

func TestAPI(t *testing.T) {
	suite.Run(t, &testSuite{
		serviceMock: new(mockService.Service),
	})
}
