# user-service

## 1) Reset PostgreSQL database (`mydb`) to empty

```bash
dropdb --if-exists mydb
createdb mydb
psql -d mydb -c "\\dt"
```

Expected result from `\dt`: no relations.

## 2) Configure environment

```bash
export POSTGRES_HOST=localhost
export POSTGRES_PORT=5432
export POSTGRES_USER=postgres
export POSTGRES_PASSWORD=postgres
export POSTGRES_DB=mydb
export POSTGRES_SSLMODE=disable
export API_KEY=secret
```

## 3) Run API

```bash
go run cmd/api/main.go
```

Server listens on `:8080`.

## 4) Endpoints

All endpoints require `X-API-KEY` except if you remove middleware in code.

- `GET /health`
- `GET /users`
- `GET /users/{id}`
- `POST /users`
- `PATCH /users/{id}` (or `PUT`)
- `DELETE /users/{id}`

## 5) Quick cURL

```bash
curl -s -H 'X-API-KEY: secret' localhost:8080/health
curl -s -H 'X-API-KEY: secret' localhost:8080/users
curl -s -X POST -H 'Content-Type: application/json' -H 'X-API-KEY: secret' \
  -d '{"name":"Alice","email":"alice@example.com","age":25,"role":"admin"}' \
  localhost:8080/users
curl -s -H 'X-API-KEY: secret' localhost:8080/users/1
curl -s -X PATCH -H 'Content-Type: application/json' -H 'X-API-KEY: secret' \
  -d '{"name":"Alice Updated","email":"alice.updated@example.com","age":26,"role":"member"}' \
  localhost:8080/users/1
curl -s -X DELETE -H 'X-API-KEY: secret' localhost:8080/users/1
```
