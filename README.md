# Go Engineering & Backend Tasks Sandbox

A comprehensive developer playground demonstrating foundational concepts, core idioms, and backend engineering architectures built with Go (Golang). This repository showcases concurrent programming models, socket layers, database integrations, and authorization flows.

---

## 📂 Core Module Ecosystem

### 🌐 Advanced Network Layers
- **`TCP/` & `TCP-FileTransfer/`:** High-performance, concurrent raw socket servers designed to accept multi-client handshakes and process stream file transfers without framework abstraction layers.

### 🗄️ Relational Database Management
- **`go-sql-crud/`:** Standard lifecycle CRUD routines utilizing structured interfaces for scalable microservice patterns.
- **`raw-query/`:** Performance-optimized queries demonstrating direct data persistence tier bindings and custom connection profiling.

### 🔐 Authentication & Session Security
- **`Login-Module/` & `go-auth-app/`:** Secure access control loops featuring data validation constraints, token processing, and credential hash verification patterns.

### ⏱️ System Automation & State Logic
- **`go-scheduler-app/`:** Highly concurrent automation runtime engine processing time-sensitive routines using native channels.
- **`bank-app/` & `banking-app/`:** Structural application modeling designed to resolve real-world state mutations and validation boundaries securely.

---

## 🛠️ Getting Started & Local Exploration

### Prerequisites
- [Go](https://go.dev) (Version 1.22+ recommended)

### Testing a Specific Module
This repository is configured as an decoupled sandbox workspace. To execute or audit any specific structural module locally, navigate into its root directory:

```bash
# Example: Navigating into the concurrent TCP stream cluster
cd TCP

# Fetch localized module requirements
go mod tidy

# Bootstrap the package main module thread
go run main.go
```

---

## 🧩 Key Architecture Frameworks Demonstrated
1. **Goroutine Management:** Clean concurrency design utilizing strict wait groups (`sync.WaitGroup`) and mutex structures to prevent runtime data-race conditions.
2. **Standard Library Purity:** Heavy reliance on core primitives like `net`, `crypto`, `database/sql`, and `time` to maximize runtime performance bounds.
3. **Low-Overhead Input/Output:** Implementation of buffer readers (`bufio`) and stream copy channels for resource-friendly chunked transfers.
