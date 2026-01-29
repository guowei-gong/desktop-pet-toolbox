package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client API 客户端
type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
}

// NewClient 创建 API 客户端
func NewClient(baseURL string, timeoutSeconds int) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: time.Duration(timeoutSeconds) * time.Second,
		},
	}
}

// SetToken 设置认证 Token
func (c *Client) SetToken(token string) {
	c.token = token
}

// ActivateRequest 激活请求
type ActivateRequest struct {
	ActivationCode string `json:"activation_code"`
	DeviceID       string `json:"device_id"`
}

// ActivateResponse 激活响应
type ActivateResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      struct {
		Name        string   `json:"name"`
		Permissions []string `json:"permissions"`
	} `json:"user"`
}

// Activate 激活应用
func (c *Client) Activate(ctx context.Context, code, deviceID string) (*ActivateResponse, error) {
	req := &ActivateRequest{
		ActivationCode: code,
		DeviceID:       deviceID,
	}

	var resp ActivateResponse
	if err := c.post(ctx, "/auth/activate", req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ConfigSyncRequest 配置同步请求
type ConfigSyncRequest struct {
	ServerID   string `json:"server_id"`
	ConfigType string `json:"config_type"`
	Action     string `json:"action"`
}

// ConfigSyncResponse 配置同步响应
type ConfigSyncResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	UpdatedAt string `json:"updated_at"`
}

// SyncConfig 同步配置
func (c *Client) SyncConfig(ctx context.Context, serverID, configType, action string) (*ConfigSyncResponse, error) {
	req := &ConfigSyncRequest{
		ServerID:   serverID,
		ConfigType: configType,
		Action:     action,
	}

	var resp ConfigSyncResponse
	if err := c.post(ctx, "/config/sync", req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// post 发送 POST 请求
func (c *Client) post(ctx context.Context, path string, body, result any) error {
	// 序列化请求体
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	// 创建请求
	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %w", err)
	}

	// 检查状态码
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("请求失败 (%d): %s", resp.StatusCode, string(respBody))
	}

	// 解析响应
	if result != nil {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("解析响应失败: %w", err)
		}
	}

	return nil
}

// get 发送 GET 请求
func (c *Client) get(ctx context.Context, path string, result any) error {
	// 创建请求
	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %w", err)
	}

	// 检查状态码
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("请求失败 (%d): %s", resp.StatusCode, string(respBody))
	}

	// 解析响应
	if result != nil {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("解析响应失败: %w", err)
		}
	}

	return nil
}
