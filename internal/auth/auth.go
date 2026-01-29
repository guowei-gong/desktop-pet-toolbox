package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"time"
)

// AuthState 认证状态
type AuthState int

const (
	AuthStateUnknown      AuthState = iota // 未知
	AuthStateNotActivated                  // 未激活
	AuthStateActivated                     // 已激活
	AuthStateExpired                       // 已过期
)

// Token 认证令牌
type Token struct {
	Value     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	UserName  string    `json:"user_name"`
}

// AuthManager 认证管理器
type AuthManager struct {
	storage *Storage
	token   *Token
}

// NewAuthManager 创建认证管理器
func NewAuthManager(dataDir string) (*AuthManager, error) {
	storage, err := NewStorage(dataDir)
	if err != nil {
		return nil, err
	}

	am := &AuthManager{
		storage: storage,
	}

	// 尝试加载已保存的 Token
	token, err := storage.Load()
	if err == nil && token != nil {
		am.token = token
	}

	return am, nil
}

// GetState 获取认证状态
func (am *AuthManager) GetState() AuthState {
	if am.token == nil {
		return AuthStateNotActivated
	}

	if time.Now().After(am.token.ExpiresAt) {
		return AuthStateExpired
	}

	return AuthStateActivated
}

// IsActivated 是否已激活
func (am *AuthManager) IsActivated() bool {
	return am.GetState() == AuthStateActivated
}

// GetToken 获取当前 Token
func (am *AuthManager) GetToken() *Token {
	return am.token
}

// Activate 激活应用
// MVP 阶段：模拟验证，后续替换为真实 API 调用
func (am *AuthManager) Activate(activationCode string) error {
	// 验证激活码格式
	if !isValidActivationCode(activationCode) {
		return fmt.Errorf("无效的激活码格式")
	}

	// MVP 阶段：模拟激活成功
	// 后续替换为 API 调用
	token := &Token{
		Value:     generateMockToken(activationCode),
		ExpiresAt: time.Now().AddDate(1, 0, 0), // 一年有效期
		UserName:  "测试用户",
	}

	// 保存 Token
	if err := am.storage.Save(token); err != nil {
		return fmt.Errorf("保存 Token 失败: %w", err)
	}

	am.token = token
	return nil
}

// Logout 退出登录
func (am *AuthManager) Logout() error {
	am.token = nil
	return am.storage.Clear()
}

// GetDeviceID 获取设备 ID
func GetDeviceID() string {
	// 基于机器特征生成设备 ID
	hostname, _ := os.Hostname()
	info := fmt.Sprintf("%s-%s-%s", hostname, runtime.GOOS, runtime.GOARCH)

	hash := sha256.Sum256([]byte(info))
	return hex.EncodeToString(hash[:16])
}

// isValidActivationCode 验证激活码格式 (XXXX-XXXX-XXXX-XXXX)
func isValidActivationCode(code string) bool {
	if len(code) != 19 {
		return false
	}

	for i, c := range code {
		if i == 4 || i == 9 || i == 14 {
			if c != '-' {
				return false
			}
		} else {
			if !((c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
				return false
			}
		}
	}
	return true
}

// generateMockToken 生成模拟 Token（MVP 阶段）
func generateMockToken(activationCode string) string {
	data := fmt.Sprintf("%s-%d", activationCode, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}
