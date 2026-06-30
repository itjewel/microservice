# System Design & Architecture Presentation

## Microservice E-Commerce Platform

**Author:** Jewel Mia
**Tech Stack:** Go, PostgreSQL, gRPC, RabbitMQ, Docker
**Architecture:** Clean Architecture + Domain-Driven Design (DDD)

---

## Slide 1: Project Overview

### What We Built
A **production-grade e-commerce backend** with 5 independent microservices, each with its own database, communicating via gRPC (synchronous) and RabbitMQ (asynchronous).

### Why Microservices?
| Monolith | Microservice |
|----------|-------------|
| Single codebase, single deploy | Independent deploy per service |
| Single database = bottleneck | Database per service = scalable |
| One failure = entire system down | One failure = only that service affected |
| Scale everything together | Scale only what needs it |
| Easy to start | Better for growth |

### Our Services
```
┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────┐
│   Auth   │  │   User   │  │ Payment  │  │  Order   │  │ Notification │
│  :8081   │  │  :8082   │  │  :8083   │  │  :8084   │  │    :8085     │
└──────────┘  └──────────┘  └──────────┘  └──────────┘  └──────────────┘
     │              │             │              │               │
     ▼              ▼             ▼              ▼               ▼
 ┌────────┐   ┌────────┐   ┌────────┐    ┌────────┐     ┌────────────┐
 │auth_db │   │user_db │   │pay_db  │    │order_db│     │notif_db    │
 └────────┘   └────────┘   └────────┘    └────────┘     └────────────┘
```

---

## Slide 2: Architecture Patterns

### Clean Architecture (Uncle Bob)

```
    ┌────────────────────────────────────────────┐
    │           Interface Layer                  │
    │     HTTP Handlers, gRPC, Middleware         │
    │                                            │
    │   ┌────────────────────────────────────┐   │
    │   │       Application Layer            │   │
    │   │    Use Cases, DTOs, Services       │   │
    │   │                                    │   │
    │   │   ┌────────────────────────────┐   │   │
    │   │   │      Domain Layer          │   │   │
    │   │   │  Entities, Value Objects   │   │   │
    │   │   │  Repository Interfaces     │   │   │
    │   │   └────────────────────────────┘   │   │
    │   │                                    │   │
    │   └────────────────────────────────────┘   │
    │                                            │
    └────────────────────────────────────────────┘
           ▲
    ┌──────┴──────────────────────────────────┐
    │        Infrastructure Layer             │
    │   PostgreSQL, RabbitMQ, Config, gRPC    │
    └─────────────────────────────────────────┘
```

### Key Rule
**Dependencies point inward only.**
- Domain knows nothing about HTTP, databases, or message brokers
- Application layer depends only on Domain
- Infrastructure implements Domain interfaces

### Why This Matters
- **Testable**: Mock any layer independently
- **Flexible**: Swap PostgreSQL for MongoDB without touching business logic
- **Maintainable**: Change HTTP framework without touching domain

---

## Slide 3: Domain-Driven Design (DDD)

### DDD Building Blocks We Used

| Concept | Example | Purpose |
|---------|---------|---------|
| **Entity** | User, Order, Payment | Has identity (UUID), mutable |
| **Value Object** | Email, Money, Phone, OrderStatus | No identity, immutable, self-validating |
| **Aggregate Root** | Order (owns OrderItems) | Consistency boundary, controls child entities |
| **Repository** | UserRepository interface | Abstracts data access, defined in domain |
| **Domain Service** | AuthService, PaymentService | Business logic orchestration |
| **Domain Event** | OrderCreated, PaymentCompleted | Async communication between bounded contexts |

### Bounded Contexts

Each service is a **bounded context** - it owns its data and speaks its own language:

```
┌─────────────────┐     ┌─────────────────┐
│  Auth Context    │     │  User Context    │
│                  │     │                  │
│  • User entity   │     │  • UserProfile   │
│  • Email VO      │     │  • Address       │
│  • JWT tokens    │     │  • Phone VO      │
└─────────────────┘     └─────────────────┘

┌─────────────────┐     ┌─────────────────┐
│ Payment Context  │     │  Order Context   │
│                  │     │                  │
│  • Payment       │     │  • Order (root)  │
│  • PaymentMethod │     │  • OrderItem     │
│  • Money VO      │     │  • OrderStatus   │
│  • Currency VO   │     │    State Machine │
└─────────────────┘     └─────────────────┘

┌─────────────────────────────────────────┐
│         Notification Context             │
│                                          │
│  • Notification    • Template            │
│  • Channel VO      • Sender interface    │
│  • Strategy Pattern (Email/SMS/Push)     │
└──────────────────────────────────────────┘
```

