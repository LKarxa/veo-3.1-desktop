package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"veo-3.1-desktop/models"

	"google.golang.org/genai"
)

// 在包初始化时打印简化的网络配置信息
func init() {
	// 简化的启动诊断，不进行实际连接测试
	httpProxy := os.Getenv("HTTP_PROXY")
	httpsProxy := os.Getenv("HTTPS_PROXY")

	if httpProxy != "" || httpsProxy != "" {
		log.Println("=== 网络配置 ===")
		if httpProxy != "" {
			log.Printf("✓ HTTP_PROXY: %s", httpProxy)
		}
		if httpsProxy != "" {
			log.Printf("✓ HTTPS_PROXY: %s", httpsProxy)
		}
		log.Println("================")
	}
}

// VideoTask 视频生成任务
type VideoTask struct {
	ID        string                          `json:"id"`
	Request   models.VideoGenerationRequest   `json:"request"`
	Status    models.GenerationStatus         `json:"status"`
	Result    *models.VideoGenerationResponse `json:"result,omitempty"`
	Error     error                           `json:"-"`
	CreatedAt time.Time                       `json:"createdAt"`
	UpdatedAt time.Time                       `json:"updatedAt"`
	Context   context.Context                 `json:"-"`
	Cancel    context.CancelFunc              `json:"-"`
}

// TaskQueue 任务队列
type TaskQueue struct {
	tasks          map[string]*VideoTask
	queue          chan *VideoTask
	mu             sync.RWMutex
	maxConcurrent  int
	statusCallback func(taskID string, status models.GenerationStatus)
	videoGenerator *VideoGenerator
}

var (
	taskQueueInstance *TaskQueue
	taskQueueOnce     sync.Once
)

// GetTaskQueue 获取任务队列单例
func GetTaskQueue(videoGenerator *VideoGenerator, maxConcurrent int) *TaskQueue {
	taskQueueOnce.Do(func() {
		taskQueueInstance = &TaskQueue{
			tasks:          make(map[string]*VideoTask),
			queue:          make(chan *VideoTask, 100),
			maxConcurrent:  maxConcurrent,
			videoGenerator: videoGenerator,
		}

		// 启动工作协程
		for i := 0; i < maxConcurrent; i++ {
			go taskQueueInstance.worker(i)
		}

		log.Printf("任务队列已启动，最大并发数: %d", maxConcurrent)
	})
	return taskQueueInstance
}

// SetStatusCallback 设置状态回调
func (tq *TaskQueue) SetStatusCallback(callback func(taskID string, status models.GenerationStatus)) {
	tq.statusCallback = callback
}

