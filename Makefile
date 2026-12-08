generate:
	protoc --go_out=. --go_opt=module=github.com/BalaK-Dev/go-grpc-backend --go-grpc_out=. --go-grpc_opt=module=github.com/BalaK-Dev/go-grpc-backend inventory.proto
run: generate
	go mod tidy
	go run .
