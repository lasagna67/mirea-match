FROM golang:1.27-alpine AS builder

WORKDIR /src

ENV GOWORK=off
ENV CGO_ENABLED=0
ENV GOOS=linux

COPY api/go.* ./api/
COPY pkg/go.* ./pkg/
COPY services/match/go.* ./services/match/

WORKDIR /src/services/match

RUN go mod download

COPY api/ /src/api/
COPY pkg/ /src/pkg/
COPY services/match/ ./

RUN go build -mod=readonly -trimpath -o /out/matcher ./cmd/server

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /out/matcher ./matcher

EXPOSE 50051

ENTRYPOINT ["./matcher"]