---

## Slide 4: Communication Patterns

### Pattern 1: Synchronous (gRPC)

**When:** You need an immediate answer before proceeding.

```
Order Service ──gRPC──▶ Payment Service
     "Process payment for $109.97"
              ◀──response──
     "{success: true, payment_id: xxx}"
```

**Why gRPC over REST?**
| Feature | REST (JSON) | gRPC (Protobuf) |
|---------|------------|-----------------|
| Speed | Slower (text parsing) | **10x faster** (binary) |
| Type Safety | None (runtime errors) | **Compile-time** contracts |
| Streaming | Workarounds needed | **Built-in** bidirectional |
| Code Gen | Manual clients | **Auto-generated** from .proto |
| Best For | Public APIs | **Service-to-service** |

**Our Proto Definition:**
```protobuf
service PaymentGrpcService {
  rpc ProcessPayment(ProcessPaymentRequest) returns (ProcessPaymentResponse);
  rpc GetPayment(GetPaymentRequest) returns (GetPaymentResponse);
  rpc RefundPayment(RefundPaymentRequest) returns (RefundPaymentResponse);
}
```

### Pattern 2: Asynchronous (RabbitMQ)

**When:** Fire-and-forget. The caller doesn't need to wait.

```
Order Service ──publish──▶ RabbitMQ ──deliver──▶ Notification Service
  "order.created"           Exchange              "Send confirmation email"
                          (topic routing)
```

**Why Async?**
- **Decoupled**: If Notification Service is down, orders still work
- **Scalable**: Add more consumers to handle load
- **Resilient**: Messages persist in queue until processed

**Our Event Structure:**
```json
{
  "type": "created",
  "source": "order-service",
  "data": {
    "order_id": "uuid",
    "user_id": "uuid",
    "total_amount": 109.97,
    "currency": "USD",
    "item_count": 3
  },
  "timestamp": "2026-06-21T10:00:00Z"
}
```

**Routing Keys:**
| Event | Routing Key | Published By | Consumed By |
|-------|------------|-------------|-------------|
| Order created | order.created | Order Service | Notification |
| Status changed | order.status_updated | Order Service | Notification |
| Order cancelled | order.cancelled | Order Service | Notification |
| Payment done | payment.completed | Payment Service | Notification |
| Payment refund | payment.refunded | Payment Service | Notification |

---

## Slide 5: Database Design

### Database-Per-Service Pattern

Each service has its own PostgreSQL database. Services **never** access each other's database directly.

```
 Auth Service ──────▶ mic_auth_db
                       └── users

 User Service ──────▶ mic_user_db
                       ├── user_profiles
                       └── addresses

 Payment Service ───▶ mic_payment_db
                       ├── payments
                       └── payment_methods

 Order Service ─────▶ mic_order_db
                       ├── orders
                       └── order_items

 Notification ──────▶ mic_notification_db
                       ├── notifications
                       └── notification_templates
```

### Why Separate Databases?
- **Independent scaling**: Order DB can grow without affecting Auth DB
- **Independent migration**: Each service migrates at its own pace
- **Failure isolation**: Payment DB crash doesn't take down User service
- **Technology freedom**: Could use MongoDB for notifications, Redis for auth

### Migration Strategy
- SQL migration files with `golang-migrate`
- Embedded in binary via Go `embed`
- Auto-runs on service startup
- Version tracked in `schema_migrations` table
- Up + Down migrations for rollback

---

## Slide 6: Security Design

### JWT Authentication Flow

```
    Client                Auth Service              Other Services
      │                        │                          │
      │  POST /auth/login      │                          │
      │───────────────────────▶│                          │
      │                        │ Validate credentials     │
      │                        │ Generate JWT tokens      │
      │  {access_token,        │                          │
      │   refresh_token}       │                          │
      │◀───────────────────────│                          │
      │                        │                          │
      │  GET /api/v1/orders    │                          │
      │  Authorization: Bearer │                          │
      │────────────────────────┼─────────────────────────▶│
      │                        │    Middleware validates   │
      │                        │    JWT, extracts user_id  │
      │                        │    from token claims      │
      │  {orders data}         │                          │
      │◀───────────────────────┼──────────────────────────│
```

### Security Layers
| Layer | Implementation |
|-------|---------------|
| Password Storage | bcrypt hashing (cost 10) |
| Token Auth | JWT with HMAC-SHA256 |
| Token Expiry | Access: 15 min, Refresh: 7 days |
| Input Validation | Gin binding validators |
| SQL Injection | GORM parameterized queries |
| Secrets | .env files (gitignored) |

