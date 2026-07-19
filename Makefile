.PHONY: build test test-integration lint cover docker helm-lint run

build:
	go build ./...

test:
	go test ./... -coverprofile=coverage.out

test-integration:
	go test -tags=integration ./tests/integration/... -v

lint:
	gofmt -l .
	go vet ./...

cover: test
	go tool cover -func=coverage.out | tail -1

docker:
	docker build --build-arg TARGET=cmd/server -t billing-service:server .
	docker build --build-arg TARGET=cmd/outbox-dispatcher -t billing-service:dispatcher .
	docker build --build-arg TARGET=cmd/worker -t billing-service:worker .
	docker build --build-arg TARGET=tests/mock-mp -t billing-service:mock-mp .

helm-lint:
	helm lint charts/billing-service

run:
	go run ./cmd/server
