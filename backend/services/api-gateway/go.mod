module github.com/lasagna67/mirea-match/backend/services/api-gateway

go 1.27.1

require (
	github.com/gorilla/websocket v1.5.3
	github.com/lasagna67/mirea-match/backend/api v0.0.0
	github.com/lasagna67/mirea-match/backend/pkg v0.0.0
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260817212433-ac3dfec99bb1
	google.golang.org/grpc v1.85.0
	google.golang.org/protobuf v1.36.12
)

require (
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.42.0 // indirect
)

replace github.com/lasagna67/mirea-match/backend/api => ../../api

replace github.com/lasagna67/mirea-match/backend/pkg => ../../pkg
