package utils

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/rl404/akatsuki/internal/errors"
	"github.com/rl404/fairy/errors/stack"
	"github.com/rl404/fairy/pubsub"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PubsubRecoverer is custom pubsub recoverer middleware.
func PubsubRecoverer(next pubsub.HandlerFunc) pubsub.HandlerFunc {
	return func(ctx context.Context, message []byte) (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = stack.Wrap(ctx,
					fmt.Errorf("%s", debug.Stack()),
					fmt.Errorf("%v", r),
					status.Error(codes.Internal, errors.ErrInternalServer.Error()),
				)
			}
		}()
		return next(ctx, message)
	}
}
