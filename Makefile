.PHONY: all build run stop clean

SERVICES = auth-service user-service payment-service order-service notification-service

all: build

build:
	@for svc in $(SERVICES); do \
		echo "Building $$svc..."; \
		cd services/$$svc && go build -o bin/$$svc ./cmd/... && cd ../..; \
	done
	@echo "All services built successfully!"

run:
	docker compose up --build -d

stop:
	docker compose down

clean:
	docker compose down -v
	@for svc in $(SERVICES); do \
		rm -rf services/$$svc/bin; \
	done

logs:
	docker compose logs -f

logs-%:
	docker compose logs -f $*-service

test:
	@for svc in $(SERVICES); do \
		echo "Testing $$svc..."; \
		cd services/$$svc && go test ./... && cd ../..; \
	done
