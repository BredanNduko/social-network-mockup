# TODO(Steve): multi-stage build - compile Go binary, copy migrations + uploads, expose PORT
FROM golang:1.22-alpine AS builder
WORKDIR /app
# COPY go.mod go.sum ./
# RUN go mod download
# COPY . .
# RUN go build -o server .

FROM alpine:latest
WORKDIR /app
# COPY --from=builder /app/server .
# COPY --from=builder /app/pkg/db/migrations ./pkg/db/migrations
EXPOSE 8080
# CMD ["./server"]
