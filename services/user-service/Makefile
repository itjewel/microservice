.PHONY: build run test clean docker-build docker-run

APP_NAME=user-service
PORT=8082

build:
	go build -o bin/$(APP_NAME) ./cmd/main.go

run:
	go run ./cmd/main.go

test:
	go test -v ./...

clean:
	rm -rf bin/

docker-build:
	docker build -t $(APP_NAME) .

docker-run:
	docker run -p $(PORT):$(PORT) --env-file .env $(APP_NAME)

lint:
	golangci-lint run ./...

tidy:
	go mod tidy
