package utils_test

import (
	"net/http"
	"testing"

	"github.com/rl404/akatsuki/internal/utils"
	testUtils "github.com/rl404/akatsuki/tests/utils"
	"github.com/stretchr/testify/assert"
)

func TestResponseWithJSON(t *testing.T) {
	tests := []struct {
		name           string
		code           int
		data           interface{}
		err            error
		meta           []interface{}
		expectedHeader http.Header
		expectedCode   int
		expectedBody   string
	}{
		{
			name: "error",
			code: http.StatusInternalServerError,
			err:  errDummy,
			expectedHeader: http.Header{
				"Content-Length": []string{"62"},
				"Content-Type":   []string{"application/json"},
			},
			expectedCode: http.StatusInternalServerError,
			expectedBody: `{"status":500,"message":"dummy error","data":null,"meta":null}`,
		},
		{
			name: "ok",
			code: http.StatusOK,
			data: "data",
			meta: []interface{}{"metadata"},
			expectedHeader: http.Header{
				"Content-Length": []string{"61"},
				"Content-Type":   []string{"application/json"},
			},
			expectedCode: http.StatusOK,
			expectedBody: `{"status":200,"message":"ok","data":"data","meta":"metadata"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			w := testUtils.NewResponseWriter()
			utils.ResponseWithJSON(w, test.code, test.data, test.err, test.meta...)
			assert.Equal(t, test.expectedHeader, w.Headers)
			assert.Equal(t, test.expectedCode, w.StatusCode)
			assert.Equal(t, test.expectedBody, w.Body.String())
		})
	}
}

func TestRecoverer(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("ok"))
		})

		w := testUtils.NewResponseWriter()
		h := utils.HTTPRecoverer(next)
		h.ServeHTTP(w, &http.Request{})
		assert.Equal(t, http.StatusOK, w.StatusCode)
		assert.Equal(t, "ok", w.Body.String())
	})

	t.Run("panic", func(t *testing.T) {
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panic("unexpected panic")
		})

		w := testUtils.NewResponseWriter()
		h := utils.HTTPRecoverer(next)
		h.ServeHTTP(w, &http.Request{})
		assert.Equal(t, http.StatusInternalServerError, w.StatusCode)
		assert.Equal(t, `{"status":500,"message":"internal server error","data":null,"meta":null}`, w.Body.String())
	})
}
