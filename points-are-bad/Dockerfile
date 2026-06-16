FROM golang:1.26-alpine AS builder

RUN apk add --no-cache gcc musl-dev librdkafka-dev pkgconf git

ARG API_PORT=9000

WORKDIR /app

COPY go.mod go.sum ./
COPY --from=sheep_src . /tmp/sheep
RUN go mod edit -replace=github.com/dangwn/sheep=/tmp/sheep && go mod download

COPY . .
RUN go mod edit -replace=github.com/dangwn/sheep=/tmp/sheep && CGO_ENABLED=1 go build -tags musl -o main .

FROM alpine:latest

RUN apk add --no-cache librdkafka ca-certificates

WORKDIR /app
COPY --from=builder /app/main .

ARG API_PORT=9000
ENV API_PORT=${API_PORT}
EXPOSE ${API_PORT}

CMD ["./main"]
