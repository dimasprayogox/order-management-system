# Simple Order & Stock Management System

A full-stack Order and Stock Management web application built with **Go (Fiber v3)**, **PostgreSQL**, and **React (TypeScript + Vite)**. The system enables administrators to manage products, stock, and customer orders, while allowing customers to place orders with atomic stock deduction and cancel active orders with idempotent stock restoration.

---

## 1. Project Overview

### Objectives
- Provide a clean REST API and web interface for managing products, inventory, users, and customer orders.
- Guarantee stock integrity under concurrent order creation using database transactions and row-level locking (`SELECT ... FOR UPDATE`).
- Enforce atomic order creation (all-or-nothing validation; no partial stock deduction) and idempotent order cancellation (stock restored at most once).
- Enforce Role-Based Access Control (RBAC) on the backend for `ADMIN` and `CUSTOMER` roles.

### Problems Addressed
- **Overselling under concurrency**: Prevented by locking product rows in consistent ascending product ID order inside a PostgreSQL transaction before validating and deducting stock.
- **Partial inventory corruption**: Prevented by validating all requested items before committing any stock deduction.
- **Duplicate stock restoration**: Prevented by an atomic conditional status update (`COMPLETED` to `CANCELLED`) so repeated cancellation requests never restore stock twice.
- **Historical price drift**: Prevented by snapshotting `product_name` and `unit_price` on `order_items` at order creation time.

---

## 2. Key Features

- **Simulated User Selection & Identity Context**: Development-only user selection (`X-User-ID` header) validated directly against PostgreSQL.
- **Role-Based Access Control (RBAC)**: Reusable Fiber middlewares (`RequireAuth`, `RequireRole`, `RequireOrderOwnership`) enforcing `ADMIN` and `CUSTOMER` permissions at the API boundary.
- **Product Management**: List products with search and pagination, view product details, create products, and update product details/stock (`ADMIN` only).
- **Order Management**:
  - Multi-item order creation (`CUSTOMER` only) with server-side price and total calculation.
  - Order history with pagination, status filtering (`COMPLETED`, `CANCELLED`), and customer filtering (`ADMIN` only).
  - Order detail view with itemized unit price, quantity, and subtotal snapshots.
  - Order cancellation (`ADMIN` for any order; `CUSTOMER` for own orders only) with confirmation dialog in the UI.
- **Automatic Stock Management**:
  - Atomic stock deduction on order creation (`409 INSUFFICIENT_STOCK` on shortage).
  - Idempotent stock restoration on order cancellation.
- **Operational Guardrails**: Request rate limiting, CORS configuration, structured JSON error responses without leaking SQL/internal stack traces, and graceful server shutdown.

---

## 3. Technology Stack

| Category | Technology | Version / Details |
|---|---|---|
| **Backend** | Go | `1.27.5` |
| | Fiber | `v3.7.0` (`github.com/gofiber/fiber/v3`) |
| | GORM | `v1.31.2` (`gorm.io/gorm`) + `gorm.io/driver/postgres` `v1.6.3` |
| | Config | `github.com/joho/godotenv` `v1.5.1` |
| **Frontend** | React | `19.3.1` |
| | TypeScript | `~6.0.3` |
| | Vite | `8.4.0` |
| | Package Manager | Bun (`bun.lock`) / npm compatible |
| **Database** | PostgreSQL | `16-alpine` (via Docker) |
| **Infrastructure & DevOps** | Docker & Docker Compose | Multi-stage Dockerfiles (Go Alpine + Bun/Nginx Alpine) |
| | Web Server (Frontend) | Nginx `1.27-alpine` with SPA fallback |
| **Testing & Tooling** | Backend Testing | Go `testing`, `net/http/httptest`, PostgreSQL integration tests |
| | Frontend Linting | ESLint `10.15.0`, `typescript-eslint` `8.73.0` |
| | API Testing | Postman Collection (`postman/Order Managements System.postman_collection.json`) |

---

## 4. System Architecture

