package interceptor

import (
    "context"

    "google.golang.org/grpc"
)

// Chain composes interceptors; the first one listed is
// the outermost (runs first).
func Chain(is ...grpc.UnaryServerInterceptor) grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{},
            info *grpc.UnaryServerInfo,
            handler grpc.UnaryHandler) (interface{}, error) {
        if len(is) == 0 {
            return handler(ctx, req)
        }
        head, tail := is[0], is[1:]
        next := func(ctx context.Context,
            req interface{}) (interface{}, error) {
            return Chain(tail...)(ctx, req, info, handler)
        }
        return head(ctx, req, info, next)
    }
}
