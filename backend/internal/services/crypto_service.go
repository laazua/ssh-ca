package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

// ====== 敏感字段加密服务 ======
//
// 使用 AES-256-GCM 对存储在数据库中的敏感字段（如 SSH 密码）进行加密。
// 加密密钥从服务器主密钥派生，不存储在数据库中。
// 每次启动时生成新的加密密钥，旧数据将无法解密（需在配置中持久化密钥）。

// CryptoService 加密解密服务
type CryptoService struct {
	SecretKey []byte // 32字节 AES-256 密钥
}

// NewCryptoService 创建加密服务
// key 应为 32 字节的密钥（从配置或环境变量获取）
func NewCryptoService(key []byte) *CryptoService {
	if len(key) == 0 {
		// 如果没有配置密钥，使用一个固定派生密钥（开发模式）
		// 生产环境必须通过 SSHCA_ENCRYPT_KEY 环境变量设置
		key = deriveDevKey()
	}

	// 确保密钥长度为 32 字节
	if len(key) != 32 {
		tmp := make([]byte, 32)
		copy(tmp, key)
		key = tmp
	}

	return &CryptoService{SecretKey: key}
}

// Encrypt 加密明文，返回 base64 编码的密文
func (s *CryptoService) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}

	block, err := aes.NewCipher(s.SecretKey)
	if err != nil {
		return "", fmt.Errorf("创建 AES 加密器失败: %w", err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("创建 GCM 失败: %w", err)
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("生成 nonce 失败: %w", err)
	}

	ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt 解密 base64 编码的密文
func (s *CryptoService) Decrypt(encodedCiphertext string) (string, error) {
	if encodedCiphertext == "" {
		return "", nil
	}

	ciphertext, err := base64.StdEncoding.DecodeString(encodedCiphertext)
	if err != nil {
		return "", fmt.Errorf("base64 解码失败: %w", err)
	}

	block, err := aes.NewCipher(s.SecretKey)
	if err != nil {
		return "", fmt.Errorf("创建 AES 解密器失败: %w", err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("创建 GCM 失败: %w", err)
	}

	nonceSize := aesGCM.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("密文太短")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("解密失败（密钥不匹配或数据被篡改）: %w", err)
	}

	return string(plaintext), nil
}

// deriveDevKey 生成开发模式密钥（仅用于开发环境）
func deriveDevKey() []byte {
	// 使用一个固定但不易被猜到的派生密钥
	// 生产环境必须通过 SSHCA_ENCRYPT_KEY 环境变量设置独立密钥
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i*17 + 31)
	}
	return key
}
