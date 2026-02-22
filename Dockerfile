FROM golang:1.22-alpine

RUN apk add --no-cache gcc musl-dev sqlite-dev bash

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main ./cmd/server

EXPOSE 8080

CMD ["./main"]
