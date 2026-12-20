FROM golang:1.27-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o shortener ./cmd/shortener

FROM alpine:3.20

COPY --from=builder /app/shortener /usr/local/bin/shortener

EXPOSE 8080

RUN addgroup -S app && adduser -S app -G app
USER app

ENTRYPOINT ["/usr/local/bin/shortener"]
