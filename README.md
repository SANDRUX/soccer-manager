# Soccer Manager API

A RESTful fantasy football management API built with Go, PostgreSQL, and JWT authentication.

---

## Prerequisites

| Tool | Version |
|------|---------|
| Go | latest  |
| PostgreSQL | 13+     |
| `golang-migrate` CLI (optional) | latest  |

---

## Quick Start

### 1. Clone and install dependencies

```bash
git clone https://github.com/YOUR_USERNAME/soccer-manager.git
cd soccer-manager
go mod tidy
```

### 2. Create the database

```bash
psql -U postgres -c "CREATE DATABASE soccer_manager;"
```

### 3. Configure environment

```bash
cp .env.example .env
# Edit .env and set your DATABASE_URL, JWT_SECRET, SERVER_ADDR
```

### 4. Run the server

```bash
# From the project root (migrations/ must be in the current directory)
go run ./cmd/server
```

Migrations are applied automatically on startup.

---

## Project Structure

```
soccer-manager/
├── cmd/server/main.go          # Entry point — wires everything together
├── internal/
│   ├── config/                 # Reads .env / environment variables
│   ├── db/                     # Connection pool + migration runner
│   ├── httputil/               # WriteJSON / WriteSuccess / WriteError helpers
│   ├── i18n/                   # Translation map for "en" and "ka"
│   ├── middleware/
│   │   ├── auth.go             # JWT Bearer token validation
│   │   └── i18n.go             # Language detection (header / query param)
│   ├── model/                  # Plain structs mirroring DB tables
│   ├── repository/             # All SQL — no business logic
│   ├── service/                # Business logic — no HTTP concepts
│   └── handler/                # HTTP handlers — thin, call services
└── migrations/                 # SQL up/down files for golang-migrate
```

---

## API Reference

All protected endpoints require:
```
Authorization: Bearer <token>
```

Optionally add `?lang=ka` (or `Accept-Language: ka`) for Georgian responses.

### Auth

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/auth/signup` | ✗ | Register; creates team + 20 players |
| POST | `/api/auth/login`  | ✗ | Login; returns JWT |

### Team

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/api/teams/my` | ✓ | Get own team with players + total value |
| PUT | `/api/teams/my` | ✓ | Update team name / country |

### Players

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/api/players/{id}` | ✓ | Get any player |
| PUT | `/api/players/{id}` | ✓ | Edit player (owner only) |

### Transfers

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET  | `/api/transfers`         | ✓ | List all open transfer listings |
| POST | `/api/transfers`         | ✓ | List one of your players for sale |
| POST | `/api/transfers/{id}/buy`| ✓ | Buy a listed player |

---

## Sample curl Requests

```bash
BASE=http://localhost:8080

# Signup
curl -s -X POST $BASE/api/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"secret","team_name":"FC Alice","country":"England"}'

# Login
curl -s -X POST $BASE/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"secret"}'

# Get my team (replace TOKEN)
curl -s $BASE/api/teams/my \
  -H "Authorization: Bearer TOKEN"

# Update team
curl -s -X PUT $BASE/api/teams/my \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"FC Victory","country":"Spain"}'

# View transfer market
curl -s $BASE/api/transfers \
  -H "Authorization: Bearer TOKEN"

# List a player for transfer (replace PLAYER_ID)
curl -s -X POST $BASE/api/transfers \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"player_id":"PLAYER_ID","asking_price":1500000}'

# Buy a player (replace TRANSFER_ID)
curl -s -X POST $BASE/api/transfers/TRANSFER_ID/buy \
  -H "Authorization: Bearer TOKEN"

# Georgian language response
curl -s $BASE/api/teams/my \
  -H "Authorization: Bearer TOKEN" \
  -H "Accept-Language: ka"
```