// AddTask 添加任务到队列
func (tq *TaskQueue) AddTask(req models.VideoGenerationRequest) string {
	taskID := fmt.Sprintf("task_%d", time.Now().UnixNano())

	ctx, cancel := context.WithCancel(context.Background())
	task := &VideoTask{
		ID:      taskID,
		Request: req,
		Status: models.GenerationStatus{
			Status:   "queued",
			Progress: 0,
			Message:  "任务已加入队列，等待处理...",
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Context:   ctx,
		Cancel:    cancel,
	}

	tq.mu.Lock()
	tq.tasks[taskID] = task
	tq.mu.Unlock()

	// 发送任务到队列
	tq.queue <- task

	// 通知前端
	tq.notifyStatus(taskID, task.Status)

	log.Printf("任务已添加到队列: %s - %s", taskID, req.Prompt)
	return taskID
}

// worker 工作协程
func (tq *TaskQueue) worker(id int) {
	log.Printf("工作协程 %d 已启动", id)

	for task := range tq.queue {
		log.Printf("工作协程 %d 开始处理任务: %s", id, task.ID)

		// 更新状态为处理中
		task.Status = models.GenerationStatus{
			Status:   "processing",
			Progress: 5,
			Message:  "正在获取 API 密钥...",
		}
		task.UpdatedAt = time.Now()
		tq.notifyStatus(task.ID, task.Status)

		// 每次任务开始前，从密钥管理器获取下一个可用密钥（实现轮询）
		keyManager := GetAPIKeyManager()
		keyConfig, err := keyManager.GetNextKey()
		if err != nil {
			tq.mu.Lock()
			task.Error = fmt.Errorf("获取 API 密钥失败: %w", err)
			task.Status = models.GenerationStatus{
				Status:   "error",
				Progress: 0,
				Message:  fmt.Sprintf("获取 API 密钥失败: %v", err),
			}
			task.UpdatedAt = time.Now()
			tq.mu.Unlock()
			tq.notifyStatus(task.ID, task.Status)
			log.Printf("任务失败: %s - 无法获取 API 密钥", task.ID)
			continue
		}

		log.Printf("工作协程 %d 使用密钥: %s (使用次数: %d)", id, keyConfig.Name, keyConfig.UsageCount)

		// 设置 API 密钥到环境变量
		os.Setenv("GEMINI_API_KEY", keyConfig.Key)

		// 如果密钥有专属代理，设置代理
		proxyURL := keyManager.GetProxyURL(keyConfig)
		if proxyURL != "" {
			log.Printf("工作协程 %d 使用密钥专属代理: %s", id, proxyURL)
			os.Setenv("HTTPS_PROXY", proxyURL)
			os.Setenv("HTTP_PROXY", proxyURL)
		}

		// 重置 Gemini 客户端单例，强制使用新密钥重新创建
		ResetInstance()

		// 创建新的 Gemini 客户端
		geminiClient, err := GetGeminiClient(task.Context)
		if err != nil {
			tq.mu.Lock()
			task.Error = fmt.Errorf("初始化 Gemini 客户端失败: %w", err)
			task.Status = models.GenerationStatus{
				Status:   "error",
				Progress: 0,
				Message:  fmt.Sprintf("初始化客户端失败: %v", err),
			}
			task.UpdatedAt = time.Now()
			tq.mu.Unlock()
			tq.notifyStatus(task.ID, task.Status)
			log.Printf("任务失败: %s - 客户端初始化失败", task.ID)
			continue
		}

		// 为此任务创建专用的视频生成器
		tempGenerator := NewVideoGenerator(geminiClient, tq.videoGenerator.outputDir)
		tempGenerator.SetStatusCallback(func(status models.GenerationStatus) {
			task.Status = status
			task.UpdatedAt = time.Now()
			tq.notifyStatus(task.ID, status)
		})

		// 执行视频生成
		response, err := tempGenerator.GenerateVideo(task.Context, task.Request)

		tq.mu.Lock()
		if err != nil {
			task.Error = err

			// 检查是否是 429 错误（配额超限），自动禁用密钥
			if is429Error(err) {
				log.Printf("⚠️ 检测到 429 错误（配额超限），自动禁用密钥: %s", keyConfig.Name)

				// 异步禁用密钥，避免阻塞
				go func() {
					if err := keyManager.DisableKeyByValue(keyConfig.Key, "429 配额超限"); err != nil {
						log.Printf("禁用密钥失败: %v", err)
					}
				}()

				task.Status = models.GenerationStatus{
					Status:   "error",
					Progress: 0,
					Message:  fmt.Sprintf("密钥配额超限已自动禁用，请添加新密钥或稍后重试: %v", err),
				}
			} else {
				task.Status = models.GenerationStatus{
					Status:   "error",
					Progress: 0,
					Message:  fmt.Sprintf("生成失败: %v", err),
				}
			}
			log.Printf("任务失败: %s - %v", task.ID, err)
		} else {
			task.Result = response
			task.Status = models.GenerationStatus{
				Status:    "completed",
				Progress:  100,
				Message:   "视频生成完成！",
				VideoPath: response.VideoPath,
			}
			log.Printf("任务完成: %s - %s (使用密钥: %s)", task.ID, response.VideoPath, keyConfig.Name)
		}
		task.UpdatedAt = time.Now()
		tq.mu.Unlock()

		tq.notifyStatus(task.ID, task.Status)
	}
}

// is429Error 检查错误是否为 429 配额超限错误
func is429Error(err error) bool {
	if err == nil {
		return false
	}
	errStr := strings.ToLower(err.Error())
	// 检查常见的 429 错误关键词
	return strings.Contains(errStr, "429") ||
		strings.Contains(errStr, "quota") ||
		strings.Contains(errStr, "resource exhausted") ||
		strings.Contains(errStr, "rate limit") ||
		strings.Contains(errStr, "too many requests")
}

// notifyStatus 通知状态更新
func (tq *TaskQueue) notifyStatus(taskID string, status models.GenerationStatus) {
	if tq.statusCallback != nil {
		tq.statusCallback(taskID, status)
	}
}

// GetTask 获取任务信息
func (tq *TaskQueue) GetTask(taskID string) (*VideoTask, bool) {
	tq.mu.RLock()
	defer tq.mu.RUnlock()
	task, exists := tq.tasks[taskID]
	return task, exists
}

// GetAllTasks 获取所有任务
func (tq *TaskQueue) GetAllTasks() []*VideoTask {
	tq.mu.RLock()
	defer tq.mu.RUnlock()

	tasks := make([]*VideoTask, 0, len(tq.tasks))
	for _, task := range tq.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

// CancelTask 取消任务
func (tq *TaskQueue) CancelTask(taskID string) error {
	tq.mu.Lock()
	defer tq.mu.Unlock()

	task, exists := tq.tasks[taskID]
	if !exists {
		return fmt.Errorf("任务不存在: %s", taskID)
	}

	if task.Status.Status == "completed" || task.Status.Status == "error" {
		return fmt.Errorf("任务已完成或已失败，无法取消")
	}

	// 取消上下文
	if task.Cancel != nil {
		task.Cancel()
	}

	task.Status = models.GenerationStatus{
		Status:   "cancelled",
		Progress: 0,
		Message:  "任务已取消",
	}
	task.UpdatedAt = time.Now()

	tq.notifyStatus(taskID, task.Status)
	log.Printf("任务已取消: %s", taskID)

	return nil
}

// RemoveTask 从队列中移除任务（清理已完成的任务）
func (tq *TaskQueue) RemoveTask(taskID string) error {
	tq.mu.Lock()
	defer tq.mu.Unlock()

	task, exists := tq.tasks[taskID]
	if !exists {
		return fmt.Errorf("任务不存在: %s", taskID)
	}

	// 只能移除已完成、失败或取消的任务
	if task.Status.Status != "completed" && task.Status.Status != "error" && task.Status.Status != "cancelled" {
		return fmt.Errorf("只能移除已完成、失败或已取消的任务")
	}

	delete(tq.tasks, taskID)
	log.Printf("任务已移除: %s", taskID)

	return nil
}

// VideoGenerator 视频生成服务
type VideoGenerator struct {
	client         *GeminiClient
	outputDir      string
	statusCallback func(status models.GenerationStatus)
}

// Gemini REST API 基础地址（v1beta）
const geminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"

// restOperationResponse 用于解析轮询操作返回
type restOperationResponse struct {
	Name     string `json:"name"`
	Done     bool   `json:"done"`
	Response struct {
		GenerateVideoResponse struct {
			GeneratedSamples []struct {
				Video struct {
					URI string `json:"uri"`
				} `json:"video"`
			} `json:"generatedSamples"`
		} `json:"generateVideoResponse"`
	} `json:"response"`
	Error any `json:"error"`
}

// 自定义 HTTP 客户端（全局复用，减少 DNS 及握手开销）
var veoHTTPClient = &http.Client{
	Timeout: 10 * time.Minute, // 整体请求超时设置为 10 分钟，视频生成需要较长时间
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 60 * time.Second}).DialContext, // 连接超时 30 秒
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   20 * time.Second, // TLS 握手超时 20 秒
		ExpectContinueTimeout: 1 * time.Second,
		// 添加 DNS 缓存
		MaxIdleConnsPerHost: 10,
	},
}

