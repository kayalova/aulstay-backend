# ---------- Builder ----------
FROM golang:1.25.1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o aulstay ./cmd/api

# ---------- Runtime ----------
FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/aulstay .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./aulstay"]