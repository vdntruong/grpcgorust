# 🚀 gRPC Go & Rust (grpcgorust)

A modern playground for exploring gRPC and Connect RPC in Go and Rust with secure TLS communication and reflection support.

---

## 🛠️ Tech Stack & Tools

*   **[Buf](https://buf.build/docs/cli/)** - A modern toolchain for protocol buffers.
*   **[Connect RPC](https://connectrpc.com/docs/go/)** - Simple, robust, and browser-compatible gRPC-compatible HTTP APIs.
*   **[Protoc](https://buf.build/docs/generate/#how-it-compares-to-protoc)** - Traditional Protobuf compiler context vs Buf CLI.

---

## 🏃 How to Run

You can run the client and server either in plaintext mode or secure TLS mode.

### 1. Plaintext (Without TLS)

#### **Raw Commands:**
*   **Start Server:**
    ```bash
    go run cmd/server/main.go
    ```
*   **Run Client:**
    ```bash
    go run cmd/client/main.go
    ```

#### **Makefile Shortcuts:**
```bash
make run   # Starts the plaintext server
make runc  # Runs the plaintext client
```

---

### 2. Secure (With TLS)

Before running in secure mode, make sure to generate local SSL/TLS certificates.

#### **Raw Commands:**
1.  **Enable TLS environment variable:**
    ```bash
    export ENABLE_TLS=true
    ```
2.  **Generate SSL certificates:**
    ```bash
    make genssl
    ```
3.  **Start Server:**
    ```bash
    go run cmd/server/main.go
    ```
4.  **Run Client:**
    ```bash
    go run cmd/client/main.go
    ```

#### **Makefile Shortcuts:**
```bash
make runs   # Starts the TLS server
make runcs  # Runs the TLS client
```

---

## 🔍 Debugging & Reflection

This server supports standard gRPC reflection, allowing runtime schema discovery.

### **gRPC Reflection**
Allows a gRPC server to describe its own services and methods to clients at runtime. Excellent for debugging and ad-hoc queries.

*   **[grpcurl](https://github.com/fullstorydev/grpcurl)** - A CLI tool for interacting with gRPC servers.
*   **[Evans](https://github.com/ktr0731/evans)** - A highly expressive, interactive universal gRPC client.

#### **Querying with `grpcurl`:**

*   **Without TLS:**
    ```bash
    grpcurl -plaintext localhost:8080 list
    ```
*   **With TLS:**
    ```bash
    grpcurl -insecure localhost:8083 list
    ```

### **Buf Curl**
Use Buf's curl utility to perform HTTP/2 requests with raw JSON payloads:
```bash
go tool buf curl --schema . --data '{"message":"hello"}' http://localhost:8080/greet.v1.GreetService/Greet
```

---

## 📚 References & Learning

*   **Connect RPC Go Errors & Details:** [connectrpc.com/docs/go/errors/#error-details](https://connectrpc.com/docs/go/errors/#error-details)
