TEST_DIR=./test/unit/...
FUZZ_TEST_DIR=./test/unit/internal/domain/entity/...

.PHONY: tidy build


tidy:
	(cd backend-chat && go mod tidy)
	(cd backend-bot  && go mod tidy)

build:
	(cd backend-chat && go build ./cmd/api)
	(cd backend-bot  && go build ./cmd/bot-worker)

tests: clean
	@echo "==> Running all unit tests"
	go test $(TEST_DIR) -race -count=1

cover: 
	@echo "==> Running cover tests"
	go test $(TEST_DIR) -coverprofile=cover.out && go tool cover -func=cover.out

fuzz:
	@echo "==> Running fuzz tests"
	go test $(FUZZ_TEST_DIR) -fuzz=Fuzz -fuzztime=5s

clean:
	@echo "==> Cleaning test cache"
	go clean -testcache
