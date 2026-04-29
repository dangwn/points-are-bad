FROM golang:1.26-alpine AS builder

RUN apk add --no-cache gcc musl-dev librdkafka-dev pkgconf

ARG API_PORT=9000

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 go build -tags musl -o main .

FROM alpine:latest

RUN apk add --no-cache librdkafka ca-certificates

WORKDIR /app
COPY --from=builder /app/main .

ARG API_PORT=9000
ENV API_PORT=${API_PORT}
EXPOSE ${API_PORT}

CMD ["./main"]
