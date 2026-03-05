package server

import "time"

type PowerStatus string

const (
	PowerStatusOn  PowerStatus = "on"
	PowerStatusOff PowerStatus = "off"
)

type ServerEntity struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	InfraResourceID string    `json:"infra_resource_id"`
	SKU             string    `json:"sku"`
	PowerStatus     string    `json:"power_status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

var serverData = []ServerEntity{}