### Communication & Request Lifecycle
1. **Frontend (`React SPA`)** sends HTTP JSON requests to `${VITE_API_BASE_URL}` (`http://localhost:8080/api/v1`) and attaches the `X-User-ID` header for authenticated routes.
2. **Global Middlewares** (`backend/internal/middleware/mw.go`) handle panic recovery, request logging, CORS (`FRONTEND_ORIGIN`, `X-User-ID` allowed), and IP-based rate limiting.
3. **RBAC Middlewares** (`backend/internal/middleware/auth.go`) validate `X-User-ID` against PostgreSQL (`RequireAuth`), check role permissions (`RequireRole`), and verify order ownership (`RequireOrderOwnership`).
4. **Handlers -> Services -> Repositories**:
   - Handlers parse/validate HTTP payloads and extract the authenticated user from Fiber context (`middleware.CurrentUser(c)`).
   - Services enforce business rules and transactional boundaries.
   - Repositories execute parameterized SQL / GORM queries against PostgreSQL.

```mermaid
flowchart LR
    Browser["Browser (React SPA :5173)"] -->|"HTTP JSON + X-User-ID"| Nginx["Nginx / Vite (:5173)"]
    Browser -->|"REST API /api/v1"| Fiber["Go Fiber API (:8080)"]
    subgraph Backend ["Backend Container"]
        Fiber --> MW["Recovery, Logger, CORS, Limiter"]
        MW --> Auth["RBAC Middlewares (RequireAuth, RequireRole, RequireOrderOwnership)"]
        Auth --> Handler["Handlers"]
        Handler --> Service["Services (Transactions & Business Rules)"]
        Service --> Repo["GORM Repositories"]
    end
    Repo -->|"TCP :5432"| DB[("PostgreSQL 16 (:5432)")]
```

---

## 5. User Roles & Permissions

The system supports two roles stored in `users.role`: `ADMIN` and `CUSTOMER`.

- **Admin (`ADMIN`)**:
  - View all users (`GET /api/v1/users`).
  - View, create, and update products and stock.
  - View all orders (with optional `user_id` filter), view any order detail, and cancel any active order.
  - Cannot place customer orders (`POST /api/v1/orders` returns `403 Forbidden`).
- **Customer (`CUSTOMER`)**:
  - View product list and product details.
  - Create orders (bound strictly to the authenticated `X-User-ID`; `user_id` in the request body is ignored).
  - View only their own order history, view only their own order details, and cancel only their own active orders.
  - Cannot list users, create/update products, or view/cancel another customer's orders.

> **Security Note:** Frontend menu and button visibility adapts to the selected role, but **all permissions and ownership checks are enforced on the backend** by RBAC middleware and handlers. Hiding UI controls is never relied upon for authorization.

### Endpoint Permission Matrix

| Method | Endpoint | Public | Admin | Customer |
|---|---|---|---|---|
| `GET` | `/` | Allow | Allow | Allow |
| `GET` | `/api/health` | Allow | Allow | Allow |
| `GET` | `/api/v1/health` | Allow | Allow | Allow |
| `GET` | `/api/v1/users` | `401` | Allow | `403` |
| `GET` | `/api/v1/products` | `401` | Allow | Allow |
| `GET` | `/api/v1/products/:id` | `401` | Allow | Allow |
| `POST` | `/api/v1/products` | `401` | Allow | `403` |
| `PUT` | `/api/v1/products/:id` | `401` | Allow | `403` |
| `GET` | `/api/v1/orders` | `401` | Allow (all) | Own orders only |
| `POST` | `/api/v1/orders` | `401` | `403` | Allow |
| `GET` | `/api/v1/orders/:id` | `401` | Allow | Own order only (`403` if other) |
| `POST` | `/api/v1/orders/:id/cancel` | `401` | Allow | Own order only (`403` if other) |

---

## 6. Project Structure

