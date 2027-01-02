GO_IMAGE   := golang:1.27
TEST_IMAGE := ai-home-assist-test
LINT_IMAGE := golangci/golangci-lint:v2.16.0

DOCKER_RUN := docker run --rm -v "$(CURDIR)":/src -w /src \
	-v ai-home-assist-go-cache:/cache \
	-e GOCACHE=/cache/build -e GOMODCACHE=/cache/mod -e GOLANGCI_LINT_CACHE=/cache/lint

.PHONY: run start stop logs link test lint typecheck format unused check

run: ## Make one message: writes output/welcome-home.mp3
	docker compose run --rm --build welcome-home create

start: ## Run Home Assistant and the script in the background
	docker compose up -d --build

stop:
	docker compose down

link: ## Print the private link for the iPhone Shortcut
	@. ./.env && echo "http://$$HOME_ASSISTANT_IP_ADDRESS:8123/api/webhook/$$HOME_ASSISTANT_WEBHOOK_ID"

logs:
	docker compose logs -f --tail 50

test:
	docker build -q --target test -t $(TEST_IMAGE) .
	$(DOCKER_RUN) $(TEST_IMAGE) go test -race ./...

lint:
	$(DOCKER_RUN) $(LINT_IMAGE) golangci-lint run

typecheck:
	$(DOCKER_RUN) $(GO_IMAGE) go vet ./...

format:
	$(DOCKER_RUN) $(LINT_IMAGE) golangci-lint fmt

unused:
	$(DOCKER_RUN) $(GO_IMAGE) go run golang.org/x/tools/cmd/deadcode@latest ./...

check: lint typecheck unused test
