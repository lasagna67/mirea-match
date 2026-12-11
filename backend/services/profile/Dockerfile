FROM golang:1.27-alpine AS builder

WORKDIR /src

ENV GOWORK=off
ENV CGO_ENABLED=0
ENV GOOS=linux

COPY api/go.* ./api/
COPY pkg/go.* ./pkg/
COPY services/profile/go.* ./services/profile/

WORKDIR /src/services/profile

RUN go mod download

COPY api/ /src/api/
COPY pkg/ /src/pkg/
COPY services/profile/ ./

RUN go build -mod=readonly -trimpath -o /out/profile ./cmd/server

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /out/profile ./profile

EXPOSE 50051

ENTRYPOINT ["./profile"]
