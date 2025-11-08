FROM golang:1.21 AS builder
WORKDIR /app
COPY . .
RUN go mod init customer && go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o customer ./src/cmd/main

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/customer .
COPY env_sample .env
EXPOSE 8080
CMD ["./customer"]