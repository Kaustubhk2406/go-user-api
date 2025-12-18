# Project Reasoning & Architectural Decisions

This document outlines the approach and technical decisions made during the development of the Go User Management API.

## 1. Architectural Pattern: Clean Architecture
The project is organized into layers:
- **Handler**: Manages HTTP requests/responses using Fiber.
- **Service**: Contains the core business logic (specifically the dynamic age calculation).
- **Repository**: Handles data persistence using SQLC-generated code.
- **Models**: Defines data structures used across layers.

**Reason**: This separation ensures that business logic is decoupled from the web framework and database, making the code easier to test and maintain.

## 2. Dynamic Age Calculation
Instead of storing the age in the database, the API calculates it on-the-fly whenever a user is retrieved.
- **Decision**: Age is calculated by comparing the current date with the Date of Birth.
- **Logic**: It accounts for whether the birthday has already occurred in the current calendar year.

**Reasoning**: Storing age in a database leads to stale data. Calculating it dynamically ensures accuracy every time the API is called.

## 3. Database Layer: SQLC
I chose **SQLC** over a traditional ORM (like Gorm).
- **Reasoning**: SQLC generates type-safe Go code from raw SQL. This provides the performance of raw SQL with the safety of compile-time checks, avoiding the overhead and "magic" of an ORM.

## 4. Structured Logging: Uber-Zap
Logging is handled by the **Zap** library.
- **Reasoning**: High-performance, structured JSON logging is essential for production monitoring and debugging. It allows for better integration with log aggregation tools compared to standard `fmt.Println` or `log` packages.

## 5. Web Framework: GoFiber
- **Reasoning**: Fiber was chosen for its Express-like simplicity and extreme performance. It handles routing and middleware efficiently, which is ideal for a lightweight REST API.