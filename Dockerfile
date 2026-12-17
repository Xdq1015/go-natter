# Build stage
FROM golang:1.27.5-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /natter .

# Runtime stage
FROM alpine:3.25.1

RUN apk add --no-cache curl iptables ca-certificates

COPY --from=builder /natter /usr/local/bin/go-natter

ENTRYPOINT ["/usr/local/bin/go-natter"]
