FROM golang:1.27-alpine AS builder

WORKDIR /src

ENV GOWORK=off
ENV CGO_ENABLED=0
ENV GOOS=linux

COPY api/go.* ./api/
COPY pkg/go.* ./pkg/
COPY services/chat/go.* ./services/chat/

WORKDIR /src/services/chat

RUN go mod download

COPY api/ /src/api/
COPY pkg/ /src/pkg/
COPY services/chat/ ./

RUN go build -mod=readonly -trimpath -o /out/chat ./cmd/server

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /out/chat ./chat

EXPOSE 50051

ENTRYPOINT ["./chat"]
