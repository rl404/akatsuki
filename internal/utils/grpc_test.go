package utils_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/rl404/akatsuki/internal/utils"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var errDummy = errors.New("dummy error")

func TestResponseWithGRPC(t *testing.T) {
	tests := []struct {
		name          string
		code          int
		err           error
		expectedError error
	}{
		{
			name: "no error",
		},
		{
			name:          "bad request",
			code:          http.StatusBadRequest,
			err:           errDummy,
			expectedError: status.Error(codes.InvalidArgument, errDummy.Error()),
		},
		{
			name:          "not found",
			code:          http.StatusNotFound,
			err:           errDummy,
			expectedError: status.Error(codes.NotFound, errDummy.Error()),
		},
		{
			name:          "unauthorized",
			code:          http.StatusUnauthorized,
			err:           errDummy,
			expectedError: status.Error(codes.Unauthenticated, errDummy.Error()),
		},
		{
			name:          "internal error",
			code:          http.StatusInternalServerError,
			err:           errDummy,
			expectedError: status.Error(codes.Internal, errDummy.Error()),
		},
		{
			name:          "unknown error",
			code:          http.StatusConflict,
			err:           errDummy,
			expectedError: status.Error(codes.Unknown, errDummy.Error()),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := utils.ResponseWithGRPC(test.code, test.err)

			if test.expectedError == nil {
				assert.NoError(t, actual)
				return
			}

			assert.Equal(t, status.Code(test.expectedError), status.Code(actual))
			assert.Equal(t, status.Convert(test.expectedError).Message(), status.Convert(actual).Message())
		})
	}
}

func TestRecovererGRPC(t *testing.T) {
	type ctxKey struct{}

	t.Run("returns handler response", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), ctxKey{}, "value")
		response, err := utils.RecovererGRPC(
			ctx,
			"request",
			&grpc.UnaryServerInfo{},
			func(handlerCtx context.Context, handlerReq interface{}) (interface{}, error) {
				assert.Same(t, ctx, handlerCtx)
				assert.Equal(t, "request", handlerReq)
				return "response", nil
			},
		)
		assert.Equal(t, "response", response)
		assert.NoError(t, err)
	})

	t.Run("preserves handler error", func(t *testing.T) {
		response, err := utils.RecovererGRPC(
			context.Background(),
			nil,
			&grpc.UnaryServerInfo{},
			func(context.Context, interface{}) (interface{}, error) {
				return nil, errDummy
			},
		)
		assert.Nil(t, response)
		assert.ErrorIs(t, err, errDummy)
	})

	t.Run("recovers panic", func(t *testing.T) {
		response, err := utils.RecovererGRPC(
			context.Background(),
			nil,
			&grpc.UnaryServerInfo{},
			func(context.Context, interface{}) (interface{}, error) {
				panic("unexpected panic")
			},
		)
		assert.Nil(t, response)
		assert.Equal(t, codes.Internal, status.Code(err))
		assert.Equal(t, "internal server error", status.Convert(err).Message())
	})
}
