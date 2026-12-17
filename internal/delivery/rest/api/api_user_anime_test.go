package api_test

import (
	"context"
	"net/http"
	"net/url"

	"github.com/rl404/akatsuki/internal/domain/anime/entity"
	"github.com/rl404/akatsuki/internal/service"
	testUtils "github.com/rl404/akatsuki/tests/utils"
	"github.com/stretchr/testify/mock"
)

func (suite *testSuite) TestHandleGetUserAnime() {
	ctx := context.Background()

	tests := []struct {
		name           string
		username       string
		query          map[string]string
		serviceCalled  bool
		serviceParams  []interface{}
		serviceReturns []interface{}
		expectedCode   int
		expectedBody   string
	}{
		{
			name:           "error",
			username:       "rl404",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, service.GetUserAnimeRequest{Username: "rl404"}},
			serviceReturns: []interface{}{nil, nil, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedBody:   `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name:     "ok",
			username: "rl404",
			query: map[string]string{
				"page":  "1",
				"limit": "2",
			},
			serviceCalled: true,
			serviceParams: []interface{}{mock.Anything, service.GetUserAnimeRequest{
				Username: "rl404",
				Page:     1,
				Limit:    2,
			}},
			serviceReturns: []interface{}{[]service.UserAnime{{
				AnimeID: 1,
			}}, &service.Pagination{
				Page:  1,
				Limit: 2,
				Total: 3,
			}, http.StatusOK, nil},
			expectedCode: http.StatusOK,
			expectedBody: `{"status":200,"message":"ok","data":[{"anime_id":1,"status":"","score":0,"episode":0,"tags":null,"comment":"","updated_at":"0001-01-01T00:00:00Z"}],"meta":{"page":1,"limit":2,"total":3}}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			u, _ := url.Parse("/user/rl404/anime")
			q := u.Query()
			for k, v := range test.query {
				q.Set(k, v)
			}
			u.RawQuery = q.Encode()

			req, err := http.NewRequestWithContext(testUtils.WithChiRouteParamsCtx(ctx, map[string]string{
				"username": test.username,
			}), http.MethodGet, u.String(), nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("GetUserAnime", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			suite.api.HandleGetUserAnime(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}

func (suite *testSuite) TestHandleGetUserAnimeRelations() {
	ctx := context.Background()

	tests := []struct {
		name           string
		username       string
		serviceCalled  bool
		serviceParams  []interface{}
		serviceReturns []interface{}
		expectedCode   int
		expectedBody   string
	}{
		{
			name:           "error",
			username:       "rl404",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, service.GetUserAnimeRelationsRequest{Username: "rl404"}},
			serviceReturns: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedBody:   `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name:          "ok",
			username:      "rl404",
			serviceCalled: true,
			serviceParams: []interface{}{mock.Anything, service.GetUserAnimeRelationsRequest{Username: "rl404"}},
			serviceReturns: []interface{}{&service.UserAnimeRelation{
				Nodes: []service.UserAnimeRelationNode{{AnimeID: 1}},
				Links: []service.UserAnimeRelationLink{{AnimeID1: 1, AnimeID2: 2, Relation: entity.RelationAdaptation}},
			}, http.StatusOK, nil},
			expectedCode: http.StatusOK,
			expectedBody: `{"status":200,"message":"ok","data":{"nodes":[{"anime_id":1,"title":"","status":"","score":0,"type":"","source":"","episode_count":0,"episode_duration":0,"start_year":0,"season":"","season_year":0,"user_anime_status":"","user_anime_score":0,"user_episode_count":0}],"links":[{"anime_id1":1,"anime_id2":2,"relation":"ADAPTATION"}]},"meta":null}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			req, err := http.NewRequestWithContext(testUtils.WithChiRouteParamsCtx(ctx, map[string]string{
				"username": test.username,
			}), http.MethodGet, "/user/rl404/anime/relations", nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("GetUserAnimeRelations", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			suite.api.HandleGetUserAnimeRelations(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}

func (suite *testSuite) TestHandleUpdateUserAnime() {
	ctx := context.Background()

	tests := []struct {
		name           string
		username       string
		serviceCalled  bool
		serviceParams  []interface{}
		serviceReturns []interface{}
		expectedCode   int
		expectedBody   string
	}{
		{
			name:           "error",
			username:       "rl404",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, "rl404"},
			serviceReturns: []interface{}{http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedBody:   `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name:           "ok",
			username:       "rl404",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, "rl404"},
			serviceReturns: []interface{}{http.StatusOK, nil},
			expectedCode:   http.StatusOK,
			expectedBody:   `{"status":200,"message":"ok","data":null,"meta":null}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			req, err := http.NewRequestWithContext(testUtils.WithChiRouteParamsCtx(ctx, map[string]string{
				"username": test.username,
			}), http.MethodPost, "/user/rl404/update", nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("UpdateUserAnime", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			suite.api.HandleUpdateUserAnime(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}
