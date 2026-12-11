FROM golang:1.27-alpine AS builder

WORKDIR /src

ENV GOWORK=off
ENV CGO_ENABLED=0
ENV GOOS=linux

COPY api/go.* ./api/
COPY pkg/go.* ./pkg/
COPY services/api-gateway/go.* ./services/api-gateway/

WORKDIR /src/services/api-gateway

RUN go mod download

COPY api/ /src/api/
COPY pkg/ /src/pkg/
COPY services/api-gateway/ ./

RUN go build -mod=readonly -trimpath -o /out/api-gateway ./cmd/server

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /out/api-gateway ./api-gateway

EXPOSE 8080

ENTRYPOINT ["./api-gateway"]
