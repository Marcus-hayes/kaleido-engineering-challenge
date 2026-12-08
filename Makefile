.PHONY: all build restart start stop test swagger init-api kill-api init-besu kill-besu

SHELL := bash
.SHELLFLAGS := -c

ifneq (,$(wildcard .env))
    include .env
    export
endif

start: init-besu init-db init-go
stop: kill-go kill-db kill-besu
restart: stop start
test: test-contracts test-go

test-go:
	go test -v ./...

test-contracts:
	forge test -vvv

swagger:
	swag init -g cmd/api/main.go -o internal/api/swagger --parseInternal

build: test swagger
	go mod tidy
	go build ./cmd/api
	go build ./cmd/indexer

init-go: swagger
	docker compose up sync api -d --wait

kill-go:
	docker compose down sync api
	
init-db:
	docker compose up postgres -d --wait

kill-db:
	docker compose down postgres -v

build-contracts:
	echo "Building contracts..."; \
	cd contracts; \
	forge clean; \
	forge build; \
	echo "Generating Go contract bindings..."; \
	forge inspect WorkOrderAudit abi --json > ../internal/contracts/work_order_audit.abi; \
	abigen --abi ../internal/contracts/work_order_audit.abi --pkg contracts --type WorkOrderAudit --out ../internal/contracts/work_order_audit.go; \
	forge inspect WorkOrderNFT abi --json > ../internal/contracts/work_order_nft.abi; \
	abigen --abi ../internal/contracts/work_order_nft.abi --pkg contracts --type WorkOrderNFT --out ../internal/contracts/work_order_nft.go;

init-besu: build-contracts
	@set -eu; \
	RPC_URL="http://localhost:8545"; \
	echo "Starting Besu..."; \
	docker compose up -d besu --wait; \
	attempt=0; \
	until cast chain-id --rpc-url "$$RPC_URL" >/dev/null 2>&1; do \
		attempt=$$((attempt + 1)); \
		if [ $$attempt -ge 30 ]; then echo "Besu JSON-RPC unavailable"; exit 1; fi; \
		sleep 2; \
	done; \
	test "$$(cast chain-id --rpc-url "$$RPC_URL")" = "1337" || (echo "Unexpected chain ID"; exit 1); \
	test -n "$${DEPLOYER_PRIVATE_KEY:-}" || (echo "DEPLOYER_PRIVATE_KEY is not set"; exit 1); \
	test -n "$${OUTBOX_ADDR:-}" || (echo "OUTBOX_ADDR is not set"; exit 1); \
	echo "Deploying Audit and NFT contracts..."; \
	rm -f contracts/broadcast/DeployWorkOrderAudit.s.sol/1337/run-latest.json; \
	cd contracts; \
	forge script script/DeployWorkOrder.s.sol:DeployWorkOrder \
		--rpc-url "$$RPC_URL" --broadcast --private-key "$$DEPLOYER_PRIVATE_KEY"; \
	cd ..; \
	FILE="contracts/broadcast/DeployWorkOrder.s.sol/1337/run-latest.json"; \
	AUDIT_CONTRACT_ADDR=$$(jq -r '[.transactions[] | select(.contractName == "WorkOrderAudit" and .transactionType == "CREATE") | .contractAddress] | last // empty' "$$FILE"); \
	NFT_CONTRACT_ADDR=$$(jq -r '[.transactions[] | select(.contractName == "WorkOrderNFT" and .transactionType == "CREATE") | .contractAddress] | last // empty' "$$FILE"); \
	test -n "$$AUDIT_CONTRACT_ADDR" || (echo "Audit contract address not found"; exit 1); \
	test -n "$$NFT_CONTRACT_ADDR" || (echo "NFT contract address not found"; exit 1); \
	test "$$(cast call "$$AUDIT_CONTRACT_ADDR" "authorizedWriters(address)(bool)" "$$OUTBOX_ADDR" --rpc-url "$$RPC_URL")" = "true" || (echo "Audit writer authorization failed"; exit 1); \
	test "$$(cast call "$$NFT_CONTRACT_ADDR" "authorizedMinters(address)(bool)" "$$OUTBOX_ADDR" --rpc-url "$$RPC_URL")" = "true" || (echo "NFT minter authorization failed"; exit 1); \
	test "$$(cast call "$$NFT_CONTRACT_ADDR" "authorizedTransferOperators(address)(bool)" "$$OUTBOX_ADDR" --rpc-url "$$RPC_URL")" = "true" || (echo "Outbox NFT transfer authorization failed"; exit 1); \
	test "$$(cast call "$$NFT_CONTRACT_ADDR" "authorizedBurners(address)(bool)" "$$OUTBOX_ADDR" --rpc-url "$$RPC_URL")" = "true" || (echo "NFT burn authorization failed"; exit 1); \
	test "$$(cast call "$$NFT_CONTRACT_ADDR" "authorizedTransferOperators(address)(bool)" "$$MAINTENANCE_ADDR" --rpc-url "$$RPC_URL")" = "true" || (echo "Provider NFT transfer authorization failed"; exit 1); \
	set_env() { \
		key=$$1; value=$$2; \
		tmp=$$(mktemp); \
		awk -v key="$$key" 'index($$0,key"=") != 1' .env > "$$tmp"; \
		printf '%s=%s\n' "$$key" "$$value" >> "$$tmp"; \
		mv "$$tmp" .env; \
	}; \
	set_env AUDIT_CONTRACT_ADDR "$$AUDIT_CONTRACT_ADDR"; \
	set_env NFT_CONTRACT_ADDR "$$NFT_CONTRACT_ADDR"; \
	echo "Besu initialization complete."; \
	echo "Audit contract: $$AUDIT_CONTRACT_ADDR"; \
	echo "NFT contract: $$NFT_CONTRACT_ADDR";
	
kill-besu:
	docker compose down besu
