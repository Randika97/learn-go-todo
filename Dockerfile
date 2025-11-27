## Multi-stage Dockerfile
FROM golang:1.20-bullseye AS builder
WORKDIR /src

# cache dependencies
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build with cgo enabled for sqlite3
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -ldflags='-s -w' -o /app/app

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /app/app .
COPY --from=builder /src/migrations ./migrations

# mountable path for the sqlite database
VOLUME ["/data"]
ENV DB_PATH=/data/todos.db
EXPOSE 8080
CMD ["/app/app"]
