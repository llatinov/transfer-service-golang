# Run

docker-compose up postgres
go mod tidy
export DATABASE_URL="postgres://postgres:password@localhost:5432/transferdb?sslmode=disable"
go run ./cmd/main.go

# Test the API

## Make transfer

curl -X POST http://localhost:8080/transfers \
 -H "Content-Type: application/json" \
 -d '{"from_account_id":1, "to_account_id":2, "amount":100}'

## Get transfers per account

curl http://localhost:8080/transfers/outgoing/1

# Run unit tests

go test ./...
