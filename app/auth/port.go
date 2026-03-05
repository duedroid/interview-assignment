package auth

import "context"

//go:generate mockgen -source=port.go -destination=mock/port_mock.go -package=mock

type IService interface {
	Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error)
}