```text
.
├── AGENTS.md
├── README.md
├── docker-compose.yml
├── backend/
│   ├── .dockerignore
│   ├── .env.example
│   ├── Dockerfile
│   ├── go.mod
│   ├── go.sum
│   ├── cmd/
│   │   ├── migrate/main.go          # Database migration CLI (up, down, status)
│   │   └── server/main.go           # HTTP server entrypoint & dependency wiring
│   ├── internal/
│   │   ├── config/                  # Environment loading and validation
│   │   ├── database/                # PostgreSQL connection & migration runner
│   │   ├── handler/                 # HTTP handlers (users, products, orders)
│   │   ├── middleware/              # CORS, logger, rate limiter, RBAC auth
│   │   ├── model/                   # GORM database models
│   │   ├── router/                  # Route registration & RBAC tests
│   │   └── service/                 # Business logic, transactions, repositories
│   ├── migrations/                  # Embedded SQL up/down migrations & seed data
│   └── pkg/response/                # Standard JSON success/paginated/error envelopes
├── docs/                            # PRD, Architecture, Database, API, Design, Testing docs
├── frontend/
│   ├── .dockerignore
│   ├── .env.example
│   ├── Dockerfile
│   ├── index.html
│   ├── nginx.conf
│   ├── package.json
│   └── src/
│       ├── App.tsx
│       ├── index.css
│       ├── components/              # AppShell, Modal, ConfirmDialog, FeedbackStates
│       ├── config/                  # Frontend env configuration
│       ├── features/                # auth, products, orders, users pages
│       ├── lib/api.ts               # Typed fetch client with X-User-ID header
│       ├── providers/               # Toast notification provider
│       ├── routes/                  # Client-side History API router
│       ├── types/                   # TypeScript API contracts
│       └── utils/                   # Currency, date, and stock status formatters
└── postman/
    └── Order Managements System.postman_collection.json
```

---

## 7. Prerequisites

- **Docker & Docker Compose** (recommended for running the full stack)
- For local non-Docker execution:
  - **Go** `1.27+` (matching `backend/go.mod`)
  - **PostgreSQL** `16+`
  - **Bun** (or Node.js + npm/bun) for the frontend
  - **Git**

---

## 8. Installation & Setup (Local Development)

### 1. Clone the Repository
```bash
git clone https://github.com/dimasprayogox/order-management-system.git
cd order-stock-managements-system
```

### 2. Configure Environment Variables
```bash
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```
Update `backend/.env` with your PostgreSQL credentials (see Section 9).

### 3. Start PostgreSQL
If using Docker for PostgreSQL only:
```bash
docker compose --env-file ./backend/.env up -d db
```

### 4. Run Migrations & Start the Backend
Migrations run automatically when the server starts, or you can run them explicitly via the migration CLI:
```bash
cd backend
go mod download
go run ./cmd/migrate up
go run ./cmd/server
```
The backend listens on `http://localhost:8080`.

### 5. Install Dependencies & Start the Frontend
```bash
cd frontend
bun install
bun run dev
```
The frontend runs on `http://localhost:5173`.

---

## 9. Environment Variables

### Backend (`backend/.env`)

| Variable | Required | Purpose | Example |
|---|---|---|---|
| `APP_ENV` | Yes | Application environment name | `development` |
| `APP_PORT` | Yes | HTTP port for the Fiber server (1-65535) | `8080` |
| `FRONTEND_ORIGIN` | Yes | Allowed CORS origin for the frontend | `http://localhost:5173` |
| `DATABASE_URL` | Conditional | Full PostgreSQL DSN (if set, `DB_*` host/port/user/name/sslmode are optional) | `postgres://user:pass@localhost:5432/order_management_system?sslmode=disable` |
| `DB_HOST` | Conditional | PostgreSQL host (required when `DATABASE_URL` is unset) | `localhost` |
| `DB_PORT` | Conditional | PostgreSQL port (required when `DATABASE_URL` is unset) | `5432` |
| `DB_USER` | Conditional | PostgreSQL username (required when `DATABASE_URL` is unset) | `postgres` |
| `DB_PASSWORD` | No | PostgreSQL password | `your_database_password` |
| `DB_NAME` | Conditional | PostgreSQL database name (required when `DATABASE_URL` is unset) | `order_management_system` |
| `DB_SSLMODE` | Conditional | PostgreSQL SSL mode (required when `DATABASE_URL` is unset) | `disable` |
| `DB_MAX_OPEN_CONNS` | No | Max open DB connections (default `25`) | `25` |
| `DB_MAX_IDLE_CONNS` | No | Max idle DB connections (default `10`) | `10` |
| `DB_CONN_MAX_LIFETIME` | No | Max connection lifetime duration (default `30m`) | `30m` |
| `RATE_LIMIT_MAX` | Yes | Max requests per IP within `RATE_LIMIT_WINDOW` | `100` |
| `RATE_LIMIT_WINDOW` | Yes | Rate limit window duration | `1m` |

### Frontend (`frontend/.env`)

| Variable | Required | Purpose | Example |
|---|---|---|---|
| `VITE_API_BASE_URL` | No | Base URL for backend API requests (defaults to `http://localhost:8080/api/v1`) | `http://localhost:8080/api/v1` |

