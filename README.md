# Automated Messaging Service

## Overview

A messaging service that sends messages automatically every 2 minutes via webhooks. Has auth, Redis for caching, and logs everything.

### What it does

- Sends 2 messages every 2 minutes automatically  
- Uses webhooks to deliver messages
- Redis for caching sent stuff
- API key auth (required)
- PostgreSQL for storage
- REST API with docs
- Health checks and logging


## Flow Diagram

### Message Processing Flow

```
    ┌─────────────────┐
    │   Start Auto    │
    │   Sender Timer  │
    │   (2 minutes)   │
    └─────────┬───────┘
              │
              ▼
    ┌─────────────────┐      ┌─────────────────┐
    │   Check Redis   │ YES  │   Query DB for  │
    │   Status = "on" │─────▶│   Unsent Msgs   │
    └─────────┬───────┘      │   (LIMIT 2)     │
              │ NO           └───────┬─────────┘
              ▼                      │
    ┌─────────────────┐              ▼
    │   Skip Cycle    │    ┌─────────────────┐
    │   Wait 2 mins   │    │   For Each      │
    └─────────────────┘    │   Message       │
                           └─────────┬───────┘
                                     │
                                     ▼
                           ┌─────────────────┐
                           │   Send HTTP     │
                           │   POST to       │
                           │   Webhook URL   │
                           └─────────┬───────┘
                                     │
                     ┌───────────────┼───────────────┐
                     │ SUCCESS       │               │ FAILURE
                     ▼               ▼               ▼
           ┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐
           │   Update DB:    │ │   Cache in      │ │   Log Error &   │
           │   is_sent=TRUE  │ │   Redis with    │ │   Continue      │
           │   updated_at    │ │   messageId     │ └─────────────────┘
           └─────────────────┘ └─────────────────┘
```

### API Request Flow

```
    ┌─────────────────┐
    │   HTTP Request  │
    └─────────┬───────┘
              │
              ▼
    ┌─────────────────┐      ┌─────────────────┐
    │   Auth Check    │ FAIL │   Return 401    │
    │   x-ins-auth-   │─────▶│   Unauthorized  │
    │   key Header    │      └─────────────────┘
    └─────────┬───────┘
              │ PASS
              ▼
    ┌─────────────────┐
    │   Route to      │
    │   Handler       │
    └─────────┬───────┘
              │
              ▼
    ┌─────────────────┐
    │   Business      │
    │   Logic         │
    └─────────┬───────┘
              │
              ▼
    ┌─────────────────┐
    │   Database/     │
    │   Redis Query   │
    └─────────┬───────┘
              │
              ▼
    ┌─────────────────┐
    │   JSON Response │
    └─────────────────┘
```

### Architecture

- **API**: Gin router + middleware
- **Services**: Business logic
- **Data layer**: Raw SQL queries (no ORM)  
- **Auth**: API key checking
- **Cache**: Redis for status + messages
- **DB**: PostgreSQL with indexes
- **Webhooks**: HTTP POST delivery

## Features

- Auto message processing (every 2 min)
- Webhook delivery 
- Message status tracking
- API key auth
- Redis caching
- Error handling
- Health checks
- Configurable via env vars
- Docker setup included

## Requirements

- Go 1.23.2+
- Docker + Docker Compose
- PostgreSQL 13+ (via Docker)
- Redis 6+ (via Docker)
- 2GB RAM min
- 10GB storage

## Quick Start

### 1. Clone the Repository
```bash
git clone <repository-url>
cd automated-messaging-service
```

### 2. Setup env
```bash
cp env.dev .env
# edit .env if needed
```

### 3. Start everything 
```bash
docker-compose up -d
docker-compose ps  # check status
```

### 4. Add test data
```bash
cd scripts
go run insert_dummy_data.go
```

### 5. Test it
```bash
curl http://localhost:8080/health
```

## API Documentation

### Authentication

All API endpoints require the `x-ins-auth-key` header:

```bash
curl -H "x-ins-auth-key: INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo" \
     http://localhost:8080/api/v1/auto-send/status
```

### Endpoints

#### Auto-Send Control

**Start Automatic Sending**
```bash
curl -X POST http://localhost:8080/api/v1/auto-send/start \
  -H "x-ins-auth-key: INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo"

# Response
{
  "message": "Automatic sending started"
}
```

**Stop Automatic Sending**
```bash
curl -X POST http://localhost:8080/api/v1/auto-send/stop \
  -H "x-ins-auth-key: INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo"

# Response
{
  "message": "Automatic sending stopped"
}
```

#### Message Management

**Get Sent Messages**
```bash
curl -X GET http://localhost:8080/api/v1/messages/sent \
  -H "x-ins-auth-key: INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo"

# Response
[
  {
    "message_id": "msg-001",
    "target_user": "+905551111111",
    "msg_template": "Welcome to our service!",
    "created_at": "2025-09-17T21:16:11.8108Z",
    "updated_at": "2025-09-17T21:17:43.33004Z",
    "is_sent": true
  }
]
```

#### Health Check

**Service Health**
```bash
curl http://localhost:8080/health

# Response
{
  "status": "healthy"
}
```

### Error Responses

**Authentication Error (401)**
```json
{
  "error": "x-ins-auth-key header is required"
}
```

**Invalid Auth Key (401)**
```json
{
  "error": "Invalid auth key"
}
```

## Environment Configuration

### `.env` File Structure

