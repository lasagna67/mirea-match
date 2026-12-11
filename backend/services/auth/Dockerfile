FROM golang:1.27-alpine AS builder

WORKDIR /src

ENV GOWORK=off
ENV CGO_ENABLED=0
ENV GOOS=linux

COPY api/go.* ./api/
COPY pkg/go.* ./pkg/
COPY services/auth/go.* ./services/auth/

WORKDIR /src/services/auth

RUN go mod download

COPY api/ /src/api/
COPY pkg/ /src/pkg/
COPY services/auth/ ./

RUN go build -mod=readonly -trimpath -o /out/auth ./cmd/server

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /out/auth ./auth

EXPOSE 50051

ENTRYPOINT ["./auth"]
