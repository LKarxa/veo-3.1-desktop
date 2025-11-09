package services

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"veo-3.1-desktop/models"
)

// APIKeyManager API 密钥管理器
type APIKeyManager struct {
	store         *models.APIKeyStore
	storePath     string
	mu            sync.RWMutex
	currentKeyIdx int // 当前使用的密钥索引（用于轮询）
}

var (
	keyManagerInstance *APIKeyManager
	keyManagerOnce     sync.Once
)

// GetAPIKeyManager 获取 API 密钥管理器单例
func GetAPIKeyManager() *APIKeyManager {
	keyManagerOnce.Do(func() {
		homeDir, _ := os.UserHomeDir()
		configDir := filepath.Join(homeDir, ".veo-desktop")
		os.MkdirAll(configDir, 0755)

		storePath := filepath.Join(configDir, "api_keys.json")

		keyManagerInstance = &APIKeyManager{
			storePath:     storePath,
			currentKeyIdx: 0,
			store: &models.APIKeyStore{
				Keys:   make(map[string]*models.APIKeyConfig),
				Groups: make(map[string]*models.APIKeyGroup),
			},
		}

		// 尝试加载配置
		if err := keyManagerInstance.Load(); err != nil {
			log.Printf("加载 API 密钥配置失败: %v，使用空配置", err)
			// 保持空配置，不返回错误
		} else {
			log.Printf("已加载 %d 个 API 密钥，%d 个组", len(keyManagerInstance.store.Keys), len(keyManagerInstance.store.Groups))
		}
	})
	return keyManagerInstance
}

// Load 从文件加载配置
func (m *APIKeyManager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, err := os.ReadFile(m.storePath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("配置文件不存在")
		}
		return err
	}

	var store models.APIKeyStore
	if err := json.Unmarshal(data, &store); err != nil {
		return err
	}

	m.store = &store
	log.Printf("已加载 %d 个 API 密钥，%d 个组", len(store.Keys), len(store.Groups))

	return nil
}

// Save 保存配置到文件
func (m *APIKeyManager) Save() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store == nil {
		return fmt.Errorf("store 未初始化")
	}

	m.store.UpdatedAt = time.Now()

	data, err := json.MarshalIndent(m.store, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(m.storePath, data, 0600)
}

// AddKey 添加 API 密钥
func (m *APIKeyManager) AddKey(key, name, groupID, proxyURL string) (*models.APIKeyConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store == nil {
		m.store = &models.APIKeyStore{
			Keys:   make(map[string]*models.APIKeyConfig),
			Groups: make(map[string]*models.APIKeyGroup),
		}
	}

	id := fmt.Sprintf("key_%d", time.Now().UnixNano())

	config := &models.APIKeyConfig{
		ID:         id,
		Key:        key,
		Name:       name,
		GroupID:    groupID,
		ProxyURL:   proxyURL,
		Enabled:    true,
		LastUsed:   time.Time{},
		UsageCount: 0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	m.store.Keys[id] = config

	// 如果指定了组，将密钥添加到组中
	if groupID != "" {
		if group, exists := m.store.Groups[groupID]; exists {
			group.Keys = append(group.Keys, id)
			group.UpdatedAt = time.Now()
		}
	}

	log.Printf("已添加 API 密钥: %s (组: %s)", name, groupID)

	return config, m.save()
}

// RemoveKey 移除 API 密钥
func (m *APIKeyManager) RemoveKey(keyID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store == nil {
		return fmt.Errorf("store 未初始化")
	}

	config, exists := m.store.Keys[keyID]
	if !exists {
		return fmt.Errorf("密钥不存在: %s", keyID)
	}

	// 从组中移除
	if config.GroupID != "" {
		if group, exists := m.store.Groups[config.GroupID]; exists {
			keys := make([]string, 0)
			for _, id := range group.Keys {
				if id != keyID {
					keys = append(keys, id)
				}
			}
			group.Keys = keys
			group.UpdatedAt = time.Now()
		}
	}

	delete(m.store.Keys, keyID)
	log.Printf("已移除 API 密钥: %s", keyID)

	return m.save()
}

// UpdateKey 更新 API 密钥
func (m *APIKeyManager) UpdateKey(keyID string, updates map[string]interface{}) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store == nil {
		return fmt.Errorf("store 未初始化")
	}

	config, exists := m.store.Keys[keyID]
	if !exists {
		return fmt.Errorf("密钥不存在: %s", keyID)
	}

	// 更新字段
	if name, ok := updates["name"].(string); ok {
		config.Name = name
	}
	if proxyURL, ok := updates["proxyUrl"].(string); ok {
		config.ProxyURL = proxyURL
	}
	if enabled, ok := updates["enabled"].(bool); ok {
		config.Enabled = enabled
	}

	config.UpdatedAt = time.Now()

	return m.save()
}

