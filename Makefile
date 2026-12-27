INTEGRATION_TEST_PATH?=./it/*
INFRASTRUCTURE_PATH?=./infrastructure
BIN_DIR?=bin

ENV_LOCAL_TEST=\
	POSTGRES_PASSWORD=pass\
	POSTGRES_DB=theproject\
	POSTGRES_USER=testing

.PHONY: build run-dev fmt vet lint test.unit test.setup.up test.setup.down \
	test.integration test.integration.debug e2e stack.up stack.down stack.logs

build:
	CGO_ENABLED=0 go build -o $(BIN_DIR)/topup-lab ./cmd/http

run-dev:
	CGO_ENABLED=0 go run ./cmd/http

fmt:
	gofmt -l -w .

vet:
	go vet ./...

lint:
	golangci-lint run

test.unit:
	go test -race ./...

test.setup.up:
	${ENV_LOCAL_TEST}	\
	docker compose --project-directory ${INFRASTRUCTURE_PATH} up -d --force-recreate postgres

test.setup.down:
	docker compose --project-directory ${INFRASTRUCTURE_PATH} down --remove-orphans

# Starts Postgres, runs the integration suite with -race, always stops Postgres after.
test.integration:
	@trap '$(MAKE) test.setup.down' EXIT; \
	$(MAKE) test.setup.up && \
	${ENV_LOCAL_TEST} go test -tags=integration -race -count=1 ${INTEGRATION_TEST_PATH}

test.integration.debug:
	@trap '$(MAKE) test.setup.down' EXIT; \
	$(MAKE) test.setup.up && \
	${ENV_LOCAL_TEST} go test -tags=integration -race -count=1 -v ${INTEGRATION_TEST_PATH}

# Requires hurl: https://hurl.dev
e2e:
	hurl --test e2e/scripts/*.hurl

# Full stack: postgres + one-shot migrate + app, all built from infrastructure/Dockerfile.
stack.up:
	${ENV_LOCAL_TEST}	\
	docker compose --project-directory ${INFRASTRUCTURE_PATH} up -d --build

stack.down:
	docker compose --project-directory ${INFRASTRUCTURE_PATH} down --remove-orphans

stack.logs:
	docker compose --project-directory ${INFRASTRUCTURE_PATH} logs -f app
