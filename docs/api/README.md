# API Documentation

All services use REST APIs with JSON. Protected endpoints require `Authorization: Bearer <token>` header.

**Swagger UI** (interactive, run services first):
- Auth: http://localhost:8081/swagger/index.html
- User: http://localhost:8082/swagger/index.html
- Payment: http://localhost:8083/swagger/index.html
- Order: http://localhost:8084/swagger/index.html
- Notification: http://localhost:8085/swagger/index.html

---

## 1. Auth Service (`:8081`)

### POST `/api/v1/auth/register`
Create a new user account.

**Request:**
```json
{
  "email": "jewel@test.com",
  "password": "password123",
  "first_name": "Jewel",
  "last_name": "Mia"
}
```

**Response (201):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "jewel@test.com",
    "first_name": "Jewel",
    "last_name": "Mia",
    "role": "user",
    "is_active": true,
    "created_at": "2026-06-21T10:00:00Z"
  }
}
```

| Error | Code | When |
|-------|------|------|
| email_exists | 409 | Email already registered |
| invalid_email | 400 | Bad email format |
| validation_error | 400 | Missing required fields |

---

### POST `/api/v1/auth/login`
Login and get JWT tokens.

**Request:**
```json
{
  "email": "jewel@test.com",
  "password": "password123"
}
```

**Response (200):** Same structure as register response.

| Error | Code | When |
|-------|------|------|
| invalid_credentials | 401 | Wrong email/password |
| account_deactivated | 403 | Account disabled |

---

### POST `/api/v1/auth/refresh`
Get a new access token using refresh token.

**Request:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

**Response (200):** Same structure as register response.

---

### GET `/api/v1/auth/validate`
Validate a JWT token.

**Query Params:** `?token=eyJhbG...` or use `Authorization: Bearer <token>` header.

**Response (200):**
```json
{
  "valid": true,
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "jewel@test.com",
  "role": "user"
}
```

---

## 2. User Service (`:8082`) 🔒

> All endpoints require `Authorization: Bearer <token>`

### GET `/api/v1/users/:id`
Get user profile by ID.

**Response (200):**
```json
{
  "data": {
    "id": "uuid",
    "user_id": "uuid",
    "first_name": "Jewel",
    "last_name": "Mia",
    "full_name": "Jewel Mia",
    "phone": "+8801712345678",
    "date_of_birth": "1995-06-15",
    "avatar_url": "https://example.com/avatar.jpg",
    "bio": "Software Engineer",
    "addresses": [],
    "created_at": "2026-06-21T10:00:00Z",
    "updated_at": "2026-06-21T10:00:00Z"
  }
}
```

### PUT `/api/v1/users/:id`
Update user profile.

**Request:**
```json
{
  "first_name": "Jewel",
  "last_name": "Mia",
  "phone": "+8801712345678",
  "date_of_birth": "1995-06-15",
  "avatar_url": "https://example.com/avatar.jpg",
  "bio": "Software Engineer"
}
```

### DELETE `/api/v1/users/:id`
Delete user profile.

### GET `/api/v1/users`
List all user profiles with pagination.

**Query Params:** `?page=1&page_size=10`

### POST `/api/v1/users/:id/address`
Add address to user profile.

**Request:**
```json
{
  "street": "123 Main St",
  "city": "Dhaka",
  "state": "Dhaka Division",
  "zip_code": "1205",
  "country": "Bangladesh",
  "is_default": true
}
```

### GET `/api/v1/users/:id/addresses`
Get all addresses for a user.

---

## 3. Payment Service (`:8083`) 🔒

### POST `/api/v1/payments`
Create a payment.

**Request:**
```json
{
  "order_id": "uuid",
  "amount": 109.97,
  "currency": "USD",
  "payment_method_id": "uuid",
  "description": "Payment for order"
}
```

**Response (201):**
```json
{
  "data": {
    "id": "uuid",
    "order_id": "uuid",
    "user_id": "uuid",
    "amount": 109.97,
    "currency": "USD",
    "status": "completed",
    "payment_method_id": "uuid",
    "transaction_id": "txn_uuid",
    "description": "Payment for order",
    "created_at": "2026-06-21T10:00:00Z",
    "updated_at": "2026-06-21T10:00:00Z"
  }
}
```

### GET `/api/v1/payments/:id`
Get payment by ID.

### GET `/api/v1/payments/user/:userId`
Get all payments for a user.

### POST `/api/v1/payments/:id/refund`
Refund a completed payment. Changes status to `refunded`.

### POST `/api/v1/payment-methods`
Add a payment method.

**Request:**
```json
{
  "type": "card",
  "provider": "visa",
  "account_number": "4242424242424242",
  "is_default": true
}
```

**Response (201):**
```json
{
  "data": {
    "id": "uuid",
    "user_id": "uuid",
    "type": "card",
    "provider": "visa",
    "account_number": "4242",
    "is_default": true,
    "created_at": "2026-06-21T10:00:00Z",
    "updated_at": "2026-06-21T10:00:00Z"
  }
}
```

> Note: Only last 4 digits of account_number are stored.

### GET `/api/v1/payment-methods/user/:userId`
Get all payment methods for a user.

### DELETE `/api/v1/payment-methods/:id`
Delete a payment method.

---

## 4. Order Service (`:8084`) 🔒

### POST `/api/v1/orders`
Create order. If `payment_method_id` provided, calls Payment Service via **gRPC** automatically.

**Request:**
```json
{
  "currency": "USD",
  "payment_method_id": "uuid (optional)",
  "shipping_address_id": "uuid (optional)",
  "notes": "Please deliver before 5pm",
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
}
```

**Response (201):**
```json
{
  "message": "order created successfully",
  "data": {
    "id": "uuid",
    "user_id": "uuid",
    "total_amount": 109.97,
    "currency": "USD",
    "status": "confirmed",
    "payment_id": "uuid",
    "items": [
      {
        "id": "uuid",
        "product_name": "Golang Book",
        "quantity": 2,
        "unit_price": 29.99,
        "total_price": 59.98
      }
    ],
    "created_at": "2026-06-21T10:00:00Z"
  }
}
```

**Side Effects:**
- gRPC call to Payment Service (if payment_method_id provided)
- Publishes `order.created` event to RabbitMQ
- Notification Service sends order confirmation email

### GET `/api/v1/orders/:id`
Get order by ID.

### GET `/api/v1/orders/user/:userId`
Get all orders for a user. **Query Params:** `?page=1&limit=10`

### PUT `/api/v1/orders/:id/status`
Update order status.

**Request:**
```json
{
  "status": "shipped"
}
```

**Valid statuses:** `pending`, `confirmed`, `processing`, `shipped`, `delivered`, `cancelled`, `refunded`

**Status transition rules:**
- `pending` → `confirmed`, `cancelled`
- `confirmed` → `processing`, `cancelled`
- `processing` → `shipped`, `cancelled`
- `shipped` → `delivered`
- `delivered` → `refunded`

### PUT `/api/v1/orders/:id/cancel`
Cancel an order (if not already shipped/delivered).

### GET `/api/v1/orders/:id/items`
Get all items for an order.

---

## 5. Notification Service (`:8085`) 🔒

### POST `/api/v1/notifications/send`
Send a notification manually.

**Request:**
```json
{
  "user_id": "uuid",
  "channel": "email",
  "title": "Welcome!",
  "body": "Welcome to our platform.",
  "template_id": "uuid (optional)",
  "metadata": {
    "key": "value"
  }
}
```

**Channels:** `email`, `sms`, `push`

### GET `/api/v1/notifications/:id`
Get notification by ID.

### GET `/api/v1/notifications/user/:userId`
Get all notifications for a user. **Query Params:** `?page=1&page_size=20`

### PUT `/api/v1/notifications/:id/read`
Mark notification as read.

### POST `/api/v1/templates`
Create notification template with placeholders.

**Request:**
```json
{
  "name": "order-confirmation",
  "channel": "email",
  "subject": "Order {{.order_id}} Confirmed",
  "body": "Hi {{.name}}, your order has been confirmed. Total: {{.amount}}"
}
```

### GET `/api/v1/templates`
List all templates. **Query Params:** `?page=1&page_size=20`

### GET `/api/v1/templates/:id`
Get template by ID.

---

## Health Check (All Services)

### GET `/health`
```json
{
  "status": "healthy",
  "service": "auth-service"
}
```

---

## Common Error Format

```json
{
  "error": "error_code",
  "message": "Human readable description"
}
```

## Authentication Header

```
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```
