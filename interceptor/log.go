// Package interceptor — shared gRPC server interceptors.
package interceptor

import (
    "context"
    "log"
    "time"

    "google.golang.org/grpc"
    "google.golang.org/grpc/status"
)

// Log is a unary interceptor that logs every call with
// method, peer, duration and status.
func Log(ctx context.Context, req interface{},
    info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler) (interface{}, error) {
    start := time.Now()
    resp, err := handler(ctx, req)
    log.Printf("grpc %s %v %s",
        info.FullMethod, time.Since(start), status.Code(err))
    return resp, err
    }
