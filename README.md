# TaskFlow Backend

---

## 1. Overview

**TaskFlow Backend** is a RESTful task management API that allows users to:

* Register and authenticate
* Create and manage projects
* Create, assign, and track tasks
* Filter, sort, and query tasks efficiently

### 🧱 Tech Stack

* **Language:** Go (Golang)
* **Router:** Chi
* **Database:** PostgreSQL
* **DB Driver:** pgx
* **Auth:** JWT (JSON Web Tokens)
* **Docs:** Swagger (swaggo)
* **Containerization:** Docker
* **Migrations:** golang-migrate

---

## 2. Architecture Decisions

### 🏗 Layered Architecture

The project follows a clean layered structure:

```
handler → service → repository → database
```

| Layer      | Responsibility            |
| ---------- | ------------------------- |
| Handler    | HTTP parsing + validation |
| Service    | Business logic            |
| Repository | DB queries                |
| Middleware | Auth, logging, recovery   |

---

### 🔐 Authentication Design

* JWT-based authentication
* Supports both:

  * `Authorization: Bearer <token>` (Swagger / API clients)
  * Cookie-based auth (browser-ready)

---

### 🧠 Key Design Choices

#### 1. **No ORM**

* Used raw SQL via pgx
* ✔ Better control
* ✔ No hidden abstractions
* ❌ More boilerplate

---

#### 2. **Pointer-based DTOs**

* Used `*string`, `*uuid.UUID` for optional fields
* Enables:

  * Partial updates (PATCH-like behavior)
  * Clear distinction between "not provided" vs "empty"

---

#### 3. **Validation in Handler Layer**

* Keeps service layer clean
* Avoids DB-level errors for user mistakes

---

#### 4. **Explicit Error Handling**

* No exceptions (Go style)
* Standardized response format:

```json
{
  "success": false,
  "message": "validation failed",
  "error": {
    "fields": {
      "title": "required"
    }
  }
}
```

---

### ⚖️ Tradeoffs

| Decision            | Tradeoff                         |
| ------------------- | -------------------------------- |
| Raw SQL             | More control vs more code        |
| No ORM              | Performance vs dev speed         |
| JWT only            | Simpler vs no session revocation |
| Minimal abstraction | Faster dev vs less reuse         |

---

### ❌ What’s intentionally left out

* Refresh tokens
* Role-based access control (RBAC)
* Background jobs / queues
* Full test coverage
* Rate limiting
* Caching layer

---

## 3. Running Locally

### 📦 Prerequisites

* Docker installed

---

### 🚀 Steps

```bash
git clone https://github.com/your-name/taskflow
cd taskflow

cp .env.example .env

docker compose up --build
```

---

### 🌐 Access

* API: http://localhost:8080
* Swagger UI: http://localhost:8080/swagger/index.html

---

## 4. Running Migrations

Migrations run automatically on container startup.

---

### 🔧 Manual Run (optional)

```bash
docker exec -it taskflow-backend migrate \
  -path /app/migrations \
  -database $DATABASE_URL up
```

---

## 5. Test Credentials

You can log in immediately using:

```
Email:    test@example.com
Password: password123
```

---

## 6. API Reference

### 🔐 Auth

#### Register

```http
POST /auth/register
```

```json
{
  "name": "John",
  "email": "john@example.com",
  "password": "password123"
}
```

---

#### Login

```http
POST /auth/login
```

```json
{
  "email": "test@example.com",
  "password": "password123"
}
```

---

### 📁 Projects

#### Create Project

```http
POST /projects
Authorization: Bearer <token>
```

---

#### Get Project

```http
GET /projects/{id}
```

---

### ✅ Tasks

#### Create Task

```http
POST /projects/{id}/tasks
```

```json
{
  "title": "Fix bug",
  "description": "Fix login issue",
  "priority": "high",
  "status": "todo",
  "due_date": "2026-04-20"
}
```

---

#### Get Tasks (with filters)

```http
GET /tasks?status=todo&assignee_id=<uuid>&sort_by=due_date
```

---

### 📘 Swagger Docs

```
http://localhost:8080/swagger/index.html
```

---

## 7. What I’d Do With More Time

### 🔧 Improvements

#### 1. Authentication

* Add refresh tokens
* Implement logout & token invalidation
* Add session tracking

---

#### 2. Authorization

* Role-based access (admin/user)
* Project-level permissions

---

#### 3. Validation Layer

* Centralized validation package
* Schema-based validation

---

#### 4. Observability

* Structured logging (zap/slog)
* Request tracing (OpenTelemetry)
* Error tracking (Sentry)

---

#### 5. Performance

* Add caching (Redis)
* Optimize queries
* Add pagination limits

---

#### 6. Testing

* Unit tests (service layer)
* Integration tests (DB)
* API contract tests

---

#### 7. Developer Experience

* Makefile for common commands
* Postman/Bruno collection
* Better seed data tooling

---

### 🧠 Reflection

This project prioritizes:

* clarity over abstraction
* correctness over shortcuts
* production-readiness over feature completeness

The architecture is intentionally simple but extensible.

---

## ✅ Summary

TaskFlow is a clean, extensible backend system designed with:

* Strong separation of concerns
* Safe input handling
* Explicit error management
* Real-world API patterns

---

🚀 Ready for extension into a full production system.
