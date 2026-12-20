
INTEGRATION_TEST_PATH?=./it/*
INFRASTRUCTURE_PATH?=./infrastructure

ENV_LOCAL_TEST=\
	POSTGRES_PASSWORD=pass\
	POSTGRES_DB=theproject\
	POSTGRES_USER=testing

.PHONY: run-dev test.setup.up test.setup.down test.integration test.integration.debug

run-dev:
	CGO_ENABLED=0 go run ./cmd/http

test.setup.up:
	${ENV_LOCAL_TEST}	\
	docker compose --project-directory ${INFRASTRUCTURE_PATH} up -d --force-recreate

test.setup.down:
	cd ./infrastructure & docker compose --project-directory ${INFRASTRUCTURE_PATH} down --remove-orphans

test.integration: test.setup.up
	${ENV_LOCAL_TEST}	\
		go test -tags=integration -timeout=5s -count=1 ${INTEGRATION_TEST_PATH}


test.integration.debug: test.setup.up
	${ENV_LOCAL_TEST}	\
		go test -tags=integration -count=1 -v ${INTEGRATION_TEST_PATH}