// NewVideoGenerator 创建视频生成服务
func NewVideoGenerator(client *GeminiClient, outputDir string) *VideoGenerator {
	// 确保输出目录存在
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Printf("创建输出目录失败: %v", err)
	}

	return &VideoGenerator{
		client:    client,
		outputDir: outputDir,
	}
}

// SetStatusCallback 设置状态回调函数
func (vg *VideoGenerator) SetStatusCallback(callback func(status models.GenerationStatus)) {
	vg.statusCallback = callback
}

// updateStatus 更新状态
func (vg *VideoGenerator) updateStatus(status string, progress float64, message string, videoPath string) {
	if vg.statusCallback != nil {
		vg.statusCallback(models.GenerationStatus{
			Status:    status,
			Progress:  progress,
			Message:   message,
			VideoPath: videoPath,
		})
	}
}

// GenerateVideo 统一的视频生成入口，根据参数自动选择生成模式
func (vg *VideoGenerator) GenerateVideo(ctx context.Context, req models.VideoGenerationRequest) (*models.VideoGenerationResponse, error) {
	log.Printf("开始生成视频 - 提示词: %s", req.Prompt)

	// 根据参数判断生成模式
	mode := vg.determineMode(req)
	log.Printf("使用生成模式: %s", mode)

	var response *models.VideoGenerationResponse
	var err error

	switch mode {
	case models.ModeVideoExtension:
		response, err = vg.ExtendVideo(ctx, req)
	case models.ModeInterpolation:
		response, err = vg.GenerateWithInterpolation(ctx, req)
	case models.ModeReferenceImages:
		response, err = vg.GenerateWithReferences(ctx, req)
	case models.ModeImageToVideo:
		response, err = vg.GenerateVideoFromImage(ctx, req)
	default:
		response, err = vg.GenerateVideoFromText(ctx, req)
	}

	// 如果发生网络错误，自动进行诊断
	if err != nil && isNetworkError(err) {
		log.Println("")
		log.Println("⚠ 检测到网络错误，开始诊断...")
		DiagnoseNetworkIssue()
	}

	return response, err
}

