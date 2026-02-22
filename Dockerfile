# Build stage
FROM golang:alpine AS builder
RUN apk add --no-cache gcc musl-dev sqlite-dev bash
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main ./cmd/server

# Final stage
FROM alpine:latest
RUN apk add --no-cache sqlite-libs ca-certificates bash
WORKDIR /app
COPY --from=builder /app/main .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# Ensure the database gets written to the correct persistent location if a volume is mounted
# But for simplicity, we let it reside in the container
EXPOSE 8080

CMD ["./main"]
