FROM golang:1.24.1 AS builder
WORKDIR /app

COPY ../ .

WORKDIR /app/APIServer
RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o apiserver ./cmd/main.go

FROM alpine:latest
COPY --from=builder /app/APIServer/apiserver /apiserver
CMD ["/apiserver"]