// AddGroup 添加密钥组
func (m *APIKeyManager) AddGroup(name, proxyURL, description string) (*models.APIKeyGroup, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store == nil {
		m.store = &models.APIKeyStore{
			Keys:   make(map[string]*models.APIKeyConfig),
			Groups: make(map[string]*models.APIKeyGroup),
		}
	}

	id := fmt.Sprintf("group_%d", time.Now().UnixNano())

	group := &models.APIKeyGroup{
		ID:          id,
		Name:        name,
		ProxyURL:    proxyURL,
		Description: description,
		Keys:        make([]string, 0),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	m.store.Groups[id] = group
	log.Printf("已添加密钥组: %s", name)

	return group, m.save()
}

// RemoveGroup 移除密钥组
func (m *APIKeyManager) RemoveGroup(groupID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store == nil {
		return fmt.Errorf("store 未初始化")
	}

	group, exists := m.store.Groups[groupID]
	if !exists {
		return fmt.Errorf("组不存在: %s", groupID)
	}

	// 将组内的密钥移到未分组
	for _, keyID := range group.Keys {
		if config, exists := m.store.Keys[keyID]; exists {
			config.GroupID = ""
			config.UpdatedAt = time.Now()
		}
	}

	delete(m.store.Groups, groupID)
	log.Printf("已移除密钥组: %s", groupID)

	return m.save()
}

// SetActiveGroup 设置活跃组
func (m *APIKeyManager) SetActiveGroup(groupID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store == nil {
		return fmt.Errorf("store 未初始化")
	}

	if groupID != "" {
		if _, exists := m.store.Groups[groupID]; !exists {
			return fmt.Errorf("组不存在: %s", groupID)
		}
	}

	m.store.ActiveGroupID = groupID
	m.currentKeyIdx = 0 // 重置轮询索引
	log.Printf("已设置活跃组: %s", groupID)

	return m.save()
}

// GetNextKey 获取下一个可用的 API 密钥（轮询）
func (m *APIKeyManager) GetNextKey() (*models.APIKeyConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store == nil || len(m.store.Keys) == 0 {
		return nil, fmt.Errorf("没有可用的 API 密钥")
	}

	// 获取当前活跃组的密钥列表
	var availableKeys []*models.APIKeyConfig

	if m.store.ActiveGroupID != "" {
		// 使用指定组的密钥
		if group, exists := m.store.Groups[m.store.ActiveGroupID]; exists {
			for _, keyID := range group.Keys {
				if config, exists := m.store.Keys[keyID]; exists && config.Enabled {
					availableKeys = append(availableKeys, config)
				}
			}
		}
	} else {
		// 使用所有启用的密钥
		for _, config := range m.store.Keys {
			if config.Enabled {
				availableKeys = append(availableKeys, config)
			}
		}
	}

	if len(availableKeys) == 0 {
		return nil, fmt.Errorf("没有可用的启用密钥")
	}

	// 轮询选择密钥
	key := availableKeys[m.currentKeyIdx%len(availableKeys)]
	m.currentKeyIdx++

	// 更新使用信息
	key.LastUsed = time.Now()
	key.UsageCount++

	// 异步保存，避免阻塞
	go m.Save()

	return key, nil
}

// DisableKey 禁用指定的密钥（当遇到 429 错误时自动调用）
func (m *APIKeyManager) DisableKey(keyID string, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store == nil {
		return fmt.Errorf("store 未初始化")
	}

	config, exists := m.store.Keys[keyID]
	if !exists {
		return fmt.Errorf("密钥不存在: %s", keyID)
	}

	config.Enabled = false
	config.UpdatedAt = time.Now()

	log.Printf("⚠️ 密钥已自动禁用: %s - 原因: %s", config.Name, reason)

	return m.save()
}

// DisableKeyByValue 根据密钥值禁用密钥（当遇到 429 错误时自动调用）
func (m *APIKeyManager) DisableKeyByValue(keyValue string, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store == nil {
		return fmt.Errorf("store 未初始化")
	}

	// 查找匹配的密钥
	for _, config := range m.store.Keys {
		if config.Key == keyValue {
			config.Enabled = false
			config.UpdatedAt = time.Now()

			log.Printf("⚠️ 密钥已自动禁用: %s - 原因: %s", config.Name, reason)

			return m.save()
		}
	}

	return fmt.Errorf("未找到匹配的密钥")
}

// GetProxyURL 获取当前密钥的代理地址
func (m *APIKeyManager) GetProxyURL(config *models.APIKeyConfig) string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 优先使用密钥级别的代理
	if config.ProxyURL != "" {
		return config.ProxyURL
	}

	// 其次使用组级别的代理
	if config.GroupID != "" {
		if group, exists := m.store.Groups[config.GroupID]; exists && group.ProxyURL != "" {
			return group.ProxyURL
		}
	}

	return ""
}

// GetAllKeys 获取所有密钥
func (m *APIKeyManager) GetAllKeys() []*models.APIKeyConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.store == nil {
		return []*models.APIKeyConfig{}
	}

	keys := make([]*models.APIKeyConfig, 0, len(m.store.Keys))
	for _, config := range m.store.Keys {
		keys = append(keys, config)
	}

	return keys
}

// GetAllGroups 获取所有组
func (m *APIKeyManager) GetAllGroups() []*models.APIKeyGroup {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.store == nil {
		return []*models.APIKeyGroup{}
	}

	groups := make([]*models.APIKeyGroup, 0, len(m.store.Groups))
	for _, group := range m.store.Groups {
		groups = append(groups, group)
	}

	return groups
}

// GetActiveGroupID 获取当前活跃组ID
func (m *APIKeyManager) GetActiveGroupID() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.store == nil {
		return ""
	}

	return m.store.ActiveGroupID
}

// save 内部保存方法（已加锁）
func (m *APIKeyManager) save() error {
	if m.store == nil {
		return fmt.Errorf("store 未初始化")
	}

	m.store.UpdatedAt = time.Now()

	data, err := json.MarshalIndent(m.store, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(m.storePath, data, 0600)
}
