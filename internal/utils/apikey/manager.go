package apikey

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"hajimi-go/internal/utils/logger"
)

type Manager struct {
	keys      []string
	keyStack  []string
	mutex     sync.RWMutex
	blacklist map[string]time.Time
	client    *http.Client
}

func NewManager(apiKeys []string, invalidKeys []string) *Manager {
	m := &Manager{
		keys:      make([]string, 0),
		keyStack:  make([]string, 0),
		blacklist: make(map[string]time.Time),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	// 验证并添加API密钥
	keyRegex := regexp.MustCompile(`AIzaSy[a-zA-Z0-9_-]{33}`)
	invalidSet := make(map[string]bool)
	for _, key := range invalidKeys {
		invalidSet[strings.TrimSpace(key)] = true
	}

	for _, key := range apiKeys {
		if keyRegex.MatchString(key) && !invalidSet[key] {
			m.keys = append(m.keys, strings.TrimSpace(key))
		}
	}

	m.resetKeyStack()
	return m
}

func (m *Manager) resetKeyStack() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// 创建密钥副本并随机排序
	m.keyStack = make([]string, len(m.keys))
	copy(m.keyStack, m.keys)

	// Fisher-Yates随机排序
	for i := len(m.keyStack) - 1; i > 0; i-- {
		j, _ := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		m.keyStack[i], m.keyStack[j.Int64()] = m.keyStack[j.Int64()], m.keyStack[i]
	}
}

func (m *Manager) GetAvailableKey() string {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// 清理过期的黑名单
	now := time.Now()
	for key, expiry := range m.blacklist {
		if now.After(expiry) {
			delete(m.blacklist, key)
		}
	}

	// 如果栈为空，重新生成
	if len(m.keyStack) == 0 {
		m.resetKeyStack()
	}

	// 从栈顶获取密钥
	for len(m.keyStack) > 0 {
		key := m.keyStack[len(m.keyStack)-1]
		m.keyStack = m.keyStack[:len(m.keyStack)-1]

		// 检查是否在黑名单中
		if _, isBlacklisted := m.blacklist[key]; !isBlacklisted {
			return key
		}
	}

	logger.Error("No available API keys")
	return ""
}

func (m *Manager) BlacklistKey(key string, duration time.Duration) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.blacklist[key] = time.Now().Add(duration)
	logger.WithFields(map[string]interface{}{
		"key":      key[:8] + "...",
		"duration": duration.String(),
	}).Warn("API key blacklisted")
}

func (m *Manager) TestAPIKey(ctx context.Context, key string) bool {
	// 构建测试请求
	testURL := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models?key=%s", key)

	req, err := http.NewRequestWithContext(ctx, "GET", testURL, nil)
	if err != nil {
		logger.WithFields(map[string]interface{}{
			"key":   key[:8] + "...",
			"error": err.Error(),
		}).Error("Failed to create test request")
		return false
	}

	resp, err := m.client.Do(req)
	if err != nil {
		logger.WithFields(map[string]interface{}{
			"key":   key[:8] + "...",
			"error": err.Error(),
		}).Error("API key test failed")
		return false
	}
	defer resp.Body.Close()

	isValid := resp.StatusCode == 200
	if isValid {
		logger.WithFields(map[string]interface{}{
			"key": key[:8] + "...",
		}).Info("API key is valid")
	} else {
		logger.WithFields(map[string]interface{}{
			"key":         key[:8] + "...",
			"status_code": resp.StatusCode,
		}).Warn("API key is invalid")
	}

	return isValid
}

func (m *Manager) ShowAllKeys() {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	logger.WithFields(map[string]interface{}{
		"count": len(m.keys),
	}).Info("Current available API keys")

	for i, key := range m.keys {
		logger.WithFields(map[string]interface{}{
			"index": i,
			"key":   key[:8] + "..." + key[len(key)-3:],
		}).Info("API Key")
	}
}

func (m *Manager) GetKeyCount() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return len(m.keys)
}
