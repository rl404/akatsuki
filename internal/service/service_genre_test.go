package service_test

import (
	"context"
	"net/http"
	"time"

	"github.com/rl404/akatsuki/internal/domain/genre/entity"
	"github.com/rl404/akatsuki/internal/errors"
	"github.com/rl404/akatsuki/internal/service"
)

func (suite *testSuite) TestGetGenres() {
	ctx := context.Background()

	tests := []struct {
		name               string
		data               service.GetGenresRequest
		genreGetCalled     bool
		genreGetReturn     []interface{}
		expectedData       []service.Genre
		expectedPagination *service.Pagination
		expectedCode       int
		expectedError      error
	}{
		{
			name: "error-validate",
			data: service.GetGenresRequest{
				Page: -1,
			},
			expectedCode:  http.StatusBadRequest,
			expectedError: errors.ErrGTEField("page", "1"),
		},
		{
			name:           "error-get",
			data:           service.GetGenresRequest{},
			genreGetCalled: true,
			genreGetReturn: []interface{}{nil, 0, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedError:  errDummy,
		},
		{
			name:           "ok",
			data:           service.GetGenresRequest{},
			genreGetCalled: true,
			genreGetReturn: []interface{}{[]*entity.Genre{{
				ID:     1,
				Name:   "name",
				Count:  2,
				Mean:   3,
				Member: 4,
			}}, 1, http.StatusOK, nil},
			expectedData: []service.Genre{{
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
			if test.genreGetCalled {
				suite.genreMock.On("Get", ctx, entity.GetRequest{
					Sort:  entity.SortNameAsc,
					Page:  1,
					Limit: 20,
				}).Return(test.genreGetReturn...).Once()
			}

			data, pagination, code, err := suite.service.GetGenres(ctx, test.data)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedPagination, pagination)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestGetGenreByID() {
	ctx := context.Background()

	tests := []struct {
		name           string
		data           service.GetGenreByIDRequest
		genreGetCalled bool
		genreGetReturn []interface{}
		expectedData   *service.Genre
		expectedCode   int
		expectedError  error
	}{
		{
			name:          "error-validate",
			data:          service.GetGenreByIDRequest{ID: -1},
			expectedCode:  http.StatusBadRequest,
			expectedError: errors.ErrGTField("id", "0"),
		},
		{
			name:           "error-get",
			data:           service.GetGenreByIDRequest{ID: 1},
			genreGetCalled: true,
			genreGetReturn: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedError:  errDummy,
		},
		{
			name:           "ok",
			data:           service.GetGenreByIDRequest{ID: 1},
			genreGetCalled: true,
			genreGetReturn: []interface{}{&entity.Genre{
				ID:     1,
				Name:   "name",
				Count:  2,
				Mean:   3,
				Member: 4,
			}, http.StatusOK, nil},
			expectedData: &service.Genre{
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
			if test.genreGetCalled {
				suite.genreMock.On("GetByID", ctx, int64(1)).Return(test.genreGetReturn...).Once()
			}

			data, code, err := suite.service.GetGenreByID(ctx, test.data)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}

func (suite *testSuite) TestGetGenreHistoriesByID() {
	ctx := context.Background()
	year := time.Now().Year()

	tests := []struct {
		name           string
		data           service.GetGenreHistoriesRequest
		genreGetCalled bool
		genreGetArgs   []interface{}
		genreGetReturn []interface{}
		expectedData   []service.GenreHistory
		expectedCode   int
		expectedError  error
	}{
		{
			name: "error-validate",
			data: service.GetGenreHistoriesRequest{
				ID: -1,
			},
			expectedCode:  http.StatusBadRequest,
			expectedError: errors.ErrGTField("id", "0"),
		},
		{
			name: "error-get",
			data: service.GetGenreHistoriesRequest{
				ID: 1,
			},
			genreGetCalled: true,
			genreGetArgs: []interface{}{ctx, entity.GetHistoriesRequest{
				GenreID:   1,
				StartYear: year - 3,
				EndYear:   year,
				Group:     entity.Monthly,
			}},
			genreGetReturn: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedError:  errDummy,
		},
		{
			name: "ok",
			data: service.GetGenreHistoriesRequest{
				ID:    1,
				Group: entity.Yearly,
			},
			genreGetCalled: true,
			genreGetArgs: []interface{}{ctx, entity.GetHistoriesRequest{
				GenreID:   1,
				StartYear: year - 20,
				EndYear:   year,
				Group:     entity.Yearly,
			}},
			genreGetReturn: []interface{}{[]entity.History{{
				Year:       1,
				Month:      2,
				Mean:       3,
				Rank:       4,
				Popularity: 5,
				Member:     6,
				Voter:      7,
				Count:      8,
			}}, http.StatusOK, nil},
			expectedData: []service.GenreHistory{{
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
			if test.genreGetCalled {
				suite.genreMock.On("GetHistories", test.genreGetArgs...).Return(test.genreGetReturn...).Once()
			}

			data, code, err := suite.service.GetGenreHistoriesByID(ctx, test.data)
			suite.Equal(test.expectedData, data)
			suite.Equal(test.expectedCode, code)
			suite.Equal(test.expectedError, err)
		})
	}
}
