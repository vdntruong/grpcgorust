Tools
- Buf: https://buf.build/docs/cli/

## Connect RPC
https://connectrpc.com/docs/go/

## Protoc
https://buf.build/docs/generate/#how-it-compares-to-protoc

## Buf curl
```bash
$ go tool buf curl --schema . --data '{"message":"hello"}' http://localhost:8080/greet.v1.GreetService/Greet
```

## Errors
https://connectrpc.com/docs/go/errors/#error-details

## How to run

Without TLS:

```bash
# Start server in terminal 1
go run cmd/server/main.go
# Test client in terminal 2
go run cmd/client/main.go
```

With TLS:

```bash
export ENABLE_TLS=true
make genssl
# Start server in terminal 1
go run cmd/server/main.go
# Test client in terminal 2
go run cmd/client/main.go
```