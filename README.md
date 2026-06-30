# Microservice Project

A full e-commerce microservice architecture built with **Go**, **Clean Architecture**, and **DDD (Domain-Driven Design)**.

5 independent services communicating via **gRPC** (synchronous) and **RabbitMQ** (asynchronous events), each with its own PostgreSQL database and Swagger API documentation.

---

## Architecture

```
┌────────┐     ┌────────────┐     gRPC (:9083)      ┌─────────────────┐
│ Client │────►│   Order    │──────────────────────►│    Payment      │
│        │     │  Service   │                       │    Service      │
└────────┘     │  (:8084)   │                       │   (:8083)       │
               └─────┬──────┘                       └────────┬────────┘
                     │                                       │
                     │  publishes events                     │  publishes events
                     │  (order.created,                      │  (payment.completed,
                     │   order.cancelled,                    │   payment.refunded)
                     │   order.status_updated)               │
                     ▼                                       ▼
               ┌─────────────────────────────────────────────────┐
               │                   RabbitMQ                       │
               │              (message broker)                    │
               └──────────────────────┬──────────────────────────┘
                                      │  subscribes to all events
                                      ▼
                              ┌───────────────────┐
                              │   Notification    │
                              │    Service        │
                              │   (:8085)         │
                              └───────────────────┘

┌────────────┐        ┌──────────────┐
│   Auth     │        │    User      │
│  Service   │        │   Service    │
│  (:8081)   │        │  (:8082)     │
└────────────┘        └──────────────┘
```

## Services Overview

| # | Service | HTTP Port | gRPC Port | Database | Description |
|---|---------|-----------|-----------|----------|-------------|
| 1 | **Auth Service** | 8081 | - | auth_db (5433) | Registration, Login, JWT tokens, refresh tokens |
| 2 | **User Service** | 8082 | - | user_db (5434) | User profiles, addresses |
| 3 | **Payment Service** | 8083 | 9083 | payment_db (5435) | Payments, payment methods, refunds |
| 4 | **Order Service** | 8084 | - | order_db (5436) | Orders, order items, status management |
| 5 | **Notification Service** | 8085 | - | notification_db (5437) | Email/SMS/Push notifications, templates |

| Infrastructure | Port | Description |
|----------------|------|-------------|
| **RabbitMQ** | 5672 (AMQP), 15672 (Dashboard) | Message broker for async events |

---

## Prerequisites

Install the following before starting:

### 1. Go (v1.23+)

```bash
# Check if installed
go version

# Install on Ubuntu/Debian
sudo apt update
sudo apt install -y golang-go

# Or download from https://go.dev/dl/
wget https://go.dev/dl/go1.23.4.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.23.4.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin' >> ~/.bashrc
source ~/.bashrc
```

### 2. Docker & Docker Compose

```bash
# Check if installed
docker --version
docker compose version

# Install Docker on Ubuntu/Debian
sudo apt update
sudo apt install -y docker.io docker-compose-v2
sudo usermod -aG docker $USER
# Log out and back in for group changes to take effect
```

### 3. Swagger CLI (swag) - for regenerating docs

```bash
# Install swag
go install github.com/swaggo/swag/cmd/swag@latest

# Verify
swag --version
```

### 4. Protocol Buffers (protoc) - only if modifying .proto files

```bash
# Install protoc
sudo apt install -y protobuf-compiler

# Install Go protoc plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

---

## Quick Start

### Option 1: Docker Compose (Recommended)

Start everything with one command:

```bash
# Clone and enter the project
cd /home/md-jewel-mia/projects/microservice

# Start all services + databases + RabbitMQ
docker compose up --build -d

# Check all services are running
docker compose ps

# Watch logs
docker compose logs -f
```

Wait ~30 seconds for all services to fully start.

### Option 2: Run Individually (for development)

You need PostgreSQL and RabbitMQ running locally first:

```bash
# Start only infrastructure (databases + RabbitMQ)
docker compose up -d auth-db user-db payment-db order-db notification-db rabbitmq

# Then run each service in separate terminals:

# Terminal 1 - Auth Service
cd services/auth-service
export DB_HOST=localhost DB_PORT=5433 DB_USER=godomain DB_PASSWORD=password DB_NAME=mic_auth_db DB_SSLMODE=disable JWT_SECRET=my-secret-key
go run cmd/main.go

# Terminal 2 - User Service
cd services/user-service
export DB_HOST=localhost DB_PORT=5434 DB_USER=godomain DB_PASSWORD=password DB_NAME=miro_user_db DB_SSLMODE=disable JWT_SECRET=my-secret-key
go run cmd/main.go

# Terminal 3 - Payment Service (start before Order Service!)
cd services/payment-service
export DB_HOST=localhost DB_PORT=5435 DB_USER=godomain DB_PASSWORD=password DB_NAME=mic_payment_db DB_SSLMODE=disable JWT_SECRET=my-secret-key GRPC_PORT=9083 RABBITMQ_URL=amqp://guest:guest@localhost:5672/
go run cmd/main.go

