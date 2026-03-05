package activitylog

import "time"

type ActivityLogEntity struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Action    string    `json:"action"`
	ServerID  string    `json:"server_id"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"created_at"`
}

var activityLogData = []ActivityLogEntity{}
