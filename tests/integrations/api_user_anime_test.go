package intergrations_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"time"

	"github.com/rl404/akatsuki/internal/utils"
)

func (suite *testSuite) waitUserAnimeParsed() {
	limit := time.Now().Add(time.Minute)

timeLoop:
	for time.Now().Before(limit) {
		utils.Debug("waiting user anime parsed")
		time.Sleep(100 * time.Millisecond)

		for _, status := range userAnimeStatuses {
			v, ok := suite.consumedData.Load(string(status))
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

	suite.FailNow("timeout waiting user anime parsed")
}

func (suite *testSuite) TestGetUserAnime() {
	tests := []struct {
		name         string
		username     string
		query        map[string]string
		expectedCode int
	}{
		{
			name:         "empty-username",
			query:        map[string]string{},
			expectedCode: http.StatusBadRequest,
		},
		{
			name:     "ok",
			username: username,
			query: map[string]string{
				"page":  "1",
				"limit": "1",
			},
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			url, err := url.Parse("/user/" + test.username + "/anime")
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

func (suite *testSuite) TestGetUserAnimeRelations() {
	tests := []struct {
		name         string
		username     string
		expectedCode int
	}{
		{
			name:         "empty-username",
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "ok",
			username:     username,
			expectedCode: http.StatusOK,
		},
	}

	for _, test := range tests {
		suite.Run(test.name, func() {
			req, err := http.NewRequest(http.MethodGet, "/user/"+test.username+"/anime/relations", nil)
			suite.Require().Nil(err)

			recorder := httptest.NewRecorder()
			suite.mux.ServeHTTP(recorder, req)
			suite.Equal(test.expectedCode, recorder.Code)
		})
	}
}
