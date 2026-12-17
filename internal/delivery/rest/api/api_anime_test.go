package api_test

import (
	"context"
	"errors"
	"net/http"

	"github.com/rl404/akatsuki/internal/delivery/rest/api"
	"github.com/rl404/akatsuki/internal/service"
	testUtils "github.com/rl404/akatsuki/tests/utils"
	"github.com/stretchr/testify/mock"
)

func (suite *testSuite) TestHandleGetAnimeByID() {
	ctx := context.Background()
	errDummy := errors.New("dummy error")

	tests := []struct {
		name           string
		animeID        string
		serviceCalled  bool
		serviceParams  []interface{}
		serviceReturns []interface{}
		expectedCode   int
		expectedBody   string
	}{
		{
			name:         "error-invalid anime id",
			animeID:      "",
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"status":400,"message":"invalid anime id","data":null,"meta":null}`,
		},
		{
			name:           "error-service",
			animeID:        "1",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, service.GetAnimeByIDRequest{ID: 1}},
			serviceReturns: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedBody:   `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name:           "ok",
			animeID:        "1",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, service.GetAnimeByIDRequest{ID: 1}},
			serviceReturns: []interface{}{&service.Anime{ID: 1}, http.StatusOK, nil},
			expectedCode:   http.StatusOK,
			expectedBody:   `{"status":200,"message":"ok","data":{"id":1,"title":"","alternative_titles":{"synonyms":null,"english":"","japanese":""},"picture":"","start_date":{"year":0,"month":0,"day":0},"end_date":{"year":0,"month":0,"day":0},"synopsis":"","background":"","nsfw":false,"type":"","status":"","episode":{"count":0,"duration":0},"season":null,"broadcast":null,"source":"","rating":"","mean":0,"rank":0,"popularity":0,"member":0,"voter":0,"stats":{"status":{"watching":0,"completed":0,"on_hold":0,"dropped":0,"planned":0}},"genres":null,"pictures":null,"related":null,"studios":null},"meta":null}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			req, err := http.NewRequestWithContext(testUtils.WithChiRouteParamsCtx(ctx, map[string]string{
				"animeID": test.animeID,
			}), http.MethodGet, "/anime/1", nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("GetAnimeByID", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			api.New(suite.serviceMock).HandleGetAnimeByID(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}
