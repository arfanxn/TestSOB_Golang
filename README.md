# Multi-Tenant Message Processing System

A high-performance, scalable multi-tenant message processing system built with Go, RabbitMQ, and PostgreSQL. This system provides isolated message processing environments for multiple tenants with configurable concurrency and comprehensive monitoring.

## Features

- **Multi-Tenant Architecture**: Isolated message processing for each tenant with dedicated database partitions and RabbitMQ queues
- **Scalable Concurrency**: Configurable worker pools per tenant with real-time concurrency updates
- **Message Queue Processing**: RabbitMQ-based message processing with dead letter queue support
- **Database Partitioning**: PostgreSQL table partitioning for efficient tenant data isolation
- **RESTful API**: Clean REST API for tenant management and message retrieval
- **Monitoring & Metrics**: Prometheus metrics integration for observability
- **Cursor-Based Pagination**: Efficient pagination for large message datasets
- **Docker Support**: Complete containerization with Docker Compose

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for development)

### Running with Docker Compose

1. Clone the repository:
```bash
git clone <repository-url>
cd sahabat-optimus-bersama-test
```

2. Start the services:
```bash
docker-compose up --build
```

The application will be available at `http://localhost:8000`

### API Endpoints

The API runs on port **8000** and does not require authentication.

#### Health Check
```bash
curl http://localhost:8000/healthz
```

#### Create a Tenant
```bash
curl -X POST http://localhost:8000/api/tenants \
  -H "Content-Type: application/json" \
  -d '{"id": "550e8400-e29b-41d4-a716-446655440000"}'
```

#### Delete a Tenant
```bash
curl -X DELETE http://localhost:8000/api/tenants/550e8400-e29b-41d4-a716-446655440000
```

#### Update Tenant Concurrency
```bash
curl -X PUT http://localhost:8000/api/tenants/550e8400-e29b-41d4-a716-446655440000/config/concurrency \
  -H "Content-Type: application/json" \
  -d '{"workers": 5}'
```

#### List Messages for a Tenant
```bash
curl "http://localhost:8000/api/messages?tenant_id=550e8400-e29b-41d4-a716-446655440000&limit=10"
```

### API Documentation

The system includes comprehensive Swagger/OpenAPI documentation. Once the application is running, you can:

1. Generate Swagger docs (if swag is installed):
```bash
swag init -g controllers/tenant_controller.go
```

2. Access the API documentation at your preferred Swagger UI endpoint.

## Architecture

### System Components

1. **API Layer**: Gin-based HTTP server handling REST endpoints
2. **Business Logic**: Service layer managing tenant operations and message processing
3. **Message Queue**: RabbitMQ handling asynchronous message processing
4. **Database**: PostgreSQL with table partitioning for tenant isolation
5. **Monitoring**: Prometheus metrics for system observability

### Data Flow

1. **Tenant Creation**: Creates database partition and RabbitMQ queue
2. **Message Processing**: Workers consume messages from tenant-specific queues
3. **Data Storage**: Messages stored in tenant-specific database partitions
4. **Monitoring**: Real-time metrics collection and monitoring

### Database Schema

The system uses PostgreSQL table partitioning:

```sql
-- Main messages table with partitioning
CREATE TABLE messages (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
) PARTITION BY HASH (tenant_id);

-- Tenant-specific partitions created dynamically
-- messages_tenant_<hash_value> for each tenant
```

### Message Queue Structure

Each tenant gets:
- **Primary Queue**: `tenant_<tenant_id>_queue`
- **Dead Letter Queue**: `tenant_<tenant_id>_queue_dlq`
- **Configurable Workers**: 1-512 concurrent workers per tenant

## Development

### Local Development Setup

1. **Install Dependencies**:
```bash
go mod download
```

2. **Set Environment Variables**:
```bash
export DATABASE_URL="postgres://user:password@localhost:5432/dbname?sslmode=disable"
export RABBITMQ_URL="amqp://user:password@localhost:5672/"
export HTTP_PORT="8000"
export DEFAULT_WORKERS="3"
```

3. **Run the Application**:
```bash
go run main.go
```

### Running Tests

#### Unit Tests
```bash
go test ./...
```

#### Integration Tests
```bash
go test -tags=integration ./tests/
```

The integration tests use dockertest to spin up temporary PostgreSQL and RabbitMQ containers.

### Environment Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `HTTP_PORT` | `8000` | HTTP server port |
| `DATABASE_URL` | - | PostgreSQL connection string |
| `RABBITMQ_URL` | - | RabbitMQ connection string |
| `DEFAULT_WORKERS` | `3` | Default worker count per tenant |

## Monitoring and Observability

### Prometheus Metrics

The system exposes the following metrics:

- `messages_processed_total`: Counter of processed messages by tenant and status
- Standard Go runtime metrics
- HTTP request metrics (if enabled)

### Logging

Structured logging with request IDs for traceability:
- Request/response logging
- Error logging with context
- Performance metrics

## Deployment

### Docker Deployment

The application is fully containerized with multi-stage builds:

```dockerfile
# Multi-stage build for optimized production image
FROM golang:1.21-alpine AS builder
# ... build stage

FROM alpine:3.18
# ... production stage with minimal footprint
```

### Production Considerations

1. **Database**: Use managed PostgreSQL with read replicas for scale
2. **Message Queue**: RabbitMQ cluster for high availability
3. **Load Balancing**: Multiple application instances behind a load balancer
4. **Monitoring**: Prometheus + Grafana for observability
5. **Security**: Add authentication and authorization as needed

## Performance Characteristics

- **Concurrent Processing**: Up to 512 workers per tenant
- **Message Throughput**: Scales with worker count and system resources
- **Database Performance**: Optimized with partitioning and indexing
- **Memory Usage**: Efficient memory management with connection pooling

## API Reference

### Tenant Management

#### POST /api/tenants
Creates a new tenant with dedicated resources.

**Request Body:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Responses:**
- `201`: Tenant created successfully
- `400`: Invalid request body
- `409`: Tenant already exists
- `500`: Internal server error

#### DELETE /api/tenants/{id}
Removes a tenant and cleans up all resources.

**Responses:**
- `204`: Tenant deleted successfully
- `404`: Tenant not found
- `500`: Internal server error

#### PUT /api/tenants/{id}/config/concurrency
Updates the worker count for a tenant.

**Request Body:**
```json
{
  "workers": 10
}
```

**Responses:**
- `204`: Concurrency updated successfully
- `400`: Invalid request body
- `404`: Tenant not found

### Message Retrieval

#### GET /api/messages
Retrieves paginated messages for a tenant.

**Query Parameters:**
- `tenant_id` (required): Tenant UUID
- `cursor` (optional): Pagination cursor
- `limit` (optional): Number of messages (1-200, default: 50)

**Response:**
```json
{
  "data": [
    {
      "id": "message-uuid",
      "payload": {...},
      "created_at": "2023-01-01T00:00:00Z"
    }
  ],
  "next_cursor": "encoded-cursor-for-next-page"
}
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes with tests
4. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For issues and questions:
- Create an issue in the repository
- Check existing documentation
- Review the API specifications in the code comments
