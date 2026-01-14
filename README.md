# Go Gin Kafka Backend

This is a robust backend service implemented in Go, featuring a REST API (Gin), gRPC server, and a worker pool for background job processing. It supports both in-memory and Kafka-backed job queues, persistent storage with PostgreSQL, and Prometheus metrics.

## Features

- **REST API**: Built with [Gin](https://github.com/gin-gonic/gin) for high performance.
- **gRPC API**: Protocol Buffers based gRPC service.
- **Job Queue**: Pluggable job queue architecture:
  - **In-Memory**: Simple channel-based queue for local development/lighter loads.
  - **Kafka**: Distributed event streaming platform for robust job processing.
- **Worker Pool**: Dynamic worker pool to process jobs efficiently.
- **Persistence**: PostgreSQL integration via GORM.
- **Telemetry**: Prometheus metrics.
- **Docker Support**: Containerized for easy deployment.

## Technology Stack

- **Language**: Go
- **Frameworks**: Gin (HTTP), gRPC
- **Database**: PostgreSQL
- **Message Broker**: Apache Kafka (with Zookeeper)
- **Monitoring**: Prometheus

## Prerequisites

- [Go](https://go.dev/) (1.23+)
- [Docker](https://www.docker.com/) & Docker Compose
- [PostgreSQL](https://www.postgresql.org/) (if running locally without Docker)
- [Kafka](https://kafka.apache.org/) (if running locally without Docker and using Kafka)

## Installation

### 1. Clone the repository

```bash
git clone <repository_url>
cd go-gin-kafka-backend
```

### 2. Environment Configuration

The application uses environment variables for configuration. You can configure them in a `.env` file or export them directly.

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | `localhost` | Database host |
| `DB_PORT` | `5434` | Database port |
| `DB_USER` | `postgres` | Database user |
| `DB_PASSWORD` | `postgres` | Database password |
| `DB_NAME` | `job_queue_db` | Database name |
| `KAFKA_BROKER` | `localhost:9092` | Kafka broker address |
| `KAFKA_TOPIC` | `job-queue` | Kafka topic for jobs |
| `USE_KAFKA` | `false` | Set to `true` to use Kafka, `false` for in-memory |
| `SERVER_PORT` | `8095` | HTTP Server port |
| `GRPC_PORT` | `50051` | gRPC Server port |

## Usage

### Running with Docker (Recommended)

The easiest way to run the application with all dependencies (Postgres, Kafka, Zookeeper) is using Docker Compose.

```bash
docker-compose up --build
```

This will start:
- **Zookeeper**: Port `2181`
- **Kafka**: Port `9092`
- **Postgres**: Port `5434`
- **App**: HTTP(`8095`), gRPC(`50051`)

To stop:
```bash
docker-compose down
```

### Useful Commands

**Connect to Postgres DB (Docker):**
```bash
docker exec -it postgres_db psql -U postgres -d job_queue_db
```

**Manage Kafka Topics (Docker):**
*List Topics:*
```bash
docker exec -it kafka kafka-topics --bootstrap-server localhost:9092 --list
```

*Create Topic:*
```bash
docker exec -it kafka kafka-topics --bootstrap-server localhost:9092 --create --topic job-queue --partitions 1 --replication-factor 1
```

### Running Locally

1. **Start Dependencies**: Ensure Postgres and Kafka (if enabled) are running.
2. **Build and Run**:
   ```bash
   go mod download
   go run cmd/server/main.go
   ```

   To run with Kafka enabled locally:
   ```bash
   go run cmd/server/main.go -kafka=true
   ```
   *Note: Ensure `KAFKA_BROKER` env var matches your local Kafka setup.*

## API Endpoints

### HTTP (REST)

#### 1. Submit a Job
Queues a new job for processing.

- **URL**: `POST /jobs`
- **Body**:
  ```json
  {
      "type": "email_notification",
      "payload": "{\"user_id\": 123, \"message\": \"Welcome!\"}"
  }
  ```
- **Response**: `201 Created` with job details.

#### 2. Get Job Status
Retrieve the status of a specific job.

- **URL**: `GET /jobs/:id`
- **Response**:
  ```json
  {
      "ID": 1,
      "Type": "email_notification",
      "Status": "completed",
      "Result": "success",
      "CreatedAt": "..."
  }
  ```

#### 3. Metrics
Prometheus metrics endpoint.

- **URL**: `GET /metrics`

### Role Management

#### 1. Create Role
Create a new role.

- **URL**: `POST /roles`
- **Body**:
  ```json
  {
      "role_name": "Editor",
      "role_description": "Content editor role",
      "is_active": true
  }
  ```
- **Response**: `201 Created` with role details.

#### 2. List All Roles
Retrieve all roles.

- **URL**: `GET /roles`
- **Response**:
  ```json
  [
      {
          "id": 1,
          "role_name": "Admin",
          "role_description": "Administrator role with full system access",
          "is_active": true,
          "created_at": "..."
      }
  ]
  ```

#### 3. Get Role by ID
Retrieve a specific role.

- **URL**: `GET /roles/:id`
- **Response**:
  ```json
  {
      "id": 1,
      "role_name": "Admin",
      "role_description": "Administrator role with full system access",
      "is_active": true,
      "created_at": "..."
  }
  ```

#### 4. Update Role
Update an existing role.

- **URL**: `PUT /roles/:id`
- **Body**:
  ```json
  {
      "role_name": "Editor",
      "role_description": "Updated editor role",
      "is_active": false
  }
  ```
- **Response**: `200 OK` with updated role details.

#### 5. Delete Role
Delete a role (soft delete).

- **URL**: `DELETE /roles/:id`
- **Response**: `200 OK` with success message.

### gRPC

The service also exposes a gRPC interface on port `50051`.
- **Service Definition**: `proto/service.proto`

**Regenerate gRPC Code:**
```bash
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/service.proto
```

**Example gRPC Calls:**

Using [grpcurl](https://github.com/fullstorydev/grpcurl):

*Submit a Job:*
```bash
grpcurl -plaintext -d '{
  "type": "email_notification",
  "payload": "{\"user_id\": 123, \"message\": \"Welcome!\"}"
}' localhost:50051 proto.JobService/SubmitJob
```

*Get Job Status:*
```bash
grpcurl -plaintext -d '{"id": 1}' localhost:50051 proto.JobService/GetJobStatus
```

*List Available Services:*
```bash
grpcurl -plaintext localhost:50051 list
```

## Project Structure

```
├── cmd
│   └── server          # Application entry point
├── internal
│   ├── config          # Configuration management
│   ├── db              # Database initialization
│   ├── http            # HTTP handlers and routes
│   ├── grpc            # gRPC server implementation
│   ├── queue           # Job Queue interface (Kafka/Memory)
│   ├── repository      # Data access layer
│   ├── service         # Business logic
│   ├── worker          # Worker pool implementation
│   └── ...
├── pkg                 # Public packages
├── proto               # Protocol Buffer definitions
├── Dockerfile          # Docker build instructions
├── docker-compose.yml  # Local development stack
└── README.md           # Project documentation
```