// isNetworkError 判断是否为网络错误
func isNetworkError(err error) bool {
	if err == nil {
		return false
	}
	errStr := strings.ToLower(err.Error())
	// 检查常见的网络错误关键词
	networkErrors := []string{
		"timeout",
		"i/o timeout",
		"connection refused",
		"connection reset",
		"no route to host",
		"network is unreachable",
		"dial tcp",
		"context deadline exceeded",
	}

	for _, errKeyword := range networkErrors {
		if strings.Contains(errStr, errKeyword) {
			return true
		}
	}
	return false
}

// determineMode 根据请求参数判断生成模式
func (vg *VideoGenerator) determineMode(req models.VideoGenerationRequest) models.GenerationMode {
	if req.VideoPath != "" {
		return models.ModeVideoExtension
	}
	if req.ImagePath != "" && req.LastFramePath != "" {
		return models.ModeInterpolation
	}
	if len(req.ReferenceImages) > 0 {
		return models.ModeReferenceImages
	}
	if req.ImagePath != "" {
		return models.ModeImageToVideo
	}
	return models.ModeTextToVideo
}

// GenerateVideoFromText 文本到视频生成
func (vg *VideoGenerator) GenerateVideoFromText(ctx context.Context, req models.VideoGenerationRequest) (*models.VideoGenerationResponse, error) {
	log.Printf("文本到视频 - 提示词: %s", req.Prompt)
	vg.updateStatus("generating", 10, "正在提交请求...", "")

	config := vg.buildConfig(req)

	operation, err := vg.client.GetClient().Models.GenerateVideos(
		ctx,
		req.Model,
		req.Prompt,
		nil, // 不使用起始图片
		config,
	)
	if err != nil {
		return nil, fmt.Errorf("视频生成请求失败: %w", err)
	}

	log.Printf("视频生成操作已启动: %s", operation.Name)
	vg.updateStatus("polling", 20, "正在生成视频...", "")

	videoPath, err := vg.pollOperation(ctx, operation)
	if err != nil {
		return nil, err
	}

	vg.updateStatus("completed", 100, "视频生成完成！", videoPath)
	return &models.VideoGenerationResponse{
		Success:       true,
		VideoPath:     videoPath,
		OperationName: operation.Name,
		Message:       "视频生成成功",
	}, nil
}

// GenerateVideoFromImage 图片到视频生成
func (vg *VideoGenerator) GenerateVideoFromImage(ctx context.Context, req models.VideoGenerationRequest) (*models.VideoGenerationResponse, error) {
	log.Printf("图片到视频 - 图片: %s", req.ImagePath)
	vg.updateStatus("generating", 10, "正在加载图片...", "")

	imageBytes, err := os.ReadFile(req.ImagePath)
	if err != nil {
		return nil, fmt.Errorf("读取图片失败: %w", err)
	}

	image := &genai.Image{
		ImageBytes: imageBytes,
		MIMEType:   getMimeType(req.ImagePath),
	}

	vg.updateStatus("generating", 15, "正在提交请求...", "")
	config := vg.buildConfig(req)

	operation, err := vg.client.GetClient().Models.GenerateVideos(
		ctx,
		req.Model,
		req.Prompt,
		image,
		config,
	)
	if err != nil {
		return nil, fmt.Errorf("视频生成请求失败: %w", err)
	}

	log.Printf("视频生成操作已启动: %s", operation.Name)
	vg.updateStatus("polling", 20, "正在生成视频...", "")

	videoPath, err := vg.pollOperation(ctx, operation)
	if err != nil {
		return nil, err
	}

	vg.updateStatus("completed", 100, "视频生成完成！", videoPath)
	return &models.VideoGenerationResponse{
		Success:       true,
		VideoPath:     videoPath,
		OperationName: operation.Name,
		Message:       "视频生成成功",
	}, nil
}