> Never commit `.env` files or real database credentials. Both `.env` and `backend/.env` are excluded in `.gitignore`.

---

## 10. Docker Setup

`docker-compose.yml` defines the following services:

| Service | Container Name | Port(s) | Volume | Depends On | Purpose |
|---|---|---|---|---|---|
| `db` | `order_management_system_db` | `${DB_PORT}:5432` | `pgdata:/var/lib/postgresql/data` | - | PostgreSQL 16 database with healthcheck |
| `backend` | `order_management_system_backend` | `${APP_PORT}:${APP_PORT}` | - | `db` (`service_healthy`) | Go Fiber API server with `127.0.0.1` healthcheck |
| `frontend` | `order_management_system_frontend` | `5173:80` | - | `backend` (`service_healthy`) | Nginx serving the compiled React/Vite SPA |
| `backend-test` | - (profile `test`) | - | - | `db` (`service_healthy`) | Runs `go test -count=1 -v ./...` with `INTEGRATION_TEST=1` |

Because `docker-compose.yml` interpolates `${DB_USER}`, `${DB_PASSWORD}`, `${DB_NAME}`, `${DB_PORT}`, and `${APP_PORT}`, pass `--env-file ./backend/.env` (or ensure a root `.env` file provides those variables):

**Start all services (build images if needed)**
```bash
docker compose --env-file ./backend/.env up -d --build
```

**Start all services**
```bash
docker compose --env-file ./backend/.env up -d
```

**Check running containers**
```bash
docker compose --env-file ./backend/.env ps
```

**View application logs**
```bash
docker compose --env-file ./backend/.env logs -f
```

**Stop containers without removing them**
```bash
docker compose --env-file ./backend/.env stop
```

**Start existing containers**
```bash
docker compose --env-file ./backend/.env start
```

**Restart services**
```bash
docker compose --env-file ./backend/.env restart
```

**Stop and remove containers**
```bash
docker compose --env-file ./backend/.env down
```

> **Warning:** Running `docker compose down -v` removes the `pgdata` volume and **permanently deletes all PostgreSQL database data**.

---

## 11. Database Documentation

### Schema & Relationships
PostgreSQL stores four tables managed by embedded SQL migrations in `backend/migrations/`:

```mermaid
erDiagram
    users ||--o{ orders : places
    orders ||--|{ order_items : contains
    products ||--o{ order_items : referenced_by

    users {
        bigserial id PK
        varchar name
        varchar email UK
        varchar role "ADMIN | CUSTOMER"
        timestamptz created_at
        timestamptz updated_at
    }

    products {
        bigserial id PK
        varchar name
        text description
        bigint price "CHECK > 0"
        integer stock "CHECK >= 0"
        timestamptz created_at
        timestamptz updated_at
    }

    orders {
        bigserial id PK
        varchar order_number UK
        bigint user_id FK
        varchar status "COMPLETED | CANCELLED"
        bigint total_amount "CHECK >= 0"
        timestamptz created_at
        timestamptz updated_at
        timestamptz cancelled_at
    }

    order_items {
        bigserial id PK
        bigint order_id FK
        bigint product_id FK
        varchar product_name
        bigint unit_price "CHECK > 0"
        integer quantity "CHECK > 0"
        bigint subtotal "CHECK >= 0"
        timestamptz created_at
    }
```

### Migrations & Seed Data
Embedded migrations:
1. `000001_init_schema`: Creates `users`, `products`, `orders`, `order_items`, constraints, and indexes.
2. `000002_seed_data`: Seeds initial users (`admin@example.com`, `customer@example.com`) and 5 products (`Keyboard`, `Mouse`, `Monitor`, `USB Hub`, `Headset`).
3. `000003_add_user_role`: Adds `role` (`ADMIN`, `CUSTOMER`) to `users` and assigns roles to seeded users.
4. `000004_seed_customer2`: Seeds a second customer (`customer2`, `customer2@example.com`, `CUSTOMER`).

Run migration commands from `backend/`:
```bash
go run ./cmd/migrate status
go run ./cmd/migrate up
go run ./cmd/migrate down
```

### Inspecting Database Records (Docker)
```bash
docker exec -it order_management_system_db psql -U postgres -d order_management_system -c "SELECT id, name, email, role FROM users ORDER BY id;"
```

---

## 12. API Documentation

