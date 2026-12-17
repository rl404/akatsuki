package api_test

import (
	"context"
	"net/http"
	"net/url"

	"github.com/rl404/akatsuki/internal/domain/genre/entity"
	"github.com/rl404/akatsuki/internal/service"
	testUtils "github.com/rl404/akatsuki/tests/utils"
	"github.com/stretchr/testify/mock"
)

func (suite *testSuite) TestHandleGetGenres() {
	ctx := context.Background()

	tests := []struct {
		name           string
		query          map[string]string
		serviceCalled  bool
		serviceParams  []interface{}
		serviceReturns []interface{}
		expectedCode   int
		expectedBody   string
	}{
		{
			name:           "error",
			query:          map[string]string{},
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, service.GetGenresRequest{}},
			serviceReturns: []interface{}{nil, nil, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedBody:   `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name: "ok",
			query: map[string]string{
				"name":  "name",
				"sort":  "NAME",
				"page":  "1",
				"limit": "2",
			},
			serviceCalled: true,
			serviceParams: []interface{}{mock.Anything, service.GetGenresRequest{
				Name:  "name",
				Sort:  entity.SortNameAsc,
				Page:  1,
				Limit: 2,
			}},
			serviceReturns: []interface{}{[]service.Genre{{ID: 1}}, &service.Pagination{}, http.StatusOK, nil},
			expectedCode:   http.StatusOK,
			expectedBody:   `{"status":200,"message":"ok","data":[{"id":1,"name":"","count":0,"mean":0,"member":0}],"meta":{"page":0,"limit":0,"total":0}}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			u, _ := url.Parse("/genres")
			q := u.Query()
			for k, v := range test.query {
				q.Set(k, v)
			}
			u.RawQuery = q.Encode()

			req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("GetGenres", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			suite.api.HandleGetGenres(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}

func (suite *testSuite) TestHandleGetGenreByID() {
	ctx := context.Background()

	tests := []struct {
		name           string
		genreID        string
		serviceCalled  bool
		serviceParams  []interface{}
		serviceReturns []interface{}
		expectedCode   int
		expectedBody   string
	}{
		{
			name:         "error-invalid-genre-id",
			genreID:      "",
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"status":400,"message":"invalid genre id","data":null,"meta":null}`,
		},
		{
			name:           "error-service",
			genreID:        "1",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, service.GetGenreByIDRequest{ID: 1}},
			serviceReturns: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedBody:   `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name:           "ok",
			genreID:        "1",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, service.GetGenreByIDRequest{ID: 1}},
			serviceReturns: []interface{}{&service.Genre{ID: 1}, http.StatusOK, nil},
			expectedCode:   http.StatusOK,
			expectedBody:   `{"status":200,"message":"ok","data":{"id":1,"name":"","count":0,"mean":0,"member":0},"meta":null}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			req, err := http.NewRequestWithContext(testUtils.WithChiRouteParamsCtx(ctx, map[string]string{
				"genreID": test.genreID,
			}), http.MethodGet, "/genres/1", nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("GetGenreByID", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			suite.api.HandleGetGenreByID(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}

func (suite *testSuite) TestHandleGetGenreHistoriesByID() {
	ctx := context.Background()

	tests := []struct {
		name           string
		genreID        string
		query          map[string]string
		serviceCalled  bool
		serviceParams  []interface{}
		serviceReturns []interface{}
		expectedCode   int
		expectedBody   string
	}{
		{
			name:         "error-invalid-genre-id",
			genreID:      "",
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"status":400,"message":"invalid genre id","data":null,"meta":null}`,
		},
		{
			name:           "error-service",
			genreID:        "1",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, service.GetGenreHistoriesRequest{ID: 1}},
			serviceReturns: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedBody:   `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name:    "ok",
			genreID: "1",
			query: map[string]string{
				"start_year": "2022",
				"end_year":   "2023",
				"group":      "MONTHLY",
			},
			serviceCalled: true,
			serviceParams: []interface{}{mock.Anything, service.GetGenreHistoriesRequest{
				ID:        1,
				StartYear: 2022,
				EndYear:   2023,
				Group:     entity.Monthly,
			}},
			serviceReturns: []interface{}{[]service.GenreHistory{{
				Year: 2022,
			}}, http.StatusOK, nil},
			expectedCode: http.StatusOK,
			expectedBody: `{"status":200,"message":"ok","data":[{"year":2022,"month":0,"mean":0,"rank":0,"popularity":0,"member":0,"voter":0,"count":0}],"meta":null}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			u, _ := url.Parse("/genre/1/history")
			q := u.Query()
			for k, v := range test.query {
				q.Set(k, v)
			}
			u.RawQuery = q.Encode()

			req, err := http.NewRequestWithContext(testUtils.WithChiRouteParamsCtx(ctx, map[string]string{
				"genreID": test.genreID,
			}), http.MethodGet, u.String(), nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("GetGenreHistoriesByID", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			suite.api.HandleGetGenreHistoriesByID(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}
