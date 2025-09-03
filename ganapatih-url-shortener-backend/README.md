# Ganapatih URL Shortener – Backend (Go/Fiber + GORM + PostgreSQL)


Backend microservice for URL shortening with idempotent token generation and basic click analytics.


## Requirements
- Go 1.22+
- PostgreSQL 14+
- Git


## Setup
1. **Clone**
```bash
git clone <your-repo-url> ganapatih-url-shortener-backend
cd ganapatih-url-shortener-backend
```

2. **Create DB & Use**
```bash
-- In psql or your GUI
CREATE DATABASE shortener;
CREATE USER app WITH PASSWORD 'app';
GRANT ALL PRIVILEGES ON DATABASE shortener TO app;
```


3. **Run migrations**
```bash
psql "postgres://app:app@localhost:5432/shortener?sslmode=disable" -f migrations/0001_init.sql
```

4. **Configure env**
```bash
cp .env.example .env
# edit DATABASE_URL etc. if needed
```

5. **Install deps & run**
```bash
go mod tidy
go run ./cmd/server/main.go
```

