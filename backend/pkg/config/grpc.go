package config

import "github.com/lasagna67/mirea-match/backend/pkg/envfile"

type GRPCConfig struct {
	Host string
	Port string
}

func ReadGRPC(values envfile.Values, defaultPort string) (GRPCConfig, error) {
	host, port, err := readAddress(values, "GRPC", defaultPort)
	if err != nil {
		return GRPCConfig{}, err
	}
	return GRPCConfig{Host: host, Port: port}, nil
}
