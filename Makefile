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

.PHONY: buflint bufbreaking bufgen genssl
