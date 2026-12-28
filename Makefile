INTEGRATION_TEST_PATH?=./it/*
INFRASTRUCTURE_PATH?=./infrastructure
BIN_DIR?=bin

ENV_LOCAL_TEST=\
	POSTGRES_PASSWORD=pass\
	POSTGRES_DB=theproject\
	POSTGRES_USER=testing

.PHONY: build run-dev fmt vet lint test.unit test.setup.up test.setup.down \
	test.integration test.integration.debug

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
test.integration: test.setup.up
	${ENV_LOCAL_TEST} go test -tags=integration -race -count=1 ${INTEGRATION_TEST_PATH}

test.integration.debug: test.setup.up
	${ENV_LOCAL_TEST} go test -tags=integration -race -count=1 -v ${INTEGRATION_TEST_PATH}
