FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/profile ./services/profile/cmd/server

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /out/profile ./profile

EXPOSE 50051

ENTRYPOINT ["./profile"]
