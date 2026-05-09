.PHONY: all build test proto clean lint run seed cluster-setup

APP_NAME = notification-service
PROTO_SRC = proto/notification.proto
GEN_DIR = gen

all: clean proto build test

# Generate gRPC Go code from proto definitions
proto:
	@echo "Generating protobuf files..."
	@mkdir -p $(GEN_DIR)
	@protoc \
		--go_out=$(GEN_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(GEN_DIR) --go-grpc_opt=paths=source_relative \
		$(PROTO_SRC)

# Build the Go application
build:
	@echo "Building application..."
	@go build -o bin/$(APP_NAME) ./cmd/server

# Run unit tests
test:
	@echo "Running tests..."
	@go test -v -race ./...

# Run the server locally
run:
	@go run ./cmd/server

# Docker compose up
up:
	@docker-compose up -d

# Docker compose down
down:
	@docker-compose down -v

# Setup Couchbase Bucket, Scope, Collection & Indexes using cbq/REST API
cluster-setup:
	@echo "Setting up Couchbase indices (assuming local cluster running on 8091)"
	@curl -v -X POST http://localhost:8093/query/service \
		-u Administrator:password \
		-d "statement=CREATE PRIMARY INDEX \`idx_primary_notifications\` ON \`nsosyal\`.\`_default\`.\`notifications\`"
	@curl -v -X POST http://localhost:8093/query/service \
		-u Administrator:password \
		-d "statement=CREATE INDEX \`idx_notifications_user_created\` ON \`nsosyal\`.\`_default\`.\`notifications\` (user_id, created_at DESC)"
	@curl -v -X POST http://localhost:8093/query/service \
		-u Administrator:password \
		-d "statement=CREATE INDEX \`idx_notifications_unread_count\` ON \`nsosyal\`.\`_default\`.\`notifications\` (user_id) WHERE is_read = false"

# Install linter & run
lint:
	@golangci-lint run ./...

clean:
	@rm -rf bin/ $(GEN_DIR)/
