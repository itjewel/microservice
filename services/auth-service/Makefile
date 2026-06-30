.PHONY: build run test clean docker-build docker-run lint

APP_NAME=auth-service
MAIN_PATH=./cmd/main.go

build:
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

run:
	go run $(MAIN_PATH)

test:
	go test -v -cover ./...

clean:
	rm -rf bin/

docker-build:
	docker build -t $(APP_NAME):latest .

docker-run:
	docker run -p 8081:8081 --env-file .env $(APP_NAME):latest

lint:
	golangci-lint run ./...

migrate:
	go run $(MAIN_PATH) migrate

tidy:
	go mod tidy