```bash
# Server Configuration
PORT=8080
ENVIRONMENT=development

# Authentication
AUTH_SECRET=INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo

# Webhook Configuration
WEBHOOK_URL=https://webhook.site/19bc4738-2a8a-4c9e-89b6-937fa17c14f5

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=messaging_service
DB_SSLMODE=disable

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

### Configuration Details

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `PORT` | HTTP server port | `8080` | No |
| `AUTH_SECRET` | API authentication key | See env file | Yes |
| `WEBHOOK_URL` | External webhook endpoint | See env file | Yes |
| `DB_HOST` | PostgreSQL hostname | `postgres` | No |
| `DB_PORT` | PostgreSQL port | `5432` | No |
| `REDIS_HOST` | Redis hostname | `localhost` | No |
| `REDIS_PORT` | Redis port | `6379` | No |

## Component Access URLs

### Development Environment

| Component | URL | Credentials | Description |
|-----------|-----|-------------|-------------|
| **API Server** | http://localhost:8080 | API Key Required | Main REST API |
| **Swagger UI** | http://localhost:8080/swagger/index.html | API Key Required | Interactive API Documentation |
| **Adminer** | http://localhost:8081 | postgres/postgres/messaging_service | Database Management Interface |
| **Health Check** | http://localhost:8080/health | None | Service Health Status |

### Database Access

**Direct PostgreSQL Connection**
```bash
# Via Docker
docker-compose exec postgres psql -U postgres -d messaging_service

# Via local client
psql -h localhost -p 5432 -U postgres -d messaging_service
```

**Redis Connection**
```bash
# Via Docker
docker-compose exec redis redis-cli

# Check auto-sending status
docker-compose exec redis redis-cli GET auto_sending_status
```

## Database Schema

### Messages Table

```sql
CREATE TABLE messages (
    message_id   VARCHAR(255) PRIMARY KEY,
    target_user  VARCHAR(255) NOT NULL,
    msg_template TEXT NOT NULL,
    created_at   TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at   TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    is_sent      BOOLEAN DEFAULT FALSE
);

-- Indexes for performance
CREATE INDEX idx_messages_target_user ON messages(target_user);
CREATE INDEX idx_messages_is_sent ON messages(is_sent);
CREATE INDEX idx_messages_created_at ON messages(created_at);
```

### Field Descriptions

| Field | Type | Description |
|-------|------|-------------|
| `message_id` | VARCHAR(255) | Unique message identifier (Primary Key) |
| `target_user` | VARCHAR(255) | Phone number or email address |
| `msg_template` | TEXT | Message content template |
| `created_at` | TIMESTAMP | Auto-generated creation time |
| `updated_at` | TIMESTAMP | Last modification time |
| `is_sent` | BOOLEAN | Delivery status flag |

## Development

### Local Development Setup

1. **Install Dependencies**
```bash
go mod download
```

2. **Run Without Docker**
```bash
# Start PostgreSQL and Redis
docker-compose up postgres redis -d

# Run the application
go run main.go
```

3. **Database Migrations**
```bash
# Tables are auto-created on startup
# Or manually create via:
docker-compose exec postgres psql -U postgres -d messaging_service < schema.sql
```

### Project Structure

```
automated-messaging-service/
├── config/              # Configuration management
│   └── config.go
├── data/               # Data access layer (Repository pattern)
│   └── message_repository.go
├── docs/               # Swagger documentation
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── handlers/           # HTTP request handlers
│   └── message_handler.go
├── middleware/         # HTTP middleware
│   └── auth.go
├── models/             # Data models
│   └── message.go
├── scripts/            # Utility scripts
│   └── insert_dummy_data.go
├── services/           # Business logic
│   └── message_service.go
├── static/             # Static assets
│   └── diagrams/       # Architecture diagrams
│       ├── architecture.svg
│       ├── message-flow.svg
│       ├── api-flow.svg
│       └── project-structure.svg
├── utils/              # Shared utilities
│   └── logger.go       # Centralized logging system
├── docker-compose.yml  # Container orchestration
├── Dockerfile         # Application container
├── go.mod             # Go modules
├── main.go            # Application entry point
└── README.md          # This file
```

### Testing

**Manual Testing**
```bash
# Check service health
curl http://localhost:8080/health

# Test authentication
curl -H "x-ins-auth-key: WRONG_KEY" http://localhost:8080/api/v1/messages/sent

# Test valid request
curl -H "x-ins-auth-key: INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo" \
     http://localhost:8080/api/v1/messages/sent
```

### Adding Test Data

**Via Script**
```bash
cd scripts
go run insert_dummy_data.go
```

**Manual SQL**
```sql
INSERT INTO messages (message_id, target_user, msg_template) 
VALUES ('test-001', '+905551111111', 'Hello, World!');
```

## Troubleshooting

**View Application Logs**
```bash
# All logs
docker-compose logs app

# Follow logs in real-time
docker-compose logs -f app

# Filter for specific operations
docker-compose logs app | grep "Sending message"
```

**Database Inspection**
```bash
# Connect to database
docker-compose exec postgres psql -U postgres -d messaging_service

# Check table contents
SELECT * FROM messages LIMIT 10;

# Check message counts
SELECT 
  COUNT(*) as total,
  COUNT(CASE WHEN is_sent THEN 1 END) as sent,
  COUNT(CASE WHEN NOT is_sent THEN 1 END) as pending
FROM messages;
```

**Redis Status Check**
```bash
# Check auto-send status
docker-compose exec redis redis-cli GET auto_sending_status

# List all cached messages
docker-compose exec redis redis-cli KEYS "sent_message:*"
```

### Performance Monitoring

**Database Performance**
```sql
-- Check slow queries
SELECT query, mean_time, calls 
FROM pg_stat_statements 
ORDER BY mean_time DESC 
LIMIT 10;

-- Index usage
SELECT indexrelname, idx_tup_read, idx_tup_fetch 
FROM pg_stat_user_indexes 
WHERE schemaname = 'public';
```

**Application Metrics**
- Monitor Docker container resources: `docker stats`
- Check application health: `curl http://localhost:8080/health`
- Review message processing rates in logs
