# Course Management API (Learning Go)

A lightweight, concurrent Online Course Management API built with Go's standard library. This project serves as a hands-on journey to mastering Go (Golang) through practical implementation, focusing on clean architecture and performance.

## 🚀 Features & Learnings

* **RESTful API Design:** Built using the native `net/http` package to understand the core mechanics of HTTP handling in Go.
* **Layered Architecture:** Decoupled business logic from data storage using the **Repository Pattern**.
* **Interface-Driven Development:** Implemented the `CourseStore` interface, enabling easy switching between `InMemoryStore` (testing) and `SQLiteStore` (production).
* **Concurrency with Goroutines:** Handles background tasks, such as simulated email notifications, using **Channels** and **Goroutines** to prevent blocking the main request-response cycle.
* **Custom Middleware:** Designed and implemented reusable **Logging** and **Authentication** layers using higher-order functions.
* **Dependency Injection:** Injected store dependencies into handlers to promote testability and modularity.

## 📁 Project Structure

├── main.go             # Entry point, HTTP routes, and handlers
├── go.mod              # Module definition and dependencies
├── models/
│   └── course.go       # Struct definitions and Store interfaces
└── repository/
    ├── in_memory.go    # Volatile (RAM) storage implementation
    └── sqlite.go       # Persistent storage implementation using GORM

# 🛠 Prerequisites

    Go 1.20 or higher

    GORM library (installed via go get)

    SQLite driver

# 🏁 Getting Started

    Initialize the module (if not already done):
    Bash

    go mod init CourseManagement

    Install the necessary dependencies:
    Bash

    go get gorm.io/gorm
    go get gorm.io/driver/sqlite

    Run the application:
    Bash

    go run main.go

# 📡 API Endpoints
    Method	Endpoint	Description	Auth Required
    GET	/courses	List all available courses	No
    GET	/course-detail	Get single course (via ?id=)	No
    POST	/create-course	Create a new course	Yes (Admin Token)
# Example Request (Create Course)

    curl -X POST http://localhost:8080/create-course \
     -H "Content-Type: application/json" \
     -H "Authorization: admin_token" \
     -d '{"title": "Go Concurrency Mastery", "price": 49.99}'