package utils_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type ResponseWriter struct {
	Headers    http.Header
	StatusCode int
	Body       bytes.Buffer
}

func NewResponseWriter() *ResponseWriter {
	return &ResponseWriter{
		Headers: make(http.Header),
	}
}

func (w *ResponseWriter) Header() http.Header {
	return w.Headers
}

func (w *ResponseWriter) WriteHeader(statusCode int) {
	w.StatusCode = statusCode
}

func (w *ResponseWriter) Write(b []byte) (int, error) {
	return w.Body.Write(b)
}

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
