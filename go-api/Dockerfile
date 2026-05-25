FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go-api/go.mod ./
RUN go mod download

COPY go-api ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/docflow-api ./cmd/api

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /bin/docflow-api /usr/local/bin/docflow-api

EXPOSE 8080

CMD ["docflow-api"]

