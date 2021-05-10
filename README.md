grpc-toolkit
============

Shared helpers for our gRPC services:

* `interceptor/` — logging, recovery, simple auth
  (shared-secret header)
* `codegen/`     — wraps protoc-gen-go so every service
  gets the same import layout

Use
---

    import "grpc-toolkit/interceptor"

    s := grpc.NewServer(
        grpc.UnaryInterceptor(interceptor.Chain(
            interceptor.Recover,
            interceptor.Log,
            interceptor.Auth(secret),
        )),
    )

Codegen
-------

    go run codegen/main.go ./proto/*.proto

Generates `gen/<package>/*.pb.go` with the module
prefix, so imports stay stable.
