FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/events ./services/events/cmd/server

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /out/events ./events

EXPOSE 50053

ENTRYPOINT ["./events"]
