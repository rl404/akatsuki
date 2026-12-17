package service_test

import (
	"context"
	"net/http"
	"time"

	"github.com/rl404/akatsuki/internal/domain/studio/entity"
	"github.com/rl404/akatsuki/internal/errors"
	"github.com/rl404/akatsuki/internal/service"
)

func (suite *testSuite) TestGetStudios() {
	ctx := context.Background()

	tests := []struct {
		name               string
		data               service.GetStudiosRequest
		studioGetCalled    bool
		studioGetReturn    []interface{}
		expectedData       []service.Studio
		expectedPagination *service.Pagination
		expectedCode       int
		expectedError      error
	}{
		{
			name: "error-validate",
			data: service.GetStudiosRequest{
				Page: -1,
			},
			expectedCode:  http.StatusBadRequest,
			expectedError: errors.ErrGTEField("page", "1"),
		},
		{
			name:            "error-get",
			data:            service.GetStudiosRequest{},
			studioGetCalled: true,
			studioGetReturn: []interface{}{nil, 0, http.StatusInternalServerError, errDummy},
			expectedCode:    http.StatusInternalServerError,
			expectedError:   errDummy,
		},
		{
			name:            "ok",
			data:            service.GetStudiosRequest{},
			studioGetCalled: true,
			studioGetReturn: []interface{}{[]*entity.Studio{{
				ID:     1,
				Name:   "name",
				Count:  2,
				Mean:   3,
				Member: 4,
			}}, 1, http.StatusOK, nil},
			expectedData: []service.Studio{{
				ID:     1,
				Name:   "name",
				Count:  2,
				Mean:   3,
				Member: 4,
			}},
			expectedPagination: &service.Pagination{
				Page:  1,
				Limit: 20,
				Total: 1,
			},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			if test.studioGetCalled {
				suite.studioMock.On("Get", ctx, entity.GetRequest{
					Sort:  entity.SortNameAsc,
					Page:  1,
					Limit: 20,
				}).Return(test.studioGetReturn...).Once()
			}

			data, pagination, code, err := suite.service.GetStudios(ctx, test.data)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedPagination, pagination)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestGetStudioByID() {
	ctx := context.Background()

	tests := []struct {
		name            string
		data            service.GetStudioByIDRequest
		studioGetCalled bool
		studioGetReturn []interface{}
		expectedData    *service.Studio
		expectedCode    int
		expectedError   error
	}{
		{
			name:          "error-validate",
			data:          service.GetStudioByIDRequest{ID: -1},
			expectedCode:  http.StatusBadRequest,
			expectedError: errors.ErrGTField("id", "0"),
		},
		{
			name:            "error-get",
			data:            service.GetStudioByIDRequest{ID: 1},
			studioGetCalled: true,
			studioGetReturn: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:    http.StatusInternalServerError,
			expectedError:   errDummy,
		},
		{
			name:            "ok",
			data:            service.GetStudioByIDRequest{ID: 1},
			studioGetCalled: true,
			studioGetReturn: []interface{}{&entity.Studio{
				ID:     1,
				Name:   "name",
				Count:  2,
				Mean:   3,
				Member: 4,
			}, http.StatusOK, nil},
			expectedData: &service.Studio{
				ID:     1,
				Name:   "name",
				Count:  2,
				Mean:   3,
				Member: 4,
			},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			if test.studioGetCalled {
				suite.studioMock.On("GetByID", ctx, int64(1)).Return(test.studioGetReturn...).Once()
			}

			data, code, err := suite.service.GetStudioByID(ctx, test.data)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestGetStudioHistoriesByID() {
	ctx := context.Background()
	year := time.Now().Year()

	tests := []struct {
		name            string
		data            service.GetStudioHistoriesRequest
		studioGetCalled bool
		studioGetArgs   []interface{}
		studioGetReturn []interface{}
		expectedData    []service.StudioHistory
		expectedCode    int
		expectedError   error
	}{
		{
			name: "error-validate",
			data: service.GetStudioHistoriesRequest{
				ID: -1,
			},
			expectedCode:  http.StatusBadRequest,
			expectedError: errors.ErrGTField("id", "0"),
		},
		{
			name: "error-get",
			data: service.GetStudioHistoriesRequest{
				ID: 1,
			},
			studioGetCalled: true,
			studioGetArgs: []interface{}{ctx, entity.GetHistoriesRequest{
				StudioID:  1,
				StartYear: year - 3,
				EndYear:   year,
				Group:     entity.Monthly,
			}},
			studioGetReturn: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:    http.StatusInternalServerError,
			expectedError:   errDummy,
		},
		{
			name: "ok",
			data: service.GetStudioHistoriesRequest{
				ID:    1,
				Group: entity.Yearly,
			},
			studioGetCalled: true,
			studioGetArgs: []interface{}{ctx, entity.GetHistoriesRequest{
				StudioID:  1,
				StartYear: year - 20,
				EndYear:   year,
				Group:     entity.Yearly,
			}},
			studioGetReturn: []interface{}{[]entity.History{{
				Year:       1,
				Month:      2,
				Mean:       3,
				Rank:       4,
				Popularity: 5,
				Member:     6,
				Voter:      7,
				Count:      8,
			}}, http.StatusOK, nil},
			expectedData: []service.StudioHistory{{
				Year:       1,
				Month:      2,
				Mean:       3,
				Rank:       4,
				Popularity: 5,
				Member:     6,
				Voter:      7,
				Count:      8,
			}},
			expectedCode:  http.StatusOK,
			expectedError: nil,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			if test.studioGetCalled {
				suite.studioMock.On("GetHistories", test.studioGetArgs...).Return(test.studioGetReturn...).Once()
			}

			data, code, err := suite.service.GetStudioHistoriesByID(ctx, test.data)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}
