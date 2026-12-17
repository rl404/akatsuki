package api_test

import (
	"context"
	"net/http"
	"net/url"

	"github.com/rl404/akatsuki/internal/domain/studio/entity"
	"github.com/rl404/akatsuki/internal/service"
	testUtils "github.com/rl404/akatsuki/tests/utils"
	"github.com/stretchr/testify/mock"
)

func (suite *testSuite) TestHandleGetStudios() {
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
			serviceParams:  []interface{}{mock.Anything, service.GetStudiosRequest{}},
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
			serviceParams: []interface{}{mock.Anything, service.GetStudiosRequest{
				Name:  "name",
				Sort:  entity.SortNameAsc,
				Page:  1,
				Limit: 2,
			}},
			serviceReturns: []interface{}{[]service.Studio{{ID: 1}}, &service.Pagination{}, http.StatusOK, nil},
			expectedCode:   http.StatusOK,
			expectedBody:   `{"status":200,"message":"ok","data":[{"id":1,"name":"","count":0,"mean":0,"member":0}],"meta":{"page":0,"limit":0,"total":0}}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			u, _ := url.Parse("/studios")
			q := u.Query()
			for k, v := range test.query {
				q.Set(k, v)
			}
			u.RawQuery = q.Encode()

			req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("GetStudios", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			suite.api.HandleGetStudios(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}

func (suite *testSuite) TestHandleGetStudioByID() {
	ctx := context.Background()

	tests := []struct {
		name           string
		studioID       string
		serviceCalled  bool
		serviceParams  []interface{}
		serviceReturns []interface{}
		expectedCode   int
		expectedBody   string
	}{
		{
			name:         "error-invalid-studio-id",
			studioID:     "",
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"status":400,"message":"invalid studio id","data":null,"meta":null}`,
		},
		{
			name:           "error-service",
			studioID:       "1",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, service.GetStudioByIDRequest{ID: 1}},
			serviceReturns: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedBody:   `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name:           "ok",
			studioID:       "1",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, service.GetStudioByIDRequest{ID: 1}},
			serviceReturns: []interface{}{&service.Studio{ID: 1}, http.StatusOK, nil},
			expectedCode:   http.StatusOK,
			expectedBody:   `{"status":200,"message":"ok","data":{"id":1,"name":"","count":0,"mean":0,"member":0},"meta":null}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			req, err := http.NewRequestWithContext(testUtils.WithChiRouteParamsCtx(ctx, map[string]string{
				"studioID": test.studioID,
			}), http.MethodGet, "/studios/1", nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("GetStudioByID", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			suite.api.HandleGetStudioByID(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}

func (suite *testSuite) TestHandleGetStudioHistoriesByID() {
	ctx := context.Background()

	tests := []struct {
		name           string
		studioID       string
		query          map[string]string
		serviceCalled  bool
		serviceParams  []interface{}
		serviceReturns []interface{}
		expectedCode   int
		expectedBody   string
	}{
		{
			name:         "error-invalid-studio-id",
			studioID:     "",
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"status":400,"message":"invalid studio id","data":null,"meta":null}`,
		},
		{
			name:           "error-service",
			studioID:       "1",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, service.GetStudioHistoriesRequest{ID: 1}},
			serviceReturns: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedBody:   `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name:     "ok",
			studioID: "1",
			query: map[string]string{
				"start_year": "2022",
				"end_year":   "2023",
				"group":      "MONTHLY",
			},
			serviceCalled: true,
			serviceParams: []interface{}{mock.Anything, service.GetStudioHistoriesRequest{
				ID:        1,
				StartYear: 2022,
				EndYear:   2023,
				Group:     entity.Monthly,
			}},
			serviceReturns: []interface{}{[]service.StudioHistory{{
				Year: 2022,
			}}, http.StatusOK, nil},
			expectedCode: http.StatusOK,
			expectedBody: `{"status":200,"message":"ok","data":[{"year":2022,"month":0,"mean":0,"rank":0,"popularity":0,"member":0,"voter":0,"count":0}],"meta":null}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			u, _ := url.Parse("/studio/1/history")
			q := u.Query()
			for k, v := range test.query {
				q.Set(k, v)
			}
			u.RawQuery = q.Encode()

			req, err := http.NewRequestWithContext(testUtils.WithChiRouteParamsCtx(ctx, map[string]string{
				"studioID": test.studioID,
			}), http.MethodGet, u.String(), nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("GetStudioHistoriesByID", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			suite.api.HandleGetStudioHistoriesByID(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}
