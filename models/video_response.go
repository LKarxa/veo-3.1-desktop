package models

// VideoGenerationResponse 视频生成响应
type VideoGenerationResponse struct {
	Success       bool   `json:"success"`
	VideoPath     string `json:"videoPath"`     // 本地视频文件路径
	OperationName string `json:"operationName"` // 操作名称（用于恢复）
	Message       string `json:"message"`
	Error         string `json:"error"`
}

// GenerationStatus 生成状态
type GenerationStatus struct {
	Status      string  `json:"status"`      // idle, generating, polling, completed, error
	Progress    float64 `json:"progress"`    // 进度百分比 0-100
	ElapsedTime int     `json:"elapsedTime"` // 已等待时间（秒）
	Message     string  `json:"message"`     // 状态消息
	VideoPath   string  `json:"videoPath"`   // 完成后的视频路径
}

// VideoGenerationError 视频生成错误
type VideoGenerationError struct {
	Code    string                 `json:"code"`    // api_error, network_error, validation_error
	Message string                 `json:"message"` // 错误消息
	Details map[string]interface{} `json:"details"` // 详细信息
}
