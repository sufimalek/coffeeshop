# ☕ CoffeeShop gRPC Service (Go)

A production-style **gRPC service written in Go** that simulates a CoffeeShop order system.
It demonstrates **unary RPCs**, **server-side streaming**, proper **Go project structure**, and **Postman gRPC usage**.

---

## 🚀 Features

* ✅ gRPC with Protocol Buffers
* ✅ Unary RPC (CreateOrder, GetOrder)
* ✅ Server-side Streaming RPC (ListOrders)
* ✅ Thread-safe in-memory store
* ✅ Clean Go layout (`cmd/`, `internal/`, `proto/`)
* ✅ Testable via **Postman (gRPC mode)**

---

## 📁 Project Structure

```
coffeeshop-grpc/
├── cmd/
│   └── server/
│       └── main.go        # gRPC server entrypoint
├── internal/
│   └── server/
│       ├── service.go     # gRPC service implementation
│       └── store.go       # In-memory order store
├── proto/
│   ├── coffee.proto      # gRPC contract
│   ├── coffee.pb.go
│   └── coffee_grpc.pb.go
├── client/
│   └── main.go            # Go gRPC client (optional)
├── go.mod
└── README.md
```

---

## 🧠 gRPC Service Definition

### CoffeeService

```proto
service CoffeeService {
  rpc CreateOrder(CreateOrderRequest) returns (OrderResponse);
  rpc GetOrder(GetOrderRequest) returns (OrderResponse);
  rpc ListOrders(Empty) returns (stream OrderResponse);
}
```

* **CreateOrder** → Unary
* **GetOrder** → Unary
* **ListOrders** → Server streaming

---

## ▶️ How to Run the Server

### 1️⃣ Install dependencies

```bash
go mod tidy
```

### 2️⃣ Start gRPC server

```bash
go run cmd/server/main.go
```

Expected output:

```
☕ CoffeeShop gRPC server running on :50051
```

---

## 🧪 How to Test Using Postman (gRPC)

![Image](https://assets.postman.com/postman-docs/v11/grpc-request-v11-1.jpg)

![Image](https://blog.postman.com/wp-content/uploads/2023/11/What-is-gRPC-1024x664.png)

![Image](https://assets.postman.com/postman-docs/v11/adding-import-paths-v11-1.jpg)

> Postman supports **native gRPC** — no REST, no gateway required.

---

### 🔹 Step 1: Create gRPC Request

1. Open **Postman**
2. Click **New**
3. Select **gRPC Request**

---

### 🔹 Step 2: Connect to Server

* Server address:

```
localhost:50051
```

Click **Connect**

---

### 🔹 Step 3: Import Proto File

1. Click **Import Proto**
2. Select:

```
proto/coffee.proto
```

Postman now understands:

* Services
* Methods
* Message schemas

---

## ☕ Sample Requests & Responses (Postman)

---

## 1️⃣ CreateOrder (Unary)

### Method

```
coffee.CoffeeService / CreateOrder
```

### Request (JSON)

```json
{
  "coffeeType": "Latte",
  "quantity": 2
}
```

### Response

```json
{
  "orderId": "9c4c8e7a-7a2f-4c4c-b0e0-1c9e2d4cbe12",
  "coffeeType": "Latte",
  "quantity": 2,
  "status": "CREATED"
}
```

✅ Single request → single response
✅ Unary RPC

---

## 2️⃣ GetOrder (Unary)

### Method

```
coffee.CoffeeService / GetOrder
```

### Request

```json
{
  "orderId": "9c4c8e7a-7a2f-4c4c-b0e0-1c9e2d4cbe12"
}
```

### Response

```json
{
  "orderId": "9c4c8e7a-7a2f-4c4c-b0e0-1c9e2d4cbe12",
  "coffeeType": "Latte",
  "quantity": 2,
  "status": "CREATED"
}
```

---

## 3️⃣ ListOrders (Server Streaming)

### Method

```
coffee.CoffeeService / ListOrders
```

### Request

```json
{}
```

### Streaming Responses (arrive one by one)

```json
{
  "orderId": "9c4c8e7a-7a2f-4c4c-b0e0-1c9e2d4cbe12",
  "coffeeType": "Latte",
  "quantity": 2,
  "status": "CREATED"
}
```

```json
{
  "orderId": "b18a2d91-7f44-4e3f-b3a0-0dfbcf45c112",
  "coffeeType": "Espresso",
  "quantity": 1,
  "status": "CREATED"
}
```

✅ Multiple responses
✅ Connection stays open
✅ **This confirms gRPC streaming**

---

## 🧠 How to Identify Streaming in Postman

You’ll notice:

* Responses arrive **incrementally**
* No single “final” response
* Postman keeps listening until server finishes

That behavior **cannot happen with unary RPC**.

---

## ❓ Why Postman REST Won’t Work

This ❌ will NOT work:

```
POST http://localhost:50051/orders
```

Because:

* gRPC ≠ REST
* Uses HTTP/2 + Protobuf
* Not JSON/HTTP

✔ Use **Postman gRPC mode**
✔ OR use **gRPC-Gateway** if REST is required

---

## 🧱 When to Use gRPC-Gateway (Optional)

Use gateway if you need:

* Browser clients
* REST APIs
* Mobile apps without gRPC support

Architecture:

```
Postman / Browser (REST)
        ↓
   gRPC-Gateway
        ↓
   Go gRPC Server
```

---

## 🎯 Summary

> This CoffeeShop service demonstrates unary and server-side streaming gRPC APIs in Go.
> It uses protobuf for contracts, Postman for validation, and follows standard Go project layout.

---

## 🚀 Possible Enhancements

* 🔐 JWT authentication (interceptors)
* 📊 Prometheus + OpenTelemetry
* 🌐 REST via gRPC-Gateway
* 🐳 Docker & docker-compose
* 🧪 gRPC unit & integration tests

