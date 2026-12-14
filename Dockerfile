# Build stage
FROM golang:1.27.5-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /natter ./cmd/natter

# Runtime stage
FROM alpine:3.22

RUN apk add --no-cache iptables ca-certificates

COPY --from=builder /natter /usr/local/bin/go-natter

ENTRYPOINT ["/usr/local/bin/go-natter"]
