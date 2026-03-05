package server

import "context"

//go:generate mockgen -source=port.go -destination=mock/port_mock.go -package=mock

type IService interface {
	ListServers(ctx context.Context, userID string) (*ListServersResponse, error)
	CreateServer(ctx context.Context, userID string, req *CreateServerRequest) (*CreateServerResponse, error)
	ChangePowerStatus(ctx context.Context, userID string, req *ChangePowerStatusRequest) (*ChangePowerStatusResponse, error)
}
