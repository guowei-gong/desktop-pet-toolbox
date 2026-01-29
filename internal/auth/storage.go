package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Storage Token 存储
type Storage struct {
	filePath string
	key      []byte
}

// NewStorage 创建存储实例
func NewStorage(dataDir string) (*Storage, error) {
	// 确保目录存在
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}

	s := &Storage{
		filePath: filepath.Join(dataDir, "auth.dat"),
	}

	// 生成加密密钥（基于设备特征）
	s.key = s.deriveKey()

	return s, nil
}

// deriveKey 派生加密密钥
func (s *Storage) deriveKey() []byte {
	// 使用设备 ID 作为密钥种子
	deviceID := GetDeviceID()
	salt := "desktop-pet-toolbox-v1"

	// 使用 SHA256 派生 32 字节密钥
	data := deviceID + salt
	hash := sha256.Sum256([]byte(data))
	return hash[:]
}

// Save 保存 Token
func (s *Storage) Save(token *Token) error {
	// 序列化
	data, err := json.Marshal(token)
	if err != nil {
		return err
	}

	// 加密
	encrypted, err := s.encrypt(data)
	if err != nil {
		return err
	}

	// 写入文件
	return os.WriteFile(s.filePath, encrypted, 0600)
}

// Load 加载 Token
func (s *Storage) Load() (*Token, error) {
	// 读取文件
	encrypted, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // 文件不存在，返回 nil
		}
		return nil, err
	}

	// 解密
	data, err := s.decrypt(encrypted)
	if err != nil {
		return nil, err
	}

	// 反序列化
	var token Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, err
	}

	return &token, nil
}

// Clear 清除存储的 Token
func (s *Storage) Clear() error {
	if err := os.Remove(s.filePath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// encrypt 使用 AES-GCM 加密
func (s *Storage) encrypt(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// 生成随机 nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// 加密（nonce 前置）
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// decrypt 使用 AES-GCM 解密
func (s *Storage) decrypt(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("密文太短")
	}

	// 提取 nonce 和密文
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	// 解密
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}
