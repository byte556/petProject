FROM golang:1.24.1 AS builder
WORKDIR /app

COPY ../ .

WORKDIR /app/taskservice
RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o taskservice ./cmd/main.go

FROM alpine:latest
COPY --from=builder /app/taskservice/taskservice /taskservice
CMD ["/taskservice"]