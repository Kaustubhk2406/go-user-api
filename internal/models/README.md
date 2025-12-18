# Go User Management API

A robust RESTful API built with **Go** for managing user profiles with an automated age calculation feature. This project follows a clean architecture pattern to ensure maintainability and high performance.

## 🚀 Key Features
- **Dynamic Age Calculation**: Automatically determines user age based on their Date of Birth and the current system time.
- **Structured Logging**: Implemented using **Uber-Zap** for high-performance, JSON-formatted logs.
- **Type-Safe Persistence**: Uses **SQLC** for compile-time safe SQL and **PostgreSQL** as the relational data store.
- **High-Performance Routing**: Built on the **GoFiber** web framework.

## 🛠 Tech Stack
- **Language**: Go 1.25+
- **Web Framework**: Fiber v2
- **Database**: PostgreSQL
- **SQL Generator**: SQLC
- **Logger**: Uber-Zap

## 📂 Project Structure
- `/cmd/server`: Application entry point and configuration.
- `/internal/handler`: HTTP request handling and routing.
- `/internal/service`: Core business logic and age calculation.
- `/internal/models`: Data structures and JSON definitions.
- `/db/migrations`: Database schema definitions.
- `/db/sqlc`: Generated type-safe database code.

## 🚦 Getting Started

1. **Clone the repository**:
   ```bash
   git clone [https://github.com/Kaustubhk2406/go-user-api.git](https://github.com/Kaustubhk2406/go-user-api.git)
   cd go-user-api