// ExtendVideo 使用 Gemini SDK 执行视频扩展
func (vg *VideoGenerator) ExtendVideo(ctx context.Context, req models.VideoGenerationRequest) (*models.VideoGenerationResponse, error) {
	log.Printf("视频扩展 - 输入视频: %s", req.VideoPath)
	vg.updateStatus("generating", 10, "正在加载待扩展视频...", "")

	if req.VideoPath == "" {
		return nil, fmt.Errorf("未提供待扩展视频路径")
	}

	// 检查文件是否存在
	fileInfo, err := os.Stat(req.VideoPath)
	if err != nil {
		return nil, fmt.Errorf("无法访问视频文件: %w", err)
	}

	log.Printf("✓ 视频文件大小: %.2f MB", float64(fileInfo.Size())/(1024*1024))

	// 检查文件大小（Veo API 限制）
	maxSize := int64(100 * 1024 * 1024) // 100MB 限制
	if fileInfo.Size() > maxSize {
		return nil, fmt.Errorf("视频文件过大: %.2f MB，最大支持 100 MB", float64(fileInfo.Size())/(1024*1024))
	}

	// 打开视频文件
	log.Println("正在打开视频文件...")
	videoFile, err := os.Open(req.VideoPath)
	if err != nil {
		return nil, fmt.Errorf("打开视频文件失败: %w", err)
	}
	defer videoFile.Close()

	// 上传视频文件到 Gemini Files API
	log.Println("正在上传视频文件到 Gemini Files API...")
	vg.updateStatus("generating", 15, "正在上传视频文件...", "")

	uploadedFile, err := vg.client.GetClient().Files.Upload(
		ctx,
		videoFile,
		&genai.UploadFileConfig{
			MIMEType:    "video/mp4",
			DisplayName: filepath.Base(req.VideoPath),
		},
	)
	if err != nil {
		log.Printf("✗ 上传视频文件失败: %v", err)
		return nil, fmt.Errorf("上传视频文件失败: %w", err)
	}
	log.Printf("✓ 视频文件已上传: %s (URI: %s)", uploadedFile.Name, uploadedFile.URI)

	// 等待文件处理完成
	log.Println("等待文件处理完成...")
	vg.updateStatus("generating", 18, "等待视频文件处理...", "")

	for uploadedFile.State == genai.FileStateProcessing {
		log.Println("  文件处理中...")
		time.Sleep(2 * time.Second)
		uploadedFile, err = vg.client.GetClient().Files.Get(ctx, uploadedFile.Name, nil)
		if err != nil {
			return nil, fmt.Errorf("获取文件状态失败: %w", err)
		}
	}

	if uploadedFile.State != genai.FileStateActive {
		return nil, fmt.Errorf("文件处理失败，状态: %s", uploadedFile.State)
	}
	log.Printf("✓ 文件处理完成，状态: %s", uploadedFile.State)

	// 构建视频对象 - 使用 URI
	video := &genai.Video{
		URI: uploadedFile.URI,
	}

	// 构建 GenerateVideosSource（视频扩展）
	vg.updateStatus("generating", 20, "正在提交扩展请求...", "")

	source := &genai.GenerateVideosSource{
		Prompt: req.Prompt,
		Video:  video, // 使用 video 字段
	}

	// 构建配置（扩展只支持 720p）
	durationSec := int32(8) // 扩展固定为 8 秒
	config := &genai.GenerateVideosConfig{
		AspectRatio:     req.AspectRatio,
		Resolution:      "720p", // 扩展限定 720p
		DurationSeconds: &durationSec,
		NegativePrompt:  req.NegativePrompt,
	}

	// personGeneration 不设置默认值
	if req.PersonGeneration != "" && req.PersonGeneration != "allow_all" {
		config.PersonGeneration = req.PersonGeneration
	}

	// seed 仅在模型支持时传入
	if req.Seed > 0 {
		config.Seed = &req.Seed
	}

	log.Printf("正在发送扩展请求...")
	model := req.Model
	if model == "" {
		model = "veo-3.1-generate-preview"
	}

	// 使用 GenerateVideosFromSource 方法发送视频扩展请求
	operation, err := vg.client.GetClient().Models.GenerateVideosFromSource(
		ctx,
		model,
		source,
		config,
	)
	if err != nil {
		log.Printf("✗ 启动扩展操作失败: %v", err)
		return nil, fmt.Errorf("视频扩展请求失败: %w", err)
	}
	log.Printf("✓ 扩展操作已启动: %s", operation.Name)

	// 轮询操作直至完成
	vg.updateStatus("polling", 30, "正在扩展视频...", "")
	log.Println("开始轮询扩展结果...")

	videoPath, err := vg.pollOperation(ctx, operation)
	if err != nil {
		log.Printf("✗ 轮询扩展结果失败: %v", err)
		return nil, err
	}

	log.Printf("✓ 扩展后视频已保存: %s", videoPath)

	// 清理上传的文件
	go func() {
		time.Sleep(5 * time.Second)
		_, err := vg.client.GetClient().Files.Delete(context.Background(), uploadedFile.Name, nil)
		if err != nil {
			log.Printf("清理上传文件失败: %v", err)
		} else {
			log.Printf("✓ 已清理上传的临时文件: %s", uploadedFile.Name)
		}
	}()

	vg.updateStatus("completed", 100, "视频扩展完成！", videoPath)
	return &models.VideoGenerationResponse{
		Success:       true,
		VideoPath:     videoPath,
		OperationName: operation.Name,
		Message:       "视频扩展成功",
	}, nil
}

