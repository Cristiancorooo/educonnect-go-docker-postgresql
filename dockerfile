# ETAPA 1 - BUILD

FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o educonnect-api main.go

# ETAPA 2 - PRODUCCION

FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/educonnect-api .

RUN adduser -D appuser

USER appuser

EXPOSE 8080

CMD ["./educonnect-api"]