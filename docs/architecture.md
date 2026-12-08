# Architecture

gRPC client → Inventory RPC → Mutex-protected stock map

## Local setup
```sh
Install protoc and Go protobuf plugins, then run `make run`.
```

## Container
Build with `docker build -t go-grpc-backend .`.

## Limitations
Local plaintext RPC; generated protobuf files are built during CI.

CI is configured; successful execution must be verified in GitHub Actions.
