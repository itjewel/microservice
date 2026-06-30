# UML Diagrams

All diagrams use [Mermaid](https://mermaid.js.org/) syntax. View them on GitHub (renders automatically) or paste into [mermaid.live](https://mermaid.live) for editing.

---

## 1. System Architecture - High Level

```mermaid
graph TB
    Client[🖥️ Client / Browser]

    subgraph API_Gateway[API Layer - Ports]
        AUTH[Auth Service<br/>:8081]
        USER[User Service<br/>:8082]
        PAY[Payment Service<br/>:8083 HTTP / :9083 gRPC]
        ORD[Order Service<br/>:8084]
        NOTIF[Notification Service<br/>:8085]
    end

    subgraph Message_Broker[Message Broker]
        RMQ[RabbitMQ<br/>Exchange: microservice_events<br/>:5672 AMQP / :15672 Dashboard]
    end

    subgraph Databases[PostgreSQL Databases]
        DB1[(mic_auth_db)]
        DB2[(mic_user_db)]
        DB3[(mic_payment_db)]
        DB4[(mic_order_db)]
        DB5[(mic_notification_db)]
    end

    subgraph External[External Services]
        SMTP[SMTP Server]
        SMS[SMS Gateway]
        PUSH[FCM Push]
    end

    Client --> AUTH
    Client --> USER
    Client --> PAY
    Client --> ORD
    Client --> NOTIF

    AUTH --> DB1
    USER --> DB2
    PAY --> DB3
    ORD --> DB4
    NOTIF --> DB5

    ORD -- "gRPC :9083<br/>ProcessPayment" --> PAY
    ORD -- "publish events" --> RMQ
    PAY -- "publish events" --> RMQ
    RMQ -- "subscribe events" --> NOTIF

    NOTIF -.-> SMTP
    NOTIF -.-> SMS
    NOTIF -.-> PUSH

    style RMQ fill:#ff6b35,color:#fff
    style AUTH fill:#2196F3,color:#fff
    style USER fill:#4CAF50,color:#fff
    style PAY fill:#9C27B0,color:#fff
    style ORD fill:#FF9800,color:#fff
    style NOTIF fill:#E91E63,color:#fff
```

---

## 2. Service Communication Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant A as Auth Service
    participant O as Order Service
    participant P as Payment Service
    participant R as RabbitMQ
    participant N as Notification Service

    Note over C,N: 🔐 Authentication Flow
    C->>A: POST /api/v1/auth/register
    A-->>C: {access_token, refresh_token, user}

    C->>A: POST /api/v1/auth/login
    A-->>C: {access_token, refresh_token, user}

    Note over C,N: 📦 Order Creation Flow (gRPC + Events)
    C->>O: POST /api/v1/orders<br/>[Bearer Token]
    O->>P: gRPC: ProcessPayment(order_id, amount, currency)
    P-->>O: {success: true, payment_id, transaction_id}
    O->>O: Save order with payment_id, status=confirmed
    O->>R: Publish: order.created
    O-->>C: {order with payment confirmed}

    R->>N: Deliver: order.created
    N->>N: Send "Order Confirmation" email

    Note over C,N: 🚚 Order Status Update Flow
    C->>O: PUT /api/v1/orders/:id/status {status: "shipped"}
    O->>O: Validate status transition
    O->>R: Publish: order.status_updated
    O-->>C: {updated order}

    R->>N: Deliver: order.status_updated
    N->>N: Send "Order Shipped" email

    Note over C,N: ❌ Order Cancellation Flow
    C->>O: PUT /api/v1/orders/:id/cancel
    O->>R: Publish: order.cancelled
    O-->>C: {cancelled order}

    R->>N: Deliver: order.cancelled
    N->>N: Send "Order Cancelled" email
```

---

## 3. Clean Architecture Layers

```mermaid
graph TB
    subgraph Outer[Interface Layer - Adapters]
        HTTP[HTTP Handlers<br/>Gin Framework]
        GRPC[gRPC Server/Client]
        MW[Auth Middleware<br/>JWT Validation]
        SWAGGER[Swagger UI]
    end

    subgraph Middle[Application Layer - Use Cases]
        SVC[Application Service<br/>Business Orchestration]
        DTO_IN[Request DTOs<br/>Input Validation]
        DTO_OUT[Response DTOs<br/>Output Mapping]
    end

    subgraph Core[Domain Layer - Business Rules]
        ENT[Entities<br/>Aggregate Roots]
        VO[Value Objects<br/>Immutable + Validated]
        REPO_IF[Repository Interfaces<br/>Contracts Only]
        DOMAIN_ERR[Domain Errors]
    end

    subgraph Infra[Infrastructure Layer - External]
        REPO_IMPL[Repository Implementations<br/>PostgreSQL + GORM]
        MIG[Migration Runner<br/>golang-migrate]
        CFG[Config<br/>Environment + .env]
        RMQ_PUB[RabbitMQ Publisher]
        RMQ_CON[RabbitMQ Consumer]
    end

    HTTP --> SVC
    GRPC --> SVC
    MW --> HTTP
    SVC --> ENT
    SVC --> VO
    SVC --> REPO_IF
    SVC --> DTO_IN
    SVC --> DTO_OUT
    REPO_IMPL -.->|implements| REPO_IF
    REPO_IMPL --> ENT
    RMQ_PUB --> SVC
    RMQ_CON --> SVC

    style Core fill:#1a237e,color:#fff
    style Middle fill:#283593,color:#fff
    style Outer fill:#3949ab,color:#fff
    style Infra fill:#5c6bc0,color:#fff
```

**Dependency Rule**: Dependencies point inward only. Domain knows nothing about HTTP, databases, or message brokers.

---

## 4. Domain Model - Entity Relationship Diagram

```mermaid
erDiagram
    USERS {
        uuid id PK
        varchar email UK
        varchar password_hash
        varchar first_name
        varchar last_name
        varchar role
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }

    USER_PROFILES {
        uuid id PK
        uuid user_id UK
        varchar first_name
        varchar last_name
        varchar phone
        date date_of_birth
        varchar avatar_url
        text bio
        timestamptz created_at
        timestamptz updated_at
    }

    ADDRESSES {
        uuid id PK
        uuid user_id FK
        varchar street
        varchar city
        varchar state
        varchar zip_code
        varchar country
        boolean is_default
        timestamptz created_at
        timestamptz updated_at
    }

    ORDERS {
        uuid id PK
        uuid user_id
        decimal total_amount
        varchar currency
        varchar status
        uuid shipping_address_id
        uuid payment_id
        text notes
        timestamptz created_at
        timestamptz updated_at
    }

    ORDER_ITEMS {
        uuid id PK
        uuid order_id FK
        uuid product_id
        varchar product_name
        integer quantity
        decimal unit_price
        decimal total_price
        timestamptz created_at
    }

    PAYMENTS {
        uuid id PK
        uuid order_id
        uuid user_id
        float amount
        varchar currency
        varchar status
        uuid payment_method_id
        varchar transaction_id UK
        varchar description
        timestamptz created_at
        timestamptz updated_at
    }

    PAYMENT_METHODS {
        uuid id PK
        uuid user_id
        varchar type
        varchar provider
        varchar account_number
        boolean is_default
        timestamptz created_at
        timestamptz updated_at
    }

    NOTIFICATIONS {
        uuid id PK
        uuid user_id
        uuid template_id FK
        varchar channel
        varchar title
        text body
        varchar status
        jsonb metadata
        timestamptz sent_at
        timestamptz read_at
        timestamptz created_at
        timestamptz updated_at
    }

    NOTIFICATION_TEMPLATES {
        uuid id PK
        varchar name UK
        varchar channel
        varchar subject
        text body
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }

    USER_PROFILES ||--o{ ADDRESSES : "has many"
    ORDERS ||--o{ ORDER_ITEMS : "contains"
    ORDERS ||--o| PAYMENTS : "paid by"
    PAYMENTS }o--|| PAYMENT_METHODS : "uses"
    NOTIFICATIONS }o--o| NOTIFICATION_TEMPLATES : "based on"
```

---

## 5. Order State Machine

```mermaid
stateDiagram-v2
    [*] --> pending : Order Created

    pending --> confirmed : Payment Success
    pending --> cancelled : User Cancels

    confirmed --> processing : Admin Processes
    confirmed --> cancelled : User Cancels

    processing --> shipped : Admin Ships
    processing --> cancelled : Admin Cancels

    shipped --> delivered : Delivery Confirmed

    delivered --> refunded : Refund Requested

    cancelled --> [*]
    delivered --> [*]
    refunded --> [*]

    note right of pending : Initial state
    note right of confirmed : Payment verified via gRPC
    note right of shipped : Triggers notification event
    note right of cancelled : Triggers cancellation email
```

---

## 6. Payment State Machine

```mermaid
stateDiagram-v2
    [*] --> pending : Payment Created

    pending --> processing : Start Processing
    pending --> completed : Direct Complete
    pending --> failed : Processing Error

    processing --> completed : Payment Success
    processing --> failed : Payment Error

    completed --> refunded : Refund Requested

    failed --> [*]
    refunded --> [*]
    completed --> [*]

    note right of pending : Created via gRPC from Order Service
    note right of completed : Publishes payment.completed event
    note right of refunded : Publishes payment.refunded event
```

---

## 7. Event-Driven Architecture (RabbitMQ)

```mermaid
graph LR
    subgraph Publishers
        OS[Order Service]
        PS[Payment Service]
    end

    subgraph RabbitMQ
        EX[Exchange<br/>microservice_events<br/>type: topic]
        Q[Queue<br/>notification_queue]
    end

    subgraph Subscriber
        NS[Notification Service]
    end

    OS -->|order.created| EX
    OS -->|order.status_updated| EX
    OS -->|order.cancelled| EX
    PS -->|payment.completed| EX
    PS -->|payment.refunded| EX

    EX -->|routing key match| Q
    Q --> NS

    subgraph "Event Payload"
        EP["{ type, source, data, timestamp }"]
    end

    style EX fill:#ff6b35,color:#fff
    style Q fill:#ffb74d,color:#000
    style OS fill:#FF9800,color:#fff
    style PS fill:#9C27B0,color:#fff
    style NS fill:#E91E63,color:#fff
```

---

## 8. Deployment Architecture (Docker Compose)

```mermaid
graph TB
    subgraph Docker_Network[Docker Network]
        subgraph Services[Microservices]
            A[auth-service<br/>:8081]
            U[user-service<br/>:8082]
            P[payment-service<br/>:8083 / :9083]
            O[order-service<br/>:8084]
            N[notification-service<br/>:8085]
        end

        subgraph Databases[PostgreSQL 16]
            ADB[(auth-db<br/>:5433)]
            UDB[(user-db<br/>:5434)]
            PDB[(payment-db<br/>:5435)]
            ODB[(order-db<br/>:5436)]
            NDB[(notification-db<br/>:5437)]
        end

        RMQ[RabbitMQ<br/>:5672 / :15672]
    end

    A --> ADB
    U --> UDB
    P --> PDB
    O --> ODB
    N --> NDB

    O -->|gRPC| P
    O -->|AMQP| RMQ
    P -->|AMQP| RMQ
    RMQ -->|AMQP| N

    style RMQ fill:#ff6b35,color:#fff
```

---

## 9. DDD Bounded Contexts

```mermaid
graph TB
    subgraph Auth_Context[Auth Context]
        AU[User Entity]
        AE[Email Value Object]
        AR[User Repository]
        AS[Auth Service<br/>Register, Login, JWT]
    end

    subgraph User_Context[User Context]
        UP[UserProfile Entity]
        UA[Address Entity]
        PH[Phone Value Object]
        UR[User Repository<br/>Address Repository]
        US[User Service<br/>CRUD, Addresses]
    end

    subgraph Payment_Context[Payment Context]
        PM[Payment Entity]
        PME[PaymentMethod Entity]
        MO[Money Value Object]
        CU[Currency Value Object]
        PR[Payment Repository]
        PS[Payment Service<br/>Process, Refund]
    end

    subgraph Order_Context[Order Context]
        OR[Order Aggregate Root]
        OI[OrderItem Entity]
        OS_VO[OrderStatus Value Object<br/>State Machine]
        ORP[Order Repository]
        OSV[Order Service<br/>Create, Status, Cancel]
    end

    subgraph Notification_Context[Notification Context]
        NO[Notification Entity]
        NT[Template Entity]
        CH[Channel Value Object]
        NR[Notification Repository]
        NS[Notification Service<br/>Send, Templates]
        SE[Sender Interface<br/>Email / SMS / Push]
    end

    Order_Context -->|gRPC| Payment_Context
    Order_Context -->|Events| Notification_Context
    Payment_Context -->|Events| Notification_Context

    style Auth_Context fill:#2196F3,color:#fff
    style User_Context fill:#4CAF50,color:#fff
    style Payment_Context fill:#9C27B0,color:#fff
    style Order_Context fill:#FF9800,color:#fff
    style Notification_Context fill:#E91E63,color:#fff
```
