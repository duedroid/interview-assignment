### Setup Steps

Prerequisites:

- Go 1.25+
- Infra Service running at `http://localhost:8081`

1. `go mod tidy`
2. `go run main.go` (default port 8080)

### Database Schema

#### 1. Table User

| Field           | Type      |
| :-------------- | :-------- |
| id              | String    |
| email           | String    |
| hashed_password | String    |
| created_at      | Timestamp |
| updated_at      | Timestamp |

#### 2. Table Server

| Field             | Type          |
| :---------------- | :------------ |
| id                | String        |
| user_id           | String        |
| infra_resource_id | String        |
| sku               | String        |
| power_status      | Enum (String) |
| created_at        | Timestamp     |
| updated_at        | Timestamp     |

#### 3. Table ActivityLogs

| Field      | Type      |
| :--------- | :-------- |
| id         | String    |
| user_id    | String    |
| action     | String    |
| server_id  | String    |
| details    | String    |
| created_at | Timestamp |

### API Documentation

#### Auth

- `POST /auth/login` - Login

#### Server

- `GET /servers` - List servers
- `POST /servers` - Create server
- `POST /servers/:server_id/power` - Change power status

#### Activity Logs

- `GET /logs` - List activity logs

### Resilience Design

Each HTTP request to the Infra API has a 5 seconds timeout. This ensures:

**Why 5 seconds?** Because the Infra API chaos sleep 6 seconds. It is test value, in production we should use 30 seconds or more.

All calls to the Infra API are wrapped by a retry logic with 1 second delay between attempts. Total 3 attempts (1 initial + 2 retries).

| Attempt | Delay Before Attempt |
| ------- | -------------------- |
| 1st     | 0s (immediate)       |
| 2nd     | 1s                   |
| 3rd     | 1s                   |

**Retry logic:**

- **Retry :** Network errors, 5xx server errors, Timeout error
- **No Retry :** 4xx client errors

**Error Classification on Server API**

| Error Type            | HTTP Status | When                              |
| --------------------- | ----------- | --------------------------------- |
| `ErrInfraTimeout`     | 504         | Request/context deadline exceeded |
| `ErrInfraUnavailable` | 503         | Infra API returns 5xx             |
| `ErrInfraClientError` | 400         | Infra API returns 4xx             |
