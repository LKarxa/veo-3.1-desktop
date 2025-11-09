package models

// VideoGenerationRequest 视频生成请求参数
type VideoGenerationRequest struct {
	Prompt           string   `json:"prompt"`           // 视频描述提示词
	NegativePrompt   string   `json:"negativePrompt"`   // 负面提示词
	Model            string   `json:"model"`            // 模型名称
	AspectRatio      string   `json:"aspectRatio"`      // 宽高比 16:9 或 9:16
	Resolution       string   `json:"resolution"`       // 分辨率 720p 或 1080p
	DurationSec      int      `json:"durationSec"`      // 视频时长（秒）
	ImagePath        string   `json:"imagePath"`        // 图片路径（用于图片到视频）
	VideoPath        string   `json:"videoPath"`        // 视频路径（用于视频扩展）
	LastFramePath    string   `json:"lastFramePath"`    // 最后一帧图片路径（用于首尾帧插值）
	ReferenceImages  []string `json:"referenceImages"`  // 参考图片路径列表（最多3张）
	Seed             int32    `json:"seed"`             // 种子值（提高确定性）
	NumberOfVideos   int      `json:"numberOfVideos"`   // 生成视频数量（1-2）
	PersonGeneration string   `json:"personGeneration"` // 人物生成控制: allow_all, allow_adult, dont_allow
}

// VideoGenerationConfig 视频生成配置
type VideoGenerationConfig struct {
	AspectRatio      string `json:"aspectRatio"`
	Resolution       string `json:"resolution"`
	DurationSec      int    `json:"durationSec"`
	NegativePrompt   string `json:"negativePrompt"`
	Seed             int32  `json:"seed"`
	NumberOfVideos   int    `json:"numberOfVideos"`
	PersonGeneration string `json:"personGeneration"`
}

// GenerationMode 生成模式
type GenerationMode string

const (
	ModeTextToVideo     GenerationMode = "text-to-video"    // 文本到视频
	ModeImageToVideo    GenerationMode = "image-to-video"   // 图片到视频
	ModeVideoExtension  GenerationMode = "video-extension"  // 视频扩展
	ModeInterpolation   GenerationMode = "interpolation"    // 首尾帧插值
	ModeReferenceImages GenerationMode = "reference-images" // 参考图片引导
)