# Terminal 4 - Order Service
cd services/order-service
export DB_HOST=localhost DB_PORT=5436 DB_USER=godomain DB_PASSWORD=password DB_NAME=mic_order_db DB_SSLMODE=disable JWT_SECRET=my-secret-key PAYMENT_SERVICE_GRPC_ADDR=localhost:9083 RABBITMQ_URL=amqp://guest:guest@localhost:5672/
go run cmd/main.go

# Terminal 5 - Notification Service
cd services/notification-service
export DB_HOST=localhost DB_PORT=5437 DB_USER=godomain DB_PASSWORD=password DB_NAME=mic_notification_db DB_SSLMODE=disable JWT_SECRET=my-secret-key RABBITMQ_URL=amqp://guest:guest@localhost:5672/
go run cmd/main.go
```

---

## Swagger API Documentation

Once services are running, open these URLs in your browser:

| Service | Swagger UI URL |
|---------|---------------|
| Auth Service | http://localhost:8081/swagger/index.html |
| User Service | http://localhost:8082/swagger/index.html |
| Payment Service | http://localhost:8083/swagger/index.html |
| Order Service | http://localhost:8084/swagger/index.html |
| Notification Service | http://localhost:8085/swagger/index.html |
| RabbitMQ Dashboard | http://localhost:15672 (guest/guest) |

### How to use Swagger UI

1. Open any Swagger URL above
2. For **Auth Service**, you can directly call Register and Login (no token needed)
3. For all other services, you need a JWT token:
   - Call `POST /api/v1/auth/register` or `POST /api/v1/auth/login` first
   - Copy the `access_token` from the response
   - Click the **Authorize** button (lock icon at top right)
   - Enter: `Bearer YOUR_TOKEN_HERE`
   - Click **Authorize** and close
   - Now all endpoints will include your token automatically

### Regenerate Swagger Docs

If you modify handler annotations, regenerate docs:

```bash
# For a specific service
cd services/auth-service
swag init -g cmd/main.go -o docs

# For all services
for svc in auth-service user-service payment-service order-service notification-service; do
  cd services/$svc && swag init -g cmd/main.go -o docs && cd ../..
done
```

---

## Testing the Full Flow

### Step 1: Register a user

```bash
curl -s -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "jewel@test.com",
    "password": "password123",
    "first_name": "Jewel",
    "last_name": "Mia"
  }' | jq .
```

### Step 2: Login to get JWT token

```bash
curl -s -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "jewel@test.com",
    "password": "password123"
  }' | jq .
```

Save the `access_token` value - use it as `$TOKEN` below:

```bash
export TOKEN="paste_your_token_here"
```

### Step 3: Create a payment method

```bash
curl -s -X POST http://localhost:8083/api/v1/payment-methods \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "type": "card",
    "provider": "visa",
    "account_number": "4242424242424242",
    "is_default": true
  }' | jq .
```

Save the payment method `id` from the response:

```bash
export PAYMENT_METHOD_ID="paste_payment_method_id_here"
```

### Step 4: Create an order (triggers gRPC + RabbitMQ!)

```bash
curl -s -X POST http://localhost:8084/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "currency": "USD",
    "payment_method_id": "'$PAYMENT_METHOD_ID'",
    "items": [
      {
        "product_id": "550e8400-e29b-41d4-a716-446655440000",
        "product_name": "Golang Book",
        "quantity": 2,
        "unit_price": 29.99
      },
      {
        "product_id": "550e8400-e29b-41d4-a716-446655440001",
        "product_name": "Docker Course",
        "quantity": 1,
        "unit_price": 49.99
      }
    ]
  }' | jq .
```

### Step 5: Watch the communication in logs

```bash
docker compose logs -f order-service payment-service notification-service
```

You'll see:
```
order-service        | [Order] Calling Payment Service via gRPC for order xxx
payment-service      | [gRPC] ProcessPayment called: order_id=xxx, amount=109.97
payment-service      | [gRPC] ProcessPayment success: payment_id=yyy
order-service        | [gRPC] Payment Service responded: success=true
order-service        | [RabbitMQ] Published event: order.created
notification-service | [RabbitMQ] Received event: routing_key=order.created
notification-service | [Event] Order Created: order_id=xxx, amount=109.97 USD
notification-service | [EMAIL] Sending notification: Order Confirmation
```

### Step 6: Update order status (triggers notification)

```bash
export ORDER_ID="paste_order_id_here"

curl -s -X PUT http://localhost:8084/api/v1/orders/$ORDER_ID/status \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"status": "shipped"}' | jq .
```

### Step 7: Check notifications

```bash
export USER_ID="paste_user_id_here"

curl -s http://localhost:8085/api/v1/notifications/user/$USER_ID \
  -H "Authorization: Bearer $TOKEN" | jq .
