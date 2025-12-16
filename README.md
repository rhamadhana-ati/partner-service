# Partner Service

The `partner-service` is a Go microservice designed to manage partner information. It follows a **Domain-Driven Design (DDD)** and **Clean Architecture** approach.

## 🏗️ Architecture

The project is structured as follows:

```text
partner-service/
├── cmd/
│   └── server/
│       └── main.go                  # Application entry point
├── internal/
│   ├── domain/
│   │   ├── entity/                  # Domain entities (Data definitions)
│   │   └── repository/              # Repository interfaces
│   ├── usecase/                     # Business logic (Services)
│   ├── infrastructure/
│   │   ├── config/                  # Configuration loader
│   │   └── persistence/             # MongoDB implementation
│   └── interface/
│       └── http/                    # HTTP Handlers (Echo)
├── .env                             # Environment configuration
└── README.md                        # Documentation
```

## 🚀 Getting Started

### Prerequisites

- Go 1.24+
- MongoDB

### Installation

1.  Clone the repository.
2.  Install dependencies:
    ```bash
    go mod tidy
    ```

### Configuration

Create a `.env` file with the following variables:

```env
APP_PORT=8080
MONGODB_DSN=mongodb://localhost:27017
MONGO_DB=partner_db
MONGO_USER=
MONGO_PASSWORD=
```

### Running the Service

```bash
go run cmd/server/main.go
```

## � API Documentation

Swagger UI is available at:
`http://localhost:8080/swagger/index.html`

## �📡 API Endpoints

### Create Partner

```bash
curl -X POST http://localhost:8080/partners \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Acme Corp",
    "email": "contact@acme.com",
    "phone": "+1234567890"
  }'
```

### List Partners

```bash
curl http://localhost:8080/partners
```

### Get Partner by ID

```bash
curl http://localhost:8080/partners/<id>
```

### Update Partner

```bash
curl -X PUT http://localhost:8080/partners/<id> \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Acme Corp Inc",
    "email": "contact@acme.com",
    "phone": "+1234567890",
    "status": "inactive"
  }'
```

### Delete Partner


## 🐳 Docker Deployment

### Build the Image

```bash
docker build -t partner-service .
```

### Run the Container

```bash
curl -X DELETE http://localhost:8080/partners/<id>
docker run -d -p 8080:8080 --name partner-service --env-file .env partner-service
```

### Build binary

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o partner-service ./cmd/server/main.go

# Kirim binary ke server
scp ./partner-service user@ip-server:/opt/partner-service/

# Kirim .env (jika ada perubahan config)
scp .env user@ip-server:/opt/partner-service/
```