// doRequestWithRetry 执行请求并自动重试（网络超时 / 5xx）
func doRequestWithRetry(req *http.Request, maxRetries int) ([]byte, *http.Response, error) {
	var lastErr error
	baseDelay := 1 * time.Second
	for attempt := 0; attempt <= maxRetries; attempt++ {
		resp, err := veoHTTPClient.Do(req)
		if err != nil {
			lastErr = err
			// 可重试条件：超时或临时网络错误
			if ne, ok := err.(net.Error); ok && (ne.Timeout() || ne.Temporary()) && attempt < maxRetries {
				backoff := baseDelay * (1 << attempt)
				jitter := time.Duration(rand.Int63n(int64(500 * time.Millisecond)))
				log.Printf("网络错误重试(%d/%d) %v，等待 %v", attempt+1, maxRetries, err, backoff+jitter)
				time.Sleep(backoff + jitter)
				continue
			}
			return nil, nil, err
		}
		defer func() {
			if resp != nil && resp.Body != nil {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
		}()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 500 && attempt < maxRetries { // 服务器错误重试
			backoff := baseDelay * (1 << attempt)
			jitter := time.Duration(rand.Int63n(int64(500 * time.Millisecond)))
			log.Printf("服务端5xx重试(%d/%d) status=%d 等待 %v", attempt+1, maxRetries, resp.StatusCode, backoff+jitter)
			time.Sleep(backoff + jitter)
			continue
		}
		// 成功或非重试条件
		return body, resp, nil
	}
	return nil, nil, lastErr
}

// restStartLongRunning 启动长时视频扩展 / 生成操作（增加重试）
func (vg *VideoGenerator) restStartLongRunning(ctx context.Context, url, apiKey string, payload map[string]any) (string, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)
	body, resp, err := doRequestWithRetry(req, 3)
	if err != nil {
		return "", fmt.Errorf("启动操作请求失败: %w", err)
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("启动操作失败: %s", string(body))
	}
	var op restOperationResponse
	if err := json.Unmarshal(body, &op); err != nil {
		return "", fmt.Errorf("解析操作响应失败: %w", err)
	}
	if op.Name == "" {
		return "", fmt.Errorf("返回操作名称为空: %s", string(body))
	}
	return op.Name, nil
}

// restPollOperation 轮询操作直到完成，返回生成视频的下载 URI（增加重试）
func (vg *VideoGenerator) restPollOperation(ctx context.Context, apiKey, operationName string) (string, error) {
	pollURL := fmt.Sprintf("%s/%s", geminiBaseURL, operationName)
	start := time.Now()
	for {
		if time.Since(start) > 10*time.Minute {
			return "", fmt.Errorf("操作超时")
		}
		elapsed := int(time.Since(start).Seconds())
		progress := 30 + float64(elapsed)/(10*60.0)*60
		if progress > 90 {
			progress = 90
		}
		vg.updateStatus("polling", progress, fmt.Sprintf("正在扩展视频...（已等待 %d 秒）", elapsed), "")

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, pollURL, nil)
		if err != nil {
			return "", err
		}
		req.Header.Set("x-goog-api-key", apiKey)
		body, resp, err := doRequestWithRetry(req, 3)
		if err != nil {
			return "", fmt.Errorf("轮询请求失败: %w", err)
		}
		if resp.StatusCode >= 300 {
			return "", fmt.Errorf("轮询失败: %s", string(body))
		}
		var op restOperationResponse
		if err := json.Unmarshal(body, &op); err != nil {
			return "", fmt.Errorf("解析轮询响应失败: %w", err)
		}
		if op.Done {
			if len(op.Response.GenerateVideoResponse.GeneratedSamples) == 0 {
				return "", fmt.Errorf("完成但无生成样本: %s", string(body))
			}
			return op.Response.GenerateVideoResponse.GeneratedSamples[0].Video.URI, nil
		}
		log.Println("等待扩展完成...")
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
}

