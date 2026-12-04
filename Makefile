start:
	@go run main.go server

migrate-up:
	@go run main.go migrate up

migrate-create:
	@go run main.go migrate create $(name) sql

test:
	@go test ./... -count=1

lint:
	@gofmt -l . && go vet ./...

.PHONY: start migrate-up migrate-create test lint
