module github.com/lasagna67/mirea-match/backend/services/chat

go 1.27.1

require (
	github.com/lasagna67/mirea-match/backend/api v0.0.0
	github.com/lasagna67/mirea-match/backend/pkg v0.0.0
	github.com/twmb/franz-go v1.22.4
	golang.org/x/sync v0.23.0
)

require (
	github.com/gorilla/websocket v1.5.3 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.11.0 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/pierrec/lz4/v4 v4.1.34 // indirect
	github.com/twmb/franz-go/pkg/kmsg v1.15.2 // indirect
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.42.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260817212433-ac3dfec99bb1 // indirect
	google.golang.org/grpc v1.85.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace github.com/lasagna67/mirea-match/backend/api => ../../api

replace github.com/lasagna67/mirea-match/backend/pkg => ../../pkg
