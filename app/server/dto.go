package server

import "time"

// App DTOs

type ListServersResponse struct {
	Servers []ListServersResponseData `json:"servers"`
}

type ListServersResponseData struct {
	ID              string    `json:"id"`
	InfraResourceID string    `json:"infra_resource_id"`
	SKU             string    `json:"sku"`
	PowerStatus     string    `json:"power_status"`
	CreatedAt       time.Time `json:"created_at"`
}

type CreateServerRequest struct {
	SKU string `json:"sku"`
}

type CreateServerResponse struct {
	Success bool   `json:"success"`
	ID      string `json:"id,omitempty"`
	Error   string `json:"error,omitempty"`
}

type ChangePowerStatusRequest struct {
	Action   string `json:"action" validate:"required"`
	ServerID string
}

type ChangePowerStatusResponse struct {
	Success bool   `json:"success"`
	State   string `json:"state,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Infra API DTOs

type InfraAPISKUListResponse struct {
	SKUs []InfraAPISKUListResponseData `json:"skus"`
}

type InfraAPISKUListResponseData struct {
	ID           string  `json:"id"`
	SKU          string  `json:"sku"`
	Type         string  `json:"type"`
	Name         string  `json:"name"`
	CPU          int     `json:"cpu"`
	RAM          int     `json:"ram"`
	Disk         int     `json:"disk"`
	PriceHourly  float64 `json:"price_hourly"`
	PriceMonthly float64 `json:"price_monthly"`
}

type InfraAPICreateResourceRequest struct {
	SKU string `json:"sku"`
}

type InfraAPICreateResourceResponse struct {
	ID        string `json:"id"`
	SKU       string `json:"sku"`
	Status    string `json:"status"`
	IP        string `json:"ip"`
	CreatedAt string `json:"created_at"`
}

type InfraAPIErrorResponse struct {
	Error string `json:"error"`
}

type InfraAPIChangePowerStatusRequest struct {
	Action string `json:"action"`
}

type InfraAPIChangePowerStatusResponse struct {
	Status string `json:"status"`
	State  string `json:"state"`
}