- **Base URL**: `http://localhost:8080/api/v1` (health endpoints also exist at `/` and `/api/health`).
- **Authentication Header (Development Only)**: Send `X-User-ID: <id>` on all `/api/v1/*` endpoints except `/api/v1/health`.
  > **Important:** `X-User-ID` is a development-only identity simulation mechanism and is **not secure for production**. Replace it with real authentication (such as signed JWTs or server-side sessions) before production deployment.

### Standard Response Envelopes

Success (single resource / action):
```json
{
  "data": {},
  "message": "Success"
}
```

Paginated list:
```json
{
  "data": [],
  "meta": {
    "page": 1,
    "limit": 10,
    "total": 1,
    "total_pages": 1
  }
}
```

Error:
```json
{
  "error": {
    "code": "INSUFFICIENT_STOCK",
    "message": "Insufficient stock for product: Keyboard",
    "details": {
      "product_id": 1,
      "available_stock": 2,
      "requested_quantity": 5
    }
  }
}
```

### Health Check
- `GET /`, `GET /api/health`, `GET /api/v1/health` — Public. Returns `200 OK` when API and DB are healthy, or `503 Service Unavailable` if DB ping fails.

### Users
- `GET /api/v1/users` — Auth: `X-User-ID` | Role: `ADMIN` (`403` for `CUSTOMER`).
  - Response `200 OK`:
    ```json
    {
      "data": [
        { "id": 1, "name": "admin", "email": "admin@example.com", "role": "ADMIN" },
        { "id": 2, "name": "customer", "email": "customer@example.com", "role": "CUSTOMER" }
      ]
    }
    ```

### Products
- `GET /api/v1/products` — Auth: `X-User-ID` | Role: `ADMIN`, `CUSTOMER`.
  - Query params: `page` (default `1`), `limit` (default `10`, max `100`), `search` (case-insensitive substring match on `name`).
  - Response `200 OK`: paginated list of products (`id`, `name`, `description`, `price`, `stock`, `created_at`, `updated_at`).
- `GET /api/v1/products/:id` — Auth: `X-User-ID` | Role: `ADMIN`, `CUSTOMER`.
  - Response `200 OK` or `404 Not Found` (`PRODUCT_NOT_FOUND`).
- `POST /api/v1/products` — Auth: `X-User-ID` | Role: `ADMIN` (`403` for `CUSTOMER`).
  - Body: `{"name": "Webcam", "description": "1080p webcam", "price": 350000, "stock": 10}`
  - Validation: `name` required, `price > 0`, `stock >= 0`.
  - Response: `201 Created` or `400 Bad Request`.
- `PUT /api/v1/products/:id` — Auth: `X-User-ID` | Role: `ADMIN` (`403` for `CUSTOMER`).
  - Body: `{"name": "Webcam Full HD", "description": "Updated", "price": 375000, "stock": 15}`
  - Response: `200 OK`, `400 Bad Request`, or `404 Not Found`.

### Orders
- `GET /api/v1/orders` — Auth: `X-User-ID` | Role: `ADMIN` (all orders; optional `user_id` filter) or `CUSTOMER` (own orders only; `user_id` query param is ignored).
  - Query params: `page`, `limit`, `status` (`COMPLETED` or `CANCELLED`), `user_id` (`ADMIN` only).
- `POST /api/v1/orders` — Auth: `X-User-ID` | Role: `CUSTOMER` (`403` for `ADMIN`).
  - Body: `{"items": [{"product_id": 1, "quantity": 2}]}` (`user_id` in body is ignored; owner is taken from `X-User-ID`).
  - Responses: `201 Created`, `400 Bad Request`, `404 Not Found` (`PRODUCT_NOT_FOUND`), `409 Conflict` (`INSUFFICIENT_STOCK`).