```

---

## Project Structure (Clean Architecture + DDD)

Each service follows this structure:

```
service-name/
├── cmd/
│   └── main.go                              # Entry point - wires all layers
├── internal/
│   ├── domain/                              # DOMAIN LAYER (innermost - zero dependencies)
│   │   ├── entity/                          #   Aggregate roots & entities
│   │   ├── valueobject/                     #   Value objects with validation
│   │   └── repository/                      #   Repository interfaces (contracts only)
│   ├── application/                         # APPLICATION LAYER (use cases)
│   │   ├── dto/                             #   Request/Response DTOs
│   │   └── service/                         #   Business logic orchestration
│   ├── infrastructure/                      # INFRASTRUCTURE LAYER (external concerns)
│   │   ├── persistence/                     #   Repository implementations (PostgreSQL + GORM)
│   │   ├── config/                          #   Environment-based configuration
│   │   ├── grpcclient/                      #   gRPC clients (order-service)
│   │   └── rabbitmq/                        #   RabbitMQ publisher/consumer
│   └── interfaces/                          # INTERFACE LAYER (outermost)
│       ├── http/
│       │   ├── handler/                     #   HTTP handlers (with Swagger annotations)
│       │   ├── middleware/                  #   JWT auth middleware
│       │   └── router.go                    #   Route definitions + Swagger UI
│       └── grpc/                            #   gRPC server (payment-service)
├── proto/                                   # Protocol Buffer definitions
├── docs/                                    # Generated Swagger docs
├── go.mod
├── Dockerfile                               # Multi-stage Docker build
└── Makefile                                 # Build/run/test commands
```

### Clean Architecture Rule

Dependencies point inward only:

```
Interfaces → Application → Domain
Infrastructure → Domain

Domain knows NOTHING about the outer layers.
```

### DDD Concepts per Service

| Service | DDD Concepts |
|---------|-------------|
| Auth | Entity (User), Value Object (Email), Repository Pattern |
| User | Multiple Entities (Profile + Address), Domain Errors |
| Payment | Rich Value Objects (Money, Currency), Status Transitions |
| Order | Aggregate Root (Order owns OrderItems), State Machine (status transitions) |
| Notification | Strategy Pattern (email/SMS/push senders), Templates |

---

## Communication Patterns

### 1. gRPC (Synchronous) - Order ↔ Payment

When an order is created with a `payment_method_id`, the Order Service calls Payment Service via gRPC to process the payment before confirming the order.

```
Order Service → gRPC call → Payment Service
              ← response ←
```

- Proto file: `services/payment-service/proto/payment.proto`
- Server: `services/payment-service/internal/interfaces/grpc/`
- Client: `services/order-service/internal/infrastructure/grpcclient/`

### 2. RabbitMQ (Asynchronous) - Events → Notification

Services publish events to RabbitMQ. The Notification Service subscribes and sends notifications.

```
Order/Payment Service → publish event → RabbitMQ → Notification Service
```

Events:
- `order.created` - sends order confirmation email
- `order.status_updated` - sends status update email
- `order.cancelled` - sends cancellation email
- `payment.completed` - sends payment receipt email
- `payment.refunded` - sends refund confirmation email

---

## Useful Commands

```bash
# Start all services
docker compose up --build -d

# Stop all services
docker compose down

# Stop and remove all data (databases + RabbitMQ)
docker compose down -v

# View logs for all services
docker compose logs -f

# View logs for specific service
docker compose logs -f order-service

# Rebuild a specific service
docker compose up --build -d order-service

# Build all services locally
make build

# Run tests
make test

# Check health of any service
curl http://localhost:8081/health
curl http://localhost:8082/health
curl http://localhost:8083/health
curl http://localhost:8084/health
curl http://localhost:8085/health
```

---

## Environment Variables

All services share a common set of environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_PORT` | HTTP server port | varies per service |
| `DB_HOST` | PostgreSQL host | localhost |
| `DB_PORT` | PostgreSQL port | 5432 |
| `DB_USER` | Database user | postgres |
| `DB_PASSWORD` | Database password | postgres |
| `DB_NAME` | Database name | varies per service |
| `DB_SSLMODE` | SSL mode | disable |
| `JWT_SECRET` | JWT signing secret | your-secret-key |
| `RABBITMQ_URL` | RabbitMQ connection URL | amqp://guest:guest@localhost:5672/ |
| `PAYMENT_SERVICE_GRPC_ADDR` | Payment gRPC address (order-service only) | localhost:9083 |
| `GRPC_PORT` | gRPC server port (payment-service only) | 9083 |

---

## Tech Stack

- **Language**: Go 1.23+
- **HTTP Framework**: Gin
- **ORM**: GORM
- **Database**: PostgreSQL 16
- **Authentication**: JWT (golang-jwt)
- **Password Hashing**: bcrypt
- **gRPC**: google.golang.org/grpc + protobuf
- **Message Broker**: RabbitMQ (amqp091-go)
- **API Docs**: Swagger (swaggo/gin-swagger)
- **Containerization**: Docker + Docker Compose
