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

func (suite *testSuite) TestHandleGetAnime() {
	ctx := context.Background()
	boolTrue := true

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
			serviceParams:  []interface{}{mock.Anything, service.GetAnimeRequest{}},
			serviceReturns: []interface{}{nil, nil, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedBody:   `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name: "ok",
			query: map[string]string{
				"title":             "title",
				"nsfw":              "true",
				"type":              "TV",
				"status":            "FINISHED",
				"season":            "WINTER",
				"season_year":       "2020",
				"start_mean":        "1",
				"end_mean":          "2",
				"start_airing_year": "2021",
				"end_airing_year":   "2022",
				"genre_id":          "3",
				"studio_id":         "4",
				"sort":              "ID",
				"page":              "5",
				"limit":             "6",
			},
			serviceCalled: true,
			serviceParams: []interface{}{mock.Anything, service.GetAnimeRequest{
				Title:           "title",
				NSFW:            &boolTrue,
				Type:            entity.TypeTV,
				Status:          entity.StatusFinished,
				Season:          entity.SeasonWinter,
				SeasonYear:      2020,
				StartMean:       1,
				EndMean:         2,
				StartAiringYear: 2021,
				EndAiringYear:   2022,
				GenreID:         3,
				StudioID:        4,
				Sort:            entity.SortIDAsc,
				Page:            5,
				Limit:           6,
			}},
			serviceReturns: []interface{}{[]service.Anime{{ID: 1}}, &service.Pagination{}, http.StatusOK, nil},
			expectedCode:   http.StatusOK,
			expectedBody:   `{"status":200,"message":"ok","data":[{"id":1,"title":"","alternative_titles":{"synonyms":null,"english":"","japanese":""},"picture":"","start_date":{"year":0,"month":0,"day":0},"end_date":{"year":0,"month":0,"day":0},"synopsis":"","background":"","nsfw":false,"type":"","status":"","episode":{"count":0,"duration":0},"season":null,"broadcast":null,"source":"","rating":"","mean":0,"rank":0,"popularity":0,"member":0,"voter":0,"stats":{"status":{"watching":0,"completed":0,"on_hold":0,"dropped":0,"planned":0}},"genres":null,"pictures":null,"related":null,"studios":null}],"meta":{"page":0,"limit":0,"total":0}}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			u, _ := url.Parse("/anime")
			q := u.Query()
			for k, v := range test.query {
				q.Set(k, v)
			}
			u.RawQuery = q.Encode()

			req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("GetAnime", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			suite.api.HandleGetAnime(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}

func (suite *testSuite) TestHandleGetAnimeByID() {
	ctx := context.Background()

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
			name:         "error-invalid-anime-id",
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
			suite.api.HandleGetAnimeByID(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}

func (suite *testSuite) TestHandleUpdateAnimeByID() {
	ctx := context.Background()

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
			name:         "error-invalid-anime-id",
			animeID:      "",
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"status":400,"message":"invalid anime id","data":null,"meta":null}`,
		},
		{
			name:           "error-service",
			animeID:        "1",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, int64(1)},
			serviceReturns: []interface{}{http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedBody:   `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name:           "ok",
			animeID:        "1",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, int64(1)},
			serviceReturns: []interface{}{http.StatusOK, nil},
			expectedCode:   http.StatusOK,
			expectedBody:   `{"status":200,"message":"ok","data":null,"meta":null}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			req, err := http.NewRequestWithContext(testUtils.WithChiRouteParamsCtx(ctx, map[string]string{
				"animeID": test.animeID,
			}), http.MethodPost, "/anime/1", nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("UpdateAnimeByID", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			suite.api.HandleUpdateAnimeByID(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}

func (suite *testSuite) TestHandleGetAnimeHistoriesByID() {
	ctx := context.Background()

	tests := []struct {
		name           string
		animeID        string
		query          map[string]string
		serviceCalled  bool
		serviceParams  []interface{}
		serviceReturns []interface{}
		expectedCode   int
		expectedBody   string
	}{
		{
			name:         "error-invalid-anime-id",
			animeID:      "",
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"status":400,"message":"invalid anime id","data":null,"meta":null}`,
		},
		{
			name:           "error-service",
			animeID:        "1",
			serviceCalled:  true,
			serviceParams:  []interface{}{mock.Anything, service.GetAnimeHistoriesRequest{ID: 1}},
			serviceReturns: []interface{}{nil, http.StatusInternalServerError, errDummy},
			expectedCode:   http.StatusInternalServerError,
			expectedBody:   `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name:    "ok",
			animeID: "1",
			query: map[string]string{
				"start_date": "2022-01-02",
				"end_date":   "2022-02-03",
				"group":      "WEEKLY",
			},
			serviceCalled: true,
			serviceParams: []interface{}{mock.Anything, service.GetAnimeHistoriesRequest{
				ID:        1,
				StartDate: "2022-01-02",
				EndDate:   "2022-02-03",
				Group:     entity.Weekly,
			}},
			serviceReturns: []interface{}{[]service.AnimeHistory{{
				Year: 2022,
			}}, http.StatusOK, nil},
			expectedCode: http.StatusOK,
			expectedBody: `{"status":200,"message":"ok","data":[{"year":2022,"month":0,"week":0,"mean":0,"rank":0,"popularity":0,"member":0,"voter":0,"user_watching":0,"user_completed":0,"user_on_hold":0,"user_dropped":0,"user_planned":0}],"meta":null}`,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			u, _ := url.Parse("/anime/1/history")
			q := u.Query()
			for k, v := range test.query {
				q.Set(k, v)
			}
			u.RawQuery = q.Encode()

			req, err := http.NewRequestWithContext(testUtils.WithChiRouteParamsCtx(ctx, map[string]string{
				"animeID": test.animeID,
			}), http.MethodGet, u.String(), nil)
			suite.Nil(err)

			if test.serviceCalled {
				suite.serviceMock.On("GetAnimeHistoriesByID", test.serviceParams...).Return(test.serviceReturns...).Once()
			}

			w := testUtils.NewResponseWriter()
			suite.api.HandleGetAnimeHistoriesByID(w, req)
			suite.Equal(test.expectedCode, w.StatusCode)
			suite.Equal(test.expectedBody, w.Body.String())
		})
	}
}