// restDownloadVideo 根据 URI 下载视频并保存到输出目录（增加重试）
func (vg *VideoGenerator) restDownloadVideo(ctx context.Context, apiKey, uri string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("x-goog-api-key", apiKey)
	body, resp, err := doRequestWithRetry(req, 3)
	if err != nil {
		return "", fmt.Errorf("下载视频请求失败: %w", err)
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("下载视频失败: %s", string(body))
	}
	filename := fmt.Sprintf("veo_ext_%s.mp4", time.Now().Format("20060102_150405"))
	path := filepath.Join(vg.outputDir, filename)
	if err := os.WriteFile(path, body, 0644); err != nil {
		return "", err
	}
	log.Printf("扩展后视频已保存: %s", path)
	return path, nil
}

// GenerateWithInterpolation 首尾帧插值生成
func (vg *VideoGenerator) GenerateWithInterpolation(ctx context.Context, req models.VideoGenerationRequest) (*models.VideoGenerationResponse, error) {
	log.Printf("首尾帧插值 - 首帧: %s, 尾帧: %s", req.ImagePath, req.LastFramePath)
	vg.updateStatus("generating", 10, "正在加载首尾帧图片...", "")

	// 读取首帧
	firstFrameBytes, err := os.ReadFile(req.ImagePath)
	if err != nil {
		return nil, fmt.Errorf("读取首帧图片失败: %w", err)
	}

	firstFrame := &genai.Image{
		ImageBytes: firstFrameBytes,
		MIMEType:   getMimeType(req.ImagePath),
	}

	// 读取尾帧
	lastFrameBytes, err := os.ReadFile(req.LastFramePath)
	if err != nil {
		return nil, fmt.Errorf("读取尾帧图片失败: %w", err)
	}

	lastFrame := &genai.Image{
		ImageBytes: lastFrameBytes,
		MIMEType:   getMimeType(req.LastFramePath),
	}

	vg.updateStatus("generating", 15, "正在提交插值请求...", "")

	// 构建配置，包含尾帧
	durationSec := int32(req.DurationSec)
	config := &genai.GenerateVideosConfig{
		AspectRatio:     req.AspectRatio,
		Resolution:      req.Resolution,
		DurationSeconds: &durationSec,
		NegativePrompt:  req.NegativePrompt,
		LastFrame:       lastFrame,
	}

	// 添加种子参数（如果有）
	if req.Seed > 0 {
		config.Seed = &req.Seed
	}

	// 添加人物生成控制（如果有）
	if req.PersonGeneration != "" {
		config.PersonGeneration = req.PersonGeneration
	}

	operation, err := vg.client.GetClient().Models.GenerateVideos(
		ctx,
		req.Model,
		req.Prompt,
		firstFrame,
		config,
	)
	if err != nil {
		return nil, fmt.Errorf("首尾帧插值请求失败: %w", err)
	}

	log.Printf("首尾帧插值操作已启动: %s", operation.Name)
	vg.updateStatus("polling", 20, "正在生成插值视频...", "")

	videoPath, err := vg.pollOperation(ctx, operation)
	if err != nil {
		return nil, err
	}

	vg.updateStatus("completed", 100, "插值视频生成完成！", videoPath)
	return &models.VideoGenerationResponse{
		Success:       true,
		VideoPath:     videoPath,
		OperationName: operation.Name,
		Message:       "插值视频生成成功",
	}, nil
}

// GenerateWithReferences 使用参考图片生成视频
func (vg *VideoGenerator) GenerateWithReferences(ctx context.Context, req models.VideoGenerationRequest) (*models.VideoGenerationResponse, error) {
	log.Printf("参考图片引导生成 - 参考图片数量: %d", len(req.ReferenceImages))
	vg.updateStatus("generating", 10, "正在加载参考图片...", "")

	// 最多支持3张参考图片
	if len(req.ReferenceImages) > 3 {
		return nil, fmt.Errorf("最多支持3张参考图片，当前提供了%d张", len(req.ReferenceImages))
	}

	// 构建参考图片列表
	var referenceImages []*genai.VideoGenerationReferenceImage
	for i, imagePath := range req.ReferenceImages {
		imageBytes, err := os.ReadFile(imagePath)
		if err != nil {
			return nil, fmt.Errorf("读取参考图片 %d 失败: %w", i+1, err)
		}

		refImage := &genai.VideoGenerationReferenceImage{
			Image: &genai.Image{
				ImageBytes: imageBytes,
				MIMEType:   getMimeType(imagePath),
			},
			ReferenceType: "asset", // 参考类型：asset
		}
		referenceImages = append(referenceImages, refImage)
	}

	vg.updateStatus("generating", 15, "正在提交生成请求...", "")

	durationSec := int32(req.DurationSec)
	config := &genai.GenerateVideosConfig{
		AspectRatio:     req.AspectRatio,
		Resolution:      req.Resolution,
		DurationSeconds: &durationSec,
		NegativePrompt:  req.NegativePrompt,
		ReferenceImages: referenceImages,
	}

	// 添加种子参数（如果有）
	if req.Seed > 0 {
		config.Seed = &req.Seed
	}

	// 添加人物生成控制（如果有）
	if req.PersonGeneration != "" {
		config.PersonGeneration = req.PersonGeneration
	}

	operation, err := vg.client.GetClient().Models.GenerateVideos(
		ctx,
		req.Model,
		req.Prompt,
		nil, // 使用参考图片时不需要起始图片
		config,
	)
	if err != nil {
		return nil, fmt.Errorf("参考图片生成请求失败: %w", err)
	}

	log.Printf("参考图片生成操作已启动: %s", operation.Name)
	vg.updateStatus("polling", 20, "正在生成视频...", "")

	videoPath, err := vg.pollOperation(ctx, operation)
	if err != nil {
		return nil, err
	}

	vg.updateStatus("completed", 100, "视频生成完成！", videoPath)
	return &models.VideoGenerationResponse{
		Success:       true,
		VideoPath:     videoPath,
		OperationName: operation.Name,
		Message:       "参考图片视频生成成功",
	}, nil
}

