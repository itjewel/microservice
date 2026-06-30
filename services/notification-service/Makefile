.PHONY: build run test clean tidy

APP_NAME=notification-service
PORT=8085

build:
	go build -o bin/$(APP_NAME) ./cmd/main.go

run:
	go run ./cmd/main.go

test:
	go test ./... -v -cover

clean:
	rm -rf bin/

tidy:
	go mod tidy

docker-build:
	docker build -t $(APP_NAME) .

docker-run:
	docker run -p $(PORT):$(PORT) --env-file .env $(APP_NAME)
