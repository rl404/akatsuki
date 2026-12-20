package intergrations_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
)

func (suite *testSuite) TestGetStudios() {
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
				"name":  "bones",
				"sort":  "MEAN",
				"page":  "1",
				"limit": "10",
			},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			url, err := url.Parse("/studios")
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

func (suite *testSuite) TestGetStudioByID() {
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
			req, err := http.NewRequest(http.MethodGet, "/studios/"+test.id, nil)
			suite.Require().Nil(err)

			recorder := httptest.NewRecorder()
			suite.mux.ServeHTTP(recorder, req)
			suite.Equal(test.expectedCode, recorder.Code)
		})
	}
}

func (suite *testSuite) TestGetStudioHistoriesByID() {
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
			name: "ok-monthly",
			id:   "4",
			query: map[string]string{
				"start_year": "2022",
				"end_year":   "2023",
				"group":      "MONTHLY",
			},
			expectedCode: http.StatusOK,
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
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			url, err := url.Parse("/studios/" + test.id + "/history")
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