---

## Slide 7: Design Patterns Used

### 1. Repository Pattern
```go
// Domain layer - interface (contract)
type UserRepository interface {
    Create(ctx context.Context, user *entity.User) error
    FindByEmail(ctx context.Context, email string) (*entity.User, error)
}

// Infrastructure layer - implementation
type PostgresUserRepository struct {
    db *gorm.DB
}

func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
    var user entity.User
    err := r.db.Where("email = ?", email).First(&user).Error
    return &user, err
}
```

### 2. Strategy Pattern (Notification Senders)
```go
// Domain - sender interface
type NotificationSender interface {
    Send(ctx context.Context, notification *entity.Notification) error
}

// Infrastructure - implementations
type EmailSender struct { /* SMTP config */ }
type SMSSender struct   { /* Twilio config */ }
type PushSender struct   { /* FCM config */ }

// Wire up at startup
senders := map[Channel]NotificationSender{
    ChannelEmail: sender.NewEmailSender(...),
    ChannelSMS:   sender.NewSMSSender(...),
    ChannelPush:  sender.NewPushSender(...),
}
```

### 3. Aggregate Root Pattern (Order)
```go
// Order is the aggregate root - it controls OrderItems
type Order struct {
    Items []OrderItem  // owned by Order
}

func (o *Order) AddItem(item *OrderItem) error {
    if o.Status != OrderStatusPending {
        return errors.New("can only add items to pending orders")
    }
    item.OrderID = o.ID
    o.Items = append(o.Items, *item)
    o.CalculateTotal()  // invariant maintained
    return nil
}
```

### 4. State Machine Pattern (Order Status)
```go
// Only valid transitions are allowed
var validTransitions = map[OrderStatus][]OrderStatus{
    OrderStatusPending:    {OrderStatusConfirmed, OrderStatusCancelled},
    OrderStatusConfirmed:  {OrderStatusProcessing, OrderStatusCancelled},
    OrderStatusProcessing: {OrderStatusShipped, OrderStatusCancelled},
    OrderStatusShipped:    {OrderStatusDelivered},
    OrderStatusDelivered:  {OrderStatusRefunded},
}

func (s OrderStatus) TransitionTo(target OrderStatus) (OrderStatus, error) {
    for _, valid := range validTransitions[s] {
        if valid == target {
            return target, nil
        }
    }
    return s, fmt.Errorf("cannot transition from %s to %s", s, target)
}
```

### 5. DTO Pattern (Data Transfer Objects)
```go
// Request DTO - what comes in from HTTP
type CreateOrderRequest struct {
    Currency string               `json:"currency"`
    Items    []CreateOrderItemDTO `json:"items" binding:"required"`
}

// Response DTO - what goes out to HTTP
type OrderResponse struct {
    ID          string  `json:"id"`
    TotalAmount float64 `json:"total_amount"`
    Status      string  `json:"status"`
}

// Mapper function - entity → DTO
func ToOrderResponse(order *entity.Order) OrderResponse { ... }
```

---

## Slide 8: Project Structure

```
microservice/
├── docker-compose.yml              # Run everything
├── Makefile                         # Build/run/test commands
├── README.md                        # Getting started
├── .gitignore                       # Excludes .env files
│
├── docs/
│   ├── diagrams/README.md           # UML diagrams (Mermaid)
│   ├── api/README.md                # API documentation
│   └── architecture/SYSTEM_DESIGN.md # This presentation
│
└── services/
    ├── auth-service/                 # :8081
    ├── user-service/                 # :8082
    ├── payment-service/              # :8083 + :9083 gRPC
    ├── order-service/                # :8084
    └── notification-service/         # :8085
        │
        ├── cmd/main.go               # Entry point
        ├── internal/
        │   ├── domain/               # Business rules
        │   │   ├── entity/           # Entities
        │   │   ├── valueobject/      # Value objects
        │   │   └── repository/       # Interfaces
        │   ├── application/          # Use cases
        │   │   ├── dto/              # Request/Response
        │   │   └── service/          # Business logic
        │   ├── infrastructure/       # External concerns
        │   │   ├── persistence/      # DB implementation
        │   │   ├── migration/        # SQL migrations
        │   │   ├── config/           # Env config
        │   │   ├── rabbitmq/         # Event pub/sub
        │   │   └── grpcclient/       # gRPC clients
        │   └── interfaces/           # Adapters
        │       ├── http/             # REST handlers
        │       └── grpc/             # gRPC server
        ├── migrations/               # Raw SQL files
        ├── proto/                    # Protocol Buffers
        ├── docs/                     # Swagger generated
        ├── .env                      # Local config
        ├── .env.example              # Template
        ├── Dockerfile                # Container build
        ├── Makefile                  # Service commands
        └── go.mod                    # Dependencies
```

