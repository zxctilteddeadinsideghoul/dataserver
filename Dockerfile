FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o server .


FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/server .
COPY data.json .

EXPOSE 8080

CMD ["./server"]