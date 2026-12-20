package intergrations_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
)

func (suite *testSuite) TestGetGenres() {
	tests := []struct {
		name         string
		query        map[string]string
		expectedCode int
	}{
		{
			name:         "invalid-sort",
			query:        map[string]string{"sort": "random"},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "ok",
			query: map[string]string{
				"name":  "action",
				"sort":  "MEAN",
				"page":  "1",
				"limit": "10",
			},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			url, err := url.Parse("/genres")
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

func (suite *testSuite) TestGetGenreByID() {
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
			id:           "4",
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			req, err := http.NewRequest(http.MethodGet, "/genres/"+test.id, nil)
			suite.Require().Nil(err)

			recorder := httptest.NewRecorder()
			suite.mux.ServeHTTP(recorder, req)
			suite.Equal(test.expectedCode, recorder.Code)
		})
	}
}

func (suite *testSuite) TestGetGenreHistoriesByID() {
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
			name: "ok-yearly",
			id:   "4",
			query: map[string]string{
				"start_year": "2022",
				"end_year":   "2023",
				"group":      "YEARLY",
			},
			expectedCode: http.StatusOK,
		},
		{
			name: "ok-monthly",
			id:   "4",
			query: map[string]string{
				"start_year": "2022",
				"end_year":   "2023",
				"group":      "MONTHLY",
			},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			url, err := url.Parse("/genres/" + test.id + "/history")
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
