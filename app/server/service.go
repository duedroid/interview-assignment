package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/dewdroid/interview-assignment/app/activitylog"
	"github.com/google/uuid"
)

const (
	InfraAPICreateResourcePath    = "/v1/resources"
	InfraAPISKUListPath           = "/v1/skus"
	InfraAPIChangePowerStatusPath = "/v1/resources/%s/power"
)

var (
	mu sync.RWMutex
)

type Service struct {
	infraBaseURL    string
	infraTimeout    time.Duration
	infraMaxRetries int
	infraRetryDelay time.Duration
	activityLog     *activitylog.Service
}

func NewService(infraBaseURL string, infraTimeout time.Duration, infraMaxRetries int, infraRetryDelay time.Duration, activityLog *activitylog.Service) *Service {
	return &Service{
		infraBaseURL:    infraBaseURL,
		infraTimeout:    infraTimeout,
		infraMaxRetries: infraMaxRetries,
		infraRetryDelay: infraRetryDelay,
		activityLog:     activityLog,
	}
}

func (s *Service) ListServers(ctx context.Context, userID string) (*ListServersResponse, error) {
	mu.RLock()
	defer mu.RUnlock()

	servers := []ListServersResponseData{}
	for _, server := range serverData {
		if server.UserID == userID {
			servers = append(servers, ListServersResponseData{
				ID:              server.ID,
				InfraResourceID: server.InfraResourceID,
				SKU:             server.SKU,
				PowerStatus:     server.PowerStatus,
				CreatedAt:       server.CreatedAt,
			})
		}
	}

	return &ListServersResponse{
		Servers: servers,
	}, nil
}

func (s *Service) CreateServer(ctx context.Context, userID string, req *CreateServerRequest) (*CreateServerResponse, error) {
	isValidSKU, err := s.IsValidSKU(ctx, req.SKU)
	if err != nil {
		return nil, err
	}

	if !isValidSKU {
		return nil, ErrSKUNotFound
	}

	infraResp, err := s.CallInfraCreateResourceAPI(ctx, req.SKU)
	if err != nil {
		if errors.Is(err, ErrInfraUnavailable) || errors.Is(err, ErrInfraTimeout) {
			_ = s.activityLog.LogActivity(ctx, userID, "PROVISION_FAILED", "", fmt.Sprintf(`{"sku":"%s","error":"%v"}`, req.SKU, err))
		}
		return nil, err
	}

	powerStatus := PowerStatusOn
	if infraResp.Status != "running" {
		powerStatus = PowerStatusOff
	}

	now := time.Now()
	newServer := ServerEntity{
		ID:              uuid.NewString(),
		UserID:          userID,
		InfraResourceID: infraResp.ID,
		SKU:             infraResp.SKU,
		PowerStatus:     string(powerStatus),
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	mu.Lock()
	serverData = append(serverData, newServer)
	mu.Unlock()

	_ = s.activityLog.LogActivity(ctx, userID, "PROVISION", newServer.InfraResourceID, fmt.Sprintf(`{"sku":"%s"}`, newServer.SKU))

	return &CreateServerResponse{
		Success: true,
		ID:      newServer.InfraResourceID,
	}, nil
}

func (s *Service) ChangePowerStatus(ctx context.Context, userID string, req *ChangePowerStatusRequest) (*ChangePowerStatusResponse, error) {
	mu.Lock()
	defer mu.Unlock()

	var selectedServer *ServerEntity
	var selectedServerIndex int
	for i, server := range serverData {
		if server.InfraResourceID == req.ServerID {
			if server.UserID != userID {
				return nil, ErrUserNotOwnedServer
			}
			selectedServer = &server
			selectedServerIndex = i
			break
		}
	}

	if selectedServer == nil {
		return nil, ErrServerNotFound
	}

	_, err := s.CallInfraChangePowerStatusAPI(ctx, selectedServer.InfraResourceID, req.Action)
	if err != nil {
		if errors.Is(err, ErrInfraUnavailable) || errors.Is(err, ErrInfraTimeout) {
			_ = s.activityLog.LogActivity(ctx, userID, "POWER_CHANGE_FAILED", selectedServer.InfraResourceID, fmt.Sprintf(`{"state":"%s","error":"%v"}`, req.Action, err))
		}
		return nil, err
	}

	serverData[selectedServerIndex].PowerStatus = req.Action
	serverData[selectedServerIndex].UpdatedAt = time.Now()

	_ = s.activityLog.LogActivity(ctx, userID, "POWER_CHANGE", selectedServer.InfraResourceID, fmt.Sprintf(`{"state":"%s"}`, req.Action))

	return &ChangePowerStatusResponse{
		Success: true,
		State:   req.Action,
	}, nil
}

func (s *Service) IsValidSKU(ctx context.Context, reqSKU string) (bool, error) {
	infraResp, err := s.CallInfraSKUListAPI(ctx)
	if err != nil {
		return false, err
	}

	for _, sku := range infraResp.SKUs {
		if sku.SKU == reqSKU {
			return true, nil
		}
	}

	return false, nil
}

func callWithRetry[T any](ctx context.Context, infraMaxRetries int, infraRetryDelay time.Duration, fn func() (*T, error)) (*T, error) {
	var lastErr error

	for attempt := 0; attempt <= infraMaxRetries; attempt++ {
		if attempt > 0 {
			log.Printf("[retry] attempt %d/%d, waiting %v before retry", attempt, infraMaxRetries, infraRetryDelay)

			select {
			case <-ctx.Done():
				return nil, ErrInfraTimeout
			case <-time.After(infraRetryDelay):
			}
		}

		result, err := fn()
		if err == nil {
			return result, nil
		}

		lastErr = err
		log.Printf("[retry] attempt %d failed: %v", attempt, err)

		if errors.Is(err, ErrInfraClientError) {
			break
		}
	}

	if ctx.Err() != nil || errors.Is(lastErr, context.DeadlineExceeded) || os.IsTimeout(lastErr) {
		return nil, ErrInfraTimeout
	}

	if errors.Is(lastErr, ErrInfraClientError) {
		return nil, fmt.Errorf("%w: %v", ErrInfraClientError, lastErr)
	}

	return nil, fmt.Errorf("%w: %v", ErrInfraUnavailable, lastErr)
}

func (s *Service) CallInfraSKUListAPI(ctx context.Context) (*InfraAPISKUListResponse, error) {
	return callWithRetry(ctx, s.infraMaxRetries, s.infraRetryDelay, func() (*InfraAPISKUListResponse, error) {
		httpClient := &http.Client{
			Timeout: s.infraTimeout,
		}

		resp, err := httpClient.Get(s.infraBaseURL + InfraAPISKUListPath)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			var errResp InfraAPIErrorResponse
			if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
				return nil, err
			}

			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				return nil, fmt.Errorf("%w: %s", ErrInfraClientError, errResp.Error)
			}
			return nil, fmt.Errorf("%s", errResp.Error)
		}

		var infraResp InfraAPISKUListResponse
		if err := json.NewDecoder(resp.Body).Decode(&infraResp); err != nil {
			return nil, err
		}

		return &infraResp, nil
	})
}