- `GET /api/v1/orders/:id` — Auth: `X-User-ID` | Role: `ADMIN` or order owner (`403` if another customer's order, `404` if not found).
- `POST /api/v1/orders/:id/cancel` — Auth: `X-User-ID` | Role: `ADMIN` or order owner (`403` if another customer's order, `404` if not found).
  - Restores stock atomically once. Repeated cancellation returns `200 OK` with `"Order is already cancelled"` without restoring stock again.

---

## 13. Postman Collection

- **File**: `postman/Order Managements System.postman_collection.json`
- **Import**: Open Postman -> **Import** -> select `postman/Order Managements System.postman_collection.json`.

### Collection Variables

| Variable | Initial Value | Description |
|---|---|---|
| `base_url` | `http://localhost:8080` | Base URL of the backend API. |
| `user_id` | `1` | User ID used for development authentication through the `X-User-ID` request header. |

### How to Configure Variables

1. Open Postman.
2. Select the `Order Managements System` collection.
3. Open the **Variables** tab.
4. Set the `base_url` variable to `http://localhost:8080`.
5. Set the `user_id` variable according to the user role being tested.
6. Save the collection changes.

### Available Test Users

| User ID | Email | Role |
|---|---|---|
| `1` | `admin@example.com` | ADMIN |
| `2` | `customer@example.com` | CUSTOMER |
| `3` | `customer2@example.com` | CUSTOMER |

### Switching User Roles

To test different permissions, simply update the `user_id` collection variable:

- `1`: Test as Admin.
- `2`: Test as Customer.
- `3`: Test as another Customer.

The collection automatically uses the selected `user_id` through the `X-User-ID` header, as all authenticated requests reference `{{base_url}}` and `{{user_id}}`.

### Recommended Testing Sequence
1. Run `Health Check -> API Health` (`200 OK`).
2. Set `user_id = 1` (`ADMIN`): run `Users -> All Users`, `Products -> CREATE Product`, and `Products -> UPDATE Product`.
3. Set `user_id = 2` (`CUSTOMER`): verify `Users -> All Users` and `Products -> CREATE Product` return `403`, then run `Orders -> CREATE Order` (`201`) and `Orders -> Orders By ID` (`200`).
4. Set `user_id = 3` (`CUSTOMER`): verify `Orders -> Orders By ID` and `Orders -> CANCEL Orders` on customer 2's order return `403`.
5. Set `user_id = 2`: run `Orders -> CANCEL Orders` (`200`), then run it a second time to verify idempotency.

---

## 14. Testing

### Backend Unit & RBAC Tests
```bash
cd backend
go test ./...
```
Covers config validation, migration collection, response helpers, user/product/order handlers and services, rate limiting, `RequireAuth` / `RequireRole` / `RequireOrderOwnership` middlewares, and the 13-scenario RBAC authorization matrix (`backend/internal/router/rbac_test.go`).

### Backend PostgreSQL Integration & Concurrency Tests
Requires a running PostgreSQL instance and `INTEGRATION_TEST=1` (tested in `backend/internal/service/order_integration_test.go`):
```bash
docker compose --env-file ./backend/.env --profile test run --rm backend-test
```
Or locally against PostgreSQL:
```bash
cd backend
INTEGRATION_TEST=1 go test -v ./internal/service -run TestOrderService
```

### Frontend Build & Lint
```bash
cd frontend
bun run build
bun run lint
```

---

## 15. Troubleshooting

- **Docker backend fails with `dependency failed to start: container order_management_system_backend is unhealthy`**:
  - Verify `backend/.env` exists and has valid DB credentials.
  - Check logs with `docker compose --env-file ./backend/.env logs backend`.
  - Ensure `docker-compose.yml` healthcheck uses `http://127.0.0.1:${APP_PORT}/api/health` (Alpine `wget` resolves `localhost` to IPv6 `::1` while Fiber binds IPv4 `0.0.0.0`).
- **Changes to `backend/.env` do not take effect in Docker**:
  - `docker compose restart` does not reload `env_file`. Recreate the container:
    ```bash
    docker compose --env-file ./backend/.env up -d --force-recreate backend
    ```
- **Port already in use (`5432`, `8080`, or `5173`)**:
  - Stop conflicting local PostgreSQL, Go, or Vite processes, or adjust `DB_PORT` / `APP_PORT` in `backend/.env`.
- **Database connection failure**:
  - When running backend locally (outside Docker), `DB_HOST` should be `localhost`. Inside Docker Compose, `docker-compose.yml` overrides `DB_HOST=db` and `DB_PORT=5432`.
- **Frontend cannot reach backend (CORS or network error)**:
  - Verify `FRONTEND_ORIGIN=http://localhost:5173` in `backend/.env` and `VITE_API_BASE_URL=http://localhost:8080/api/v1` in `frontend/.env`.
  - If you changed `VITE_API_BASE_URL` for Docker, rebuild the frontend image (`docker compose --env-file ./backend/.env up -d --build frontend`).

---

## 16. License

No `LICENSE` file is present in this repository. This project was created for technical test and evaluation purposes.
