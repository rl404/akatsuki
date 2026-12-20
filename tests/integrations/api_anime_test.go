package intergrations_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"time"

	"github.com/rl404/akatsuki/internal/utils"
)

func (suite *testSuite) waitAnimeParsed() {
	limit := time.Now().Add(time.Minute)

timeLoop:
	for time.Now().Before(limit) {
		utils.Debug("waiting anime parsed")
		time.Sleep(100 * time.Millisecond)

		for _, animeID := range animeIDs {
			v, ok := suite.consumedData.Load(animeID)
			if !ok {
				continue timeLoop
			}

			vBool, _ := v.(bool)
			if !vBool {
				continue timeLoop
			}
		}

		return
	}

	suite.FailNow("timeout waiting anime parsed")
}

func (suite *testSuite) TestGetAnime() {
	tests := []struct {
		name         string
		param        map[string]string
		expectedCode int
	}{
		{
			name:         "invalid-status",
			param:        map[string]string{"status": "random"},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "ok",
			param: map[string]string{
				"title":             "cowboy",
				"nsfw":              "false",
				"type":              "TV",
				"status":            "FINISHED",
				"season":            "SPRING",
				"season_year":       "1998",
				"start_airing_year": "1998",
				"end_airing_year":   "1999",
				"start_mean":        "8.0",
				"end_mean":          "9.0",
				"genre_id":          "1",
				"studio_id":         "14",
				"sort":              "MEAN",
				"page":              "1",
				"limit":             "1",
			},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			url, err := url.Parse("/anime")
			suite.Require().Nil(err)

			query := url.Query()
			for k, v := range test.param {
				query.Add(k, v)
			}
			url.RawQuery = query.Encode()

			req, err := http.NewRequest(http.MethodGet, url.String(), nil)
			suite.Require().Nil(err)

			recorder := httptest.NewRecorder()
			suite.mux.ServeHTTP(recorder, req)
			suite.Equal(test.expectedCode, recorder.Code)
		})
	}
}

func (suite *testSuite) TestGetAnimeByID() {
	tests := []struct {
		name         string
		id           string
		expectedCode int
	}{
		{
			name:         "invalid-id",
			id:           "random",
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "ok",
			id:           "1",
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			req, err := http.NewRequest(http.MethodGet, "/anime/"+test.id, nil)
			suite.Require().Nil(err)

			recorder := httptest.NewRecorder()
			suite.mux.ServeHTTP(recorder, req)
			suite.Equal(test.expectedCode, recorder.Code)
		})
	}
}

func (suite *testSuite) TestGetAnimeHistoriesByID() {
	tests := []struct {
		name         string
		id           string
		query        map[string]string
		expectedCode int
	}{
		{
			name:         "invalid-id",
			id:           "random",
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "ok",
			id:   "1",
			query: map[string]string{
				"start_date": "2020-01-02",
				"end_date":   "2021-01-02",
				"group":      "WEEKLY",
			},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			url, err := url.Parse("/anime/" + test.id + "/history")
			suite.Require().Nil(err)

			query := url.Query()
			for k, v := range test.query {
				query.Add(k, v)
			}
			url.RawQuery = query.Encode()

			req, err := http.NewRequest(http.MethodGet, url.String(), nil)
			suite.Require().Nil(err)
			recorder := httptest.NewRecorder()
			suite.mux.ServeHTTP(recorder, req)
			suite.Equal(test.expectedCode, recorder.Code)
		})
	}
}
