# Go Users CRUD REST API

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![Gin Framework](https://img.shields.io/badge/Gin-Framework-000000?style=flat&logo=go)
![MongoDB](https://img.shields.io/badge/MongoDB-Database-47A248?style=flat&logo=mongodb)
![License](https://img.shields.io/badge/License-MIT-blue.svg)

A robust, production-ready RESTful API boilerplate demonstrating **Clean Architecture** principles in Go. This project implements a modular **Repository-Service-Controller** pattern to ensure separation of concerns, high testability, and maintainability.

## 🏗 Architecture Design

This project moves beyond simple "handler-func" implementations by adopting a layered architecture. This ensures business logic is decoupled from HTTP transport layers and database implementation details.

### The Data Flow

**Request** $\rightarrow$ **Router** $\rightarrow$ **Controller** (HTTP Layer) $\rightarrow$ **Service** (Business Logic) $\rightarrow$ **Repository** (Data Access) $\rightarrow$ **MongoDB**

### Key Design Patterns Used

- **Dependency Injection:** Dependencies are injected explicitly (e.g., Repository injected into Service), enabling easy mocking for unit tests.
- **Repository Pattern:** Abstracts the data layer, allowing the underlying database (MongoDB) to be swapped with minimal impact on business logic.
- **Service Layer:** Encapsulates business rules, ensuring the Controller only handles HTTP request/response parsing.
- **Context Management:** All database operations utilize `context.WithTimeout` to prevent hanging processes and ensure performance under load.

## 🚀 Tech Stack

- **Language:** [Go (Golang)](https://go.dev/)
- **Web Framework:** [Gin Gonic](https://github.com/gin-gonic/gin) - Chosen for high performance and minimalism.
- **Database:** [MongoDB](https://www.mongodb.com/)
- **Driver:** Official [mongo-driver](https://go.mongodb.org/mongo-driver)

## 🚀 Features

- **CRUD operations** for `User`:
  - Create a new user
  - Read all users or a single user
  - Update an existing user
  - Delete a user
- **Layered architecture**:
  - **Controller**: Handles HTTP requests and responses
  - **Service**: Business logic and validation
  - **Repository**: Database access (MongoDB)
- **Gin framework** for fast, lightweight routing
- **MongoDB driver** for native Go database operations
- **Environment-based configuration** using `.env`
- **JSON API responses** with proper HTTP status codes
- Proper **context handling** with timeouts for database operations
- **Dependency injection** for easy testing and maintainability

## 🗂 Project Structure

```text
go-crud/
├── controllers/       # HTTP request handlers
│   └── user.controller.go
├── services/          # Business logic
│   └── user.service.go
├── repositories/      # Database access logic
│   └── user.repository.go
├── models/            # Go structs / data models
│   └── user.model.go
├── config/            # Database connection and configuration
│   └── db.go
├── routes/            # Route definitions
│   └── routes.go
├── main.go            # Entry point
├── go.mod             # Module file
└── .env               # Environment variables (PORT, DB URI)
```

---

## ⚡ Installation

### 1️⃣ Clone the repository

````markdown
```bash
git clone https://github.com/yourusername/go-crud.git
cd go-crud
```
````

---

### 2️⃣ Install Go dependencies

````markdown
```bash
go mod tidy
```
````

---

### 3️⃣ Create environment variables

```markdown
Create a `.env` file in the project root with the following:
PORT=8080
MONGO_URI=mongodb://localhost:27017
DB_NAME=go_crud_db
```

### 4️⃣ Start MongoDB with Docker Compose

Make sure Docker is installed and running, then run:

```bash
docker-compose up -d
```

This will start MongoDB on port `27017` using the `user_db` container.

---

### 5️⃣ Start the Go server

````markdown
```bash
go build && go run main.go
```
````

---

### 6️⃣ Test API Endpoints

Use a tool like **Postman** or **curl**:

- Get all users:

```bash
curl http://localhost:8080/users
```

```bash

curl -X POST http://localhost:8080/users \
-H "Content-Type: application/json" \
-d '{"name":"John Doe","email":"john@example.com"}'
```

### 7️⃣ Stop Docker Compose

---

```bash
docker-compose down

```
# go-users-crud