// buildConfig 构建视频生成配置
func (vg *VideoGenerator) buildConfig(req models.VideoGenerationRequest) *genai.GenerateVideosConfig {
	durationSec := int32(req.DurationSec)
	config := &genai.GenerateVideosConfig{
		AspectRatio:     req.AspectRatio,
		Resolution:      req.Resolution,
		DurationSeconds: &durationSec,
		NegativePrompt:  req.NegativePrompt,
	}

	// 添加种子参数（如果有）
	if req.Seed > 0 {
		config.Seed = &req.Seed
	}

	// 添加视频数量（如果有）
	if req.NumberOfVideos > 0 {
		numVideos := int32(req.NumberOfVideos)
		config.NumberOfVideos = numVideos // 直接赋值，不是指针
	}

	// 添加人物生成控制（如果有）
	if req.PersonGeneration != "" {
		config.PersonGeneration = req.PersonGeneration
	}

	return config
}

// pollOperation 轮询操作状态直到完成
func (vg *VideoGenerator) pollOperation(ctx context.Context, operation *genai.GenerateVideosOperation) (string, error) {
	startTime := time.Now()
	timeout := 10 * time.Minute // 10分钟超时

	for !operation.Done {
		// 检查超时
		if time.Since(startTime) > timeout {
			return "", fmt.Errorf("视频生成超时（超过10分钟）")
		}

		// 更新进度
		elapsed := int(time.Since(startTime).Seconds())
		progress := 20 + float64(elapsed)/float64(timeout.Seconds())*70 // 20-90% 之间
		if progress > 90 {
			progress = 90
		}
		vg.updateStatus("polling", progress, fmt.Sprintf("正在生成视频...（已等待 %d 秒）", elapsed), "")

		// 等待10秒后再次检查
		log.Println("等待视频生成完成...")
		time.Sleep(10 * time.Second)

		// 获取最新状态
		var err error
		operation, err = vg.client.GetClient().Operations.GetVideosOperation(ctx, operation, nil)
		if err != nil {
			return "", fmt.Errorf("获取操作状态失败: %w", err)
		}
	}

	// 检查操作结果
	if operation.Response == nil || len(operation.Response.GeneratedVideos) == 0 {
		return "", fmt.Errorf("视频生成失败：未返回视频")
	}

	vg.updateStatus("polling", 95, "正在下载视频...", "")

	// 下载视频
	video := operation.Response.GeneratedVideos[0]
	_, err := vg.client.GetClient().Files.Download(ctx, video.Video, nil)
	if err != nil {
		return "", fmt.Errorf("下载视频失败: %w", err)
	}

	// 保存视频到本地
	filename := fmt.Sprintf("veo_%s.mp4", time.Now().Format("20060102_150405"))
	videoPath := filepath.Join(vg.outputDir, filename)

	err = os.WriteFile(videoPath, video.Video.VideoBytes, 0644)
	if err != nil {
		return "", fmt.Errorf("保存视频失败: %w", err)
	}

	log.Printf("视频已保存: %s", videoPath)
	return videoPath, nil
}

// getMimeType 根据文件扩展名获取 MIME 类型
func getMimeType(filename string) string {
	ext := filepath.Ext(filename)
	switch ext {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".mp4":
		return "video/mp4"
	default:
		return "image/png"
	}
}
