FROM golang:1.23 AS build
WORKDIR /app
RUN apt-get update && apt-get install -y protobuf-compiler && go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.5 && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
COPY . .
RUN make generate && go mod tidy && go build -o /server .
FROM debian:bookworm-slim
COPY --from=build /server /server
ENTRYPOINT ["/server"]
