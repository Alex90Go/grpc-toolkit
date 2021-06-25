package interceptor

import (
    "context"
    "crypto/subtle"
    "strings"

    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/metadata"
    "google.golang.org/grpc/status"
)

const header = "x-api-key"

// Auth checks a shared secret passed in metadata.
// Constant-time compare so timing does not leak prefix.
func Auth(secret string) grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{},
            info *grpc.UnaryServerInfo,
            handler grpc.UnaryHandler) (interface{}, error) {
        md, ok := metadata.FromIncomingContext(ctx)
        if !ok {
            return nil, status.Error(codes.Unauthenticated,
                "no metadata")
        }
        vals := md.Get(header)
        if len(vals) != 1 {
            return nil, status.Error(codes.Unauthenticated,
                "missing api key")
        }
        if subtle.ConstantTimeCompare(
            []byte(strings.TrimSpace(vals[0])),
            []byte(secret)) != 1 {
            return nil, status.Error(codes.Unauthenticated,
                "bad api key")
        }
        return handler(ctx, req)
    }
}
