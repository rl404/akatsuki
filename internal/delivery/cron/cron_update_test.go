package cron_test

import (
	"github.com/stretchr/testify/mock"
)

func (suite *testSuite) TestUpdate() {
	tests := []struct {
		name            string
		limit           int
		releasingReturn []interface{}
		finishedCalled  bool
		finishedReturn  []interface{}
		notYetCalled    bool
		notYetReturn    []interface{}
		usernameCalled  bool
		usernameReturn  []interface{}
		expectedError   error
	}{
		{
			name:            "error-releasing",
			limit:           1,
			releasingReturn: []interface{}{0, 0, errDummy},
			expectedError:   errDummy,
		},
		{
			name:            "error-finished",
			limit:           1,
			releasingReturn: []interface{}{1, 0, nil},
			finishedCalled:  true,
			finishedReturn:  []interface{}{0, 0, errDummy},
			expectedError:   errDummy,
		},
		{
			name:            "error-not-yet",
			limit:           1,
			releasingReturn: []interface{}{1, 0, nil},
			finishedCalled:  true,
			finishedReturn:  []interface{}{1, 0, nil},
			notYetCalled:    true,
			notYetReturn:    []interface{}{0, 0, errDummy},
			expectedError:   errDummy,
		},
		{
			name:            "error-username",
			limit:           1,
			releasingReturn: []interface{}{1, 0, nil},
			finishedCalled:  true,
			finishedReturn:  []interface{}{1, 0, nil},
			notYetCalled:    true,
			notYetReturn:    []interface{}{1, 0, nil},
			usernameCalled:  true,
			usernameReturn:  []interface{}{0, 0, errDummy},
			expectedError:   errDummy,
		},
		{
			name:            "ok",
			limit:           1,
			releasingReturn: []interface{}{1, 0, nil},
			finishedCalled:  true,
			finishedReturn:  []interface{}{1, 0, nil},
			notYetCalled:    true,
			notYetReturn:    []interface{}{1, 0, nil},
			usernameCalled:  true,
			usernameReturn:  []interface{}{1, 0, nil},
			expectedError:   nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			suite.serviceMock.On("QueueOldReleasingAnime", mock.Anything, 1).Return(test.releasingReturn...).Once()

			if test.finishedCalled {
				suite.serviceMock.On("QueueOldFinishedAnime", mock.Anything, 1).Return(test.finishedReturn...).Once()
			}

			if test.notYetCalled {
				suite.serviceMock.On("QueueOldNotYetAnime", mock.Anything, 1).Return(test.notYetReturn...).Once()
			}

			if test.usernameCalled {
				suite.serviceMock.On("QueueOldUserAnime", mock.Anything, 1).Return(test.usernameReturn...).Once()
			}

			err := suite.cron.Update(test.limit)
			suite.Equal(test.expectedError, err)
		})
	}
}
