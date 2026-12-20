package client_test

import (
	_errors "errors"
	"net/http"

	"github.com/rl404/akatsuki/internal/domain/mal/repository/client"
	testUtils "github.com/rl404/akatsuki/tests/utils"
)

var errDummy = _errors.New("dummy error")

func newMockClient(code int, body string, err error) *client.Client {
	c := client.New("client-id")
	c.Client.SetHttpClient(&http.Client{
		Transport: &client.ClientIDTransport{
			Transport: testUtils.NewRoundTripper(code, body, err),
		},
	})
	return c
}
