# OpenLake

An end-to-end data infrastructure project exploring event ingestion, distributed streaming, data processing, and analytical querying.

The goal is to build a production-oriented data platform from the ground up, focusing on the engineering concepts behind modern data infrastructure.

## Architecture

**Current implementation**

```text
HTTP Client
    |
    v
Go Ingestion API
    |
    v
PostgreSQL
```

**Target architecture**

```text
HTTP Client
    |
    v
Go Ingestion API
    |
    v
Kafka
    |
    v
Spark Processing
    |
    v
S3 / Parquet / Iceberg
    |
    v
Trino
```

## Tech Stack

| Technology           | Purpose                      |
| -------------------- | ---------------------------- |
| Go                   | Event ingestion service      |
| PostgreSQL           | Initial event persistence    |
| Kafka                | Distributed event streaming  |
| Apache Spark         | Distributed data processing  |
| Apache Parquet       | Columnar storage             |
| Apache Iceberg       | Data lake table format       |
| Amazon S3            | Object storage               |
| Trino                | Analytical SQL queries       |
| Terraform            | Infrastructure as code       |
| Kubernetes           | Container orchestration      |
| Prometheus / Grafana | Monitoring and observability |

## Getting Started

### Prerequisites

- Go
- PostgreSQL
- Git

### 1. Clone the repository

```bash
git clone https://github.com/YOUR_USERNAME/openlake.git
cd openlake
```

### 2. Configure the database

Create a PostgreSQL role and database:

```sql
CREATE ROLE openlake WITH LOGIN;
CREATE DATABASE openlake OWNER openlake;
```

Set a password for the role:

```sql
\password openlake
```

Create a `.env` file in the project root:

```env
DATABASE_URL=postgres://openlake:YOUR_PASSWORD@localhost:5432/openlake
```

### 3. Create the events table

```sql
CREATE TABLE events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_type TEXT NOT NULL,
    user_id TEXT NOT NULL,
    amount NUMERIC(12, 2) NOT NULL CHECK (amount >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### 4. Start the service

```bash
go mod download
go run ./cmd/ingestion
```

The API listens on `localhost:8080`.

## API

### Health Check

```http
GET /health
```

### Ingest Event

```http
POST /events
Content-Type: application/json
```

Example:

```json
{
	"event_type": "purchase",
	"user_id": "user_123",
	"amount": 49.99
}
```

Successful response: `202 Accepted`

## Development

Run tests:

```bash
go test ./...
```

Format code:

```bash
gofmt -w .
```

Build:

```bash
go build ./...
```

## Project Roadmap

- [x] Go HTTP ingestion API
- [x] Event validation
- [x] PostgreSQL integration and connection pooling
- [x] Handler unit tests
- [x] End-to-end ingestion test
- [ ] Kafka producer integration
- [ ] Kafka consumer
- [ ] Distributed event processing with Spark
- [ ] Parquet data storage
- [ ] Apache Iceberg tables
- [ ] Trino analytical queries
- [ ] AWS infrastructure with Terraform
- [ ] Kubernetes deployment
- [ ] Monitoring and observability
- [ ] Performance benchmarks and failure testing

---

**OpenLake** — Built as a hands-on exploration of modern data infrastructure and distributed systems.