---

## Slide 9: Technology Choices

| Technology | Why We Chose It |
|-----------|----------------|
| **Go** | Fast compilation, built-in concurrency, small binaries, great for microservices |
| **Gin** | Fastest Go HTTP framework, middleware support, validator integration |
| **GORM** | Type-safe ORM, auto-migration, relationship support, PostgreSQL optimized |
| **PostgreSQL** | ACID compliant, JSONB support, UUID native, production-proven |
| **gRPC** | 10x faster than REST for service-to-service, type-safe contracts, code generation |
| **RabbitMQ** | Reliable message delivery, topic routing, management dashboard, dead letter queues |
| **JWT** | Stateless auth, no session storage needed, cross-service validation |
| **Docker** | Consistent environments, easy deployment, service isolation |
| **golang-migrate** | Version-controlled SQL migrations, up/down support, embedded in binary |
| **Swagger** | Interactive API testing, auto-generated from code annotations |

---

## Slide 10: How to Scale This System

### Current (Learning Stage)
```
1 instance per service → good for development
```

### Production Scaling
```
                    ┌─────────────┐
                    │ Load Balancer│
                    └──────┬──────┘
                           │
            ┌──────────────┼──────────────┐
            ▼              ▼              ▼
      ┌──────────┐  ┌──────────┐  ┌──────────┐
      │ Order    │  │ Order    │  │ Order    │
      │ Service  │  │ Service  │  │ Service  │
      │ (pod 1)  │  │ (pod 2)  │  │ (pod 3)  │
      └──────────┘  └──────────┘  └──────────┘
```

### Next Steps to Production
| Step | What | Why |
|------|------|-----|
| 1 | API Gateway (Kong/Traefik) | Single entry point, rate limiting, routing |
| 2 | Service Discovery (Consul) | Dynamic service location |
| 3 | Circuit Breaker (go-resilience) | Handle service failures gracefully |
| 4 | Distributed Tracing (Jaeger) | Track requests across services |
| 5 | Centralized Logging (ELK) | Aggregate logs from all services |
| 6 | Kubernetes | Container orchestration, auto-scaling |
| 7 | Redis Cache | Cache frequent reads, session store |
| 8 | Event Sourcing | Full audit trail, replay events |

---

## Slide 11: Lessons & Trade-offs

### What Microservices Solve
- **Independent deployment** - deploy Order Service without touching Auth
- **Technology flexibility** - different language/DB per service if needed
- **Team autonomy** - separate teams own separate services
- **Fault isolation** - Payment crash doesn't affect User profiles

### What Microservices Cost
- **Complexity** - distributed systems are harder to debug
- **Data consistency** - no cross-service transactions (eventual consistency)
- **Network latency** - gRPC calls add overhead vs function calls
- **Operational overhead** - 5 databases, 5 deployments, 5 log streams

### Golden Rule
> Start with a monolith. Split into microservices only when you have a clear reason: team boundaries, scaling bottlenecks, or deployment independence.

---

## Slide 12: Running the Demo

```bash
# 1. Start everything
docker compose up --build -d

# 2. Register user
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"demo@test.com","password":"password123","first_name":"Demo","last_name":"User"}'

# 3. Create payment method
curl -X POST http://localhost:8083/api/v1/payment-methods \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"type":"card","provider":"visa","account_number":"4242","is_default":true}'

# 4. Create order (triggers gRPC + RabbitMQ)
curl -X POST http://localhost:8084/api/v1/orders \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"currency":"USD","payment_method_id":"$PM_ID","items":[{"product_id":"550e8400-e29b-41d4-a716-446655440000","product_name":"Go Book","quantity":1,"unit_price":29.99}]}'

# 5. Watch the magic
docker compose logs -f order-service payment-service notification-service
```

### What You'll See
```
order-service        │ [Order] Calling Payment Service via gRPC
payment-service      │ [gRPC] ProcessPayment called: amount=29.99
payment-service      │ [gRPC] ProcessPayment success: payment_id=xxx
order-service        │ [gRPC] Payment Service responded: success=true
order-service        │ [RabbitMQ] Published event: order.created
notification-service │ [RabbitMQ] Received event: order.created
notification-service │ [EMAIL] Sending: Order Confirmation
```

### Swagger UI
Open http://localhost:8081/swagger/index.html in your browser.
