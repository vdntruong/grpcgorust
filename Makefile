.PHONY: bufgen

buflint:
	go tool buf lint

bufbreaking:
	go tool buf breaking --against proto

bufgen:
	go tool buf generate

genssl:
	@rm -rf ssl/*.crt ssl/*.csr ssl/*.key ssl/*.pem
	@chmod +x ssl/ssl.sh
	@cd ssl/ && ./ssl.sh

run:
	@echo "Starting server..."
	go run cmd/server/main.go

runs:
	@echo "Starting server with TLS..."
	ENABLE_TLS=true go run cmd/server/main.go

runc:
	go run cmd/client/main.go

runcs:
	ENABLE_TLS=true go run cmd/client/main.go

.PHONY: buflint bufbreaking bufgen genssl run runs runc runcs