func (s *Service) CallInfraCreateResourceAPI(ctx context.Context, sku string) (*InfraAPICreateResourceResponse, error) {
	return callWithRetry(ctx, s.infraMaxRetries, s.infraRetryDelay, func() (*InfraAPICreateResourceResponse, error) {
		httpClient := &http.Client{
			Timeout: s.infraTimeout,
		}

		reqBody, err := json.Marshal(InfraAPICreateResourceRequest{SKU: sku})
		if err != nil {
			return nil, err
		}

		resp, err := httpClient.Post(s.infraBaseURL+InfraAPICreateResourcePath, "application/json", bytes.NewBuffer(reqBody))
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			var errResp InfraAPIErrorResponse
			if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
				return nil, err
			}

			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				return nil, fmt.Errorf("%w: %s", ErrInfraClientError, errResp.Error)
			}
			return nil, fmt.Errorf("%s", errResp.Error)
		}

		var infraResp InfraAPICreateResourceResponse
		if err := json.NewDecoder(resp.Body).Decode(&infraResp); err != nil {
			return nil, err
		}

		return &infraResp, nil
	})
}

func (s *Service) CallInfraChangePowerStatusAPI(ctx context.Context, serverID string, action string) (*InfraAPIChangePowerStatusResponse, error) {
	return callWithRetry(ctx, s.infraMaxRetries, s.infraRetryDelay, func() (*InfraAPIChangePowerStatusResponse, error) {
		httpClient := &http.Client{
			Timeout: s.infraTimeout,
		}

		reqBody, err := json.Marshal(InfraAPIChangePowerStatusRequest{Action: action})
		if err != nil {
			return nil, err
		}

		url := s.infraBaseURL + fmt.Sprintf(InfraAPIChangePowerStatusPath, serverID)
		resp, err := httpClient.Post(url, "application/json", bytes.NewBuffer(reqBody))
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			var errResp InfraAPIErrorResponse
			if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
				return nil, err
			}

			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				return nil, fmt.Errorf("%w: %s", ErrInfraClientError, errResp.Error)
			}
			return nil, fmt.Errorf("%s", errResp.Error)
		}

		var infraResp InfraAPIChangePowerStatusResponse
		if err := json.NewDecoder(resp.Body).Decode(&infraResp); err != nil {
			return nil, err
		}

		return &infraResp, nil
	})
}
