package utils_test

import (
	"context"
	"errors"
	"testing"

	"github.com/rl404/akatsuki/internal/utils"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPubsubRecoverer(t *testing.T) {
	type ctxKey struct{}

	t.Run("returns handler error", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), ctxKey{}, "value")
		expectedErr := errors.New("handler error")
		handler := utils.PubsubRecoverer(func(handlerCtx context.Context, message []byte) error {
			assert.Same(t, ctx, handlerCtx)
			assert.Equal(t, []byte("message"), message)
			return expectedErr
		})

		err := handler(ctx, []byte("message"))
		assert.ErrorIs(t, err, expectedErr)
	})

	t.Run("recovers panic", func(t *testing.T) {
		handler := utils.PubsubRecoverer(func(context.Context, []byte) error {
			panic("unexpected panic")
		})

		err := handler(context.Background(), nil)
		assert.Equal(t, codes.Internal, status.Code(err))
		assert.Equal(t, "internal server error", status.Convert(err).Message())
	})
}
