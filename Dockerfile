# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /shorter-url cmd/server/main.go

FROM alpine:latest
COPY --from=builder /shorter-url /
EXPOSE 8080
CMD ["/shorter-url"]