FROM golang:1.27-alpine AS builder

WORKDIR /src

ENV GOWORK=off
ENV CGO_ENABLED=0
ENV GOOS=linux

COPY api/go.* ./api/
COPY pkg/go.* ./pkg/
COPY services/moderation/go.* ./services/moderation/

WORKDIR /src/services/moderation

RUN go mod download

COPY api/ /src/api/
COPY pkg/ /src/pkg/
COPY services/moderation/ ./

RUN go build -mod=readonly -trimpath -o /out/moderation ./cmd/server

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /out/moderation ./moderation

EXPOSE 50051

ENTRYPOINT ["./moderation"]
