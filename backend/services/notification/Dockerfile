FROM golang:1.27-alpine AS builder

WORKDIR /src

ENV GOWORK=off
ENV CGO_ENABLED=0
ENV GOOS=linux

COPY api/go.* ./api/
COPY pkg/go.* ./pkg/
COPY services/notification/go.* ./services/notification/

WORKDIR /src/services/notification

RUN go mod download

COPY api/ /src/api/
COPY pkg/ /src/pkg/
COPY services/notification/ ./

RUN go build -mod=readonly -trimpath -o /out/notifications ./cmd/server

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /out/notifications ./notifications

EXPOSE 50051

ENTRYPOINT ["./notifications"]
