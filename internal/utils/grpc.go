package utils

import (
	"context"
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/rl404/akatsuki/internal/errors"
	"github.com/rl404/fairy/errors/stack"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ResponseWithGRPC to convert http response code and error message
// to grpc error format.
func ResponseWithGRPC(code int, err error) error {
	if err == nil {
		return err
	}
	switch code {
	case http.StatusBadRequest:
		return status.Error(codes.InvalidArgument, err.Error())
	case http.StatusNotFound:
		return status.Error(codes.NotFound, err.Error())
	case http.StatusUnauthorized:
		return status.Error(codes.Unauthenticated, err.Error())
	case http.StatusInternalServerError:
		return status.Error(codes.Internal, err.Error())
	default:
		return status.Error(codes.Unknown, err.Error())
	}
}

// GRPCRecoverer is custom grpc recoverer middleware.
func GRPCRecoverer(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (_ interface{}, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = stack.Wrap(ctx,
				fmt.Errorf("%s", debug.Stack()),
				fmt.Errorf("%v", r),
				status.Error(codes.Internal, errors.ErrInternalServer.Error()),
			)
		}
	}()
	return handler(ctx, req)
}
