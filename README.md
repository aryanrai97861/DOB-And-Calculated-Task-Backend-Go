# Go User API

A RESTful API to manage users and calculate their age dynamically, built with Go Fiber, PostgreSQL, SQLC, and Zap.

## 📋 Prerequisites
- **Go** (v1.21 or higher) -> [Download](https://go.dev/dl/)
- **Docker & Docker Compose** -> [Download](https://docs.docker.com/get-docker/)

## 🚀 Setup & Run

### 1. Start Database
Start the PostgreSQL container using Docker Compose.
```bash
docker-compose up -d
```

### 2. Apply Migrations (Create Tables)
Once the database is running, create the `users` table:
```bash
docker exec -i postgres_db psql -U user -d userdb < db/migrations/001_init.sql
```

### 3. Install Dependencies
Download the required Go modules.
```bash
go mod tidy
```

### 4. Run the Server
Start the application.
```bash
go run cmd/server/main.go
```
The server will start on `http://localhost:3000`.

## 🧪 Verification & Usage

### Create User
```bash
curl -X POST http://localhost:3000/users \
     -H "Content-Type: application/json" \
     -d '{"name":"Alice","dob":"1990-05-10"}'
```

### Get User (Returns Age)
```bash
curl http://localhost:3000/users/1
```

### List Users (with Pagination)
```bash
curl "http://localhost:3000/users?page=1&limit=5"
```

### Update User
```bash
curl -X PUT http://localhost:3000/users/1 \
     -H "Content-Type: application/json" \
     -d '{"name":"Alice Updated","dob":"1990-05-10"}'
```

### Delete User
```bash
curl -X DELETE http://localhost:3000/users/1
```

## ✅ Running Tests
Run the unit tests to verify the age calculation logic:
```bash
go test ./...
```

## 🐳 Docker Deployment (Optional)
You can also run the entire application inside Docker:
```bash
# Build the image
docker build -t user-api .

# Run container (ensure DB is reachable via network or link)
docker run -p 3000:3000 --network gobackenddevelopment_default user-api
```
