FROM golang:1.27-alpine AS builder

WORKDIR /src

ENV GOWORK=off
ENV CGO_ENABLED=0
ENV GOOS=linux

COPY api/go.* ./api/
COPY pkg/go.* ./pkg/
COPY services/event/go.* ./services/event/

WORKDIR /src/services/event

RUN go mod download

COPY api/ /src/api/
COPY pkg/ /src/pkg/
COPY services/event/ ./

RUN go build -mod=readonly -trimpath -o /out/events ./cmd/server

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /out/events ./events

EXPOSE 50051

ENTRYPOINT ["./events"]
