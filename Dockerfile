FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go-learn.go .
RUN go build -o myapp go-learn.go

FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/myapp .
EXPOSE 8080
CMD ["./myapp"]
