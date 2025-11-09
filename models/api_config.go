package models

import "time"

// APIKeyConfig API 密钥配置
type APIKeyConfig struct {
	ID         string    `json:"id"`         // 唯一标识
	Key        string    `json:"key"`        // API 密钥
	Name       string    `json:"name"`       // 密钥名称/备注
	GroupID    string    `json:"groupId"`    // 所属组ID
	ProxyURL   string    `json:"proxyUrl"`   // 反代地址（可选）
	Enabled    bool      `json:"enabled"`    // 是否启用
	LastUsed   time.Time `json:"lastUsed"`   // 最后使用时间
	UsageCount int       `json:"usageCount"` // 使用次数
	CreatedAt  time.Time `json:"createdAt"`  // 创建时间
	UpdatedAt  time.Time `json:"updatedAt"`  // 更新时间
}

// APIKeyGroup API 密钥组
type APIKeyGroup struct {
	ID          string    `json:"id"`          // 组ID
	Name        string    `json:"name"`        // 组名称
	ProxyURL    string    `json:"proxyUrl"`    // 组级别的反代地址
	Description string    `json:"description"` // 描述
	Keys        []string  `json:"keys"`        // 包含的密钥ID列表
	CreatedAt   time.Time `json:"createdAt"`   // 创建时间
	UpdatedAt   time.Time `json:"updatedAt"`   // 更新时间
}

// APIKeyStore API 密钥存储
type APIKeyStore struct {
	Keys          map[string]*APIKeyConfig `json:"keys"`          // 所有密钥
	Groups        map[string]*APIKeyGroup  `json:"groups"`        // 所有组
	ActiveGroupID string                   `json:"activeGroupId"` // 当前活跃的组
	UpdatedAt     time.Time                `json:"updatedAt"`     // 最后更新时间
}
