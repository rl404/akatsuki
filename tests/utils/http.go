package utils_test

import (
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

func WithChiRouteParamsCtx(ctx context.Context, params map[string]string) context.Context {
	chiCtx := chi.NewRouteContext()
	for k, v := range params {
		chiCtx.URLParams.Keys = append(chiCtx.URLParams.Keys, k)
		chiCtx.URLParams.Values = append(chiCtx.URLParams.Values, v)
	}
	return context.WithValue(ctx, chi.RouteCtxKey, chiCtx)
}

type roundTripper struct {
	code int
	body string
	err  error
}

func (r *roundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if r.err != nil {
		return nil, r.err
	}
	return &http.Response{
		StatusCode: r.code,
		Header:     req.Header,
		Body:       io.NopCloser(strings.NewReader(r.body)),
		Request:    req,
	}, nil
}

func NewRoundTripper(responseCode int, responseBody string, responseError error) http.RoundTripper {
	return &roundTripper{
		code: responseCode,
		body: responseBody,
		err:  responseError,
	}
}
