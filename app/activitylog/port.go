package activitylog

import "context"

//go:generate mockgen -source=port.go -destination=mock/port_mock.go -package=mock

type IService interface {
	ListLogs(ctx context.Context) ([]ActivityLogEntity, error)
}
