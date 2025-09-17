# --- Vars ---
BACKEND_CHAT_DIR := backend-chat
BACKEND_BOT_DIR  := backend-bot
FRONTEND_DIR     := frontend

BIN_DIR := bin
CHAT_BIN := $(BIN_DIR)/backend-chat
BOT_BIN  := $(BIN_DIR)/backend-bot

GO_TEST_FLAGS := -race -count=1
GO_BUILD_FLAGS := -ldflags="-s -w"

# --- Meta ---
.PHONY: all test build build-chat build-bot build-frontend clean

# Run tests + build everything
all: test build docker-up

# --- Tests ---
test:
	@echo "→ Running Go tests (backend-chat + backend-bot)..."
	@cd $(BACKEND_CHAT_DIR) && go test $(GO_TEST_FLAGS) ./...
	@cd $(BACKEND_BOT_DIR)  && go test $(GO_TEST_FLAGS) ./...

# --- Build ---
build: build-chat build-bot build-frontend

$(BIN_DIR):
	@mkdir -p $(BIN_DIR)

build-chat: $(BIN_DIR)
	@echo "→ Building backend-chat..."
	@cd $(BACKEND_CHAT_DIR) && go build $(GO_BUILD_FLAGS) -o ../$(CHAT_BIN) ./cmd/api
	@echo "✔ Built $(CHAT_BIN)"

build-bot: $(BIN_DIR)
	@echo "→ Building backend-bot..."
	@cd $(BACKEND_BOT_DIR) && go build $(GO_BUILD_FLAGS) -o ../$(BOT_BIN) ./cmd/bot-worker
	@echo "✔ Built $(BOT_BIN)"

build-frontend:
	@echo "→ Building frontend..."
	@cd $(FRONTEND_DIR) && npm install && npm run build
	@echo "✔ Frontend build done"

# ---- Docker ----
docker-up:
	@echo ">>> Starting Docker Compose..."
	docker compose up -d --build

docker-down:
	@echo ">>> Stopping Docker Compose..."
	docker compose down --volumes

# --- Clean ---
clean:
	@echo "→ Cleaning build artifacts..."
	@rm -rf $(BIN_DIR)
	@cd $(FRONTEND_DIR) && rm -rf node_modules dist
	@echo "✔ Clean complete"