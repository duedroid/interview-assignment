package activitylog

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	mu sync.RWMutex
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) LogActivity(ctx context.Context, userID, action, serverID, details string) error {
	mu.Lock()
	defer mu.Unlock()

	activityLogData = append(activityLogData, ActivityLogEntity{
		ID:        uuid.NewString(),
		UserID:    userID,
		Action:    action,
		ServerID:  serverID,
		Details:   details,
		CreatedAt: time.Now(),
	})

	return nil
}

func (s *Service) ListLogs(ctx context.Context) ([]ActivityLogEntity, error) {
	mu.RLock()
	defer mu.RUnlock()

	logs := make([]ActivityLogEntity, len(activityLogData))
	copy(logs, activityLogData)
	return logs, nil
}
