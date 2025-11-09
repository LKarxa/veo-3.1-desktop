package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"veo-3.1-desktop/models"
	"veo-3.1-desktop/services"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx            context.Context
	geminiClient   *services.GeminiClient
	videoGenerator *services.VideoGenerator
	taskQueue      *services.TaskQueue
	keyManager     *services.APIKeyManager
	logFile        *os.File // 日志文件句柄
	videoServer    *http.Server
	videoServerMu  sync.Mutex
	serverPort     int
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		serverPort: 8765, // 本地视频服务器端口
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// 初始化日志文件
	a.initLogFile()

	// 启动本地视频服务器
	a.startVideoServer()

	// 在应用启动时统一检测并设置系统代理
	a.setupSystemProxy()

	// 初始化 API 密钥管理器
	a.keyManager = services.GetAPIKeyManager()

	// 尝试从持久化存储中加载并初始化服务
	a.initializeService()
}

// initLogFile 初始化日志文件
func (a *App) initLogFile() {
	// 获取用户主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Printf("获取用户主目录失败: %v", err)
		return
	}

	// 创建日志目录 ~/.veo-desktop/logs
	logDir := filepath.Join(homeDir, ".veo-desktop", "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Printf("创建日志目录失败: %v", err)
		return
	}

	// 创建日志文件，按日期命名
	logFileName := fmt.Sprintf("veo_%s.log", time.Now().Format("20060102"))
	logFilePath := filepath.Join(logDir, logFileName)

	// 打开或创建日志文件（追加模式）
	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Printf("创建日志文件失败: %v", err)
		return
	}

	a.logFile = logFile

	// 设置日志输出到文件和控制台
	multiWriter := io.MultiWriter(os.Stdout, logFile)
	log.SetOutput(multiWriter)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	// 记录启动信息
	log.Println("==========================================")
	log.Printf("Veo 3.1 Desktop 启动时间: %s", time.Now().Format("2006-01-02 15:04:05"))
	log.Printf("日志文件路径: %s", logFilePath)
	log.Println("==========================================")
}

// startVideoServer 启动本地视频文件服务器
func (a *App) startVideoServer() {
	a.videoServerMu.Lock()
	defer a.videoServerMu.Unlock()

	mux := http.NewServeMux()

	// 处理视频文件请求
	mux.HandleFunc("/video/", func(w http.ResponseWriter, r *http.Request) {
		// 从查询参数中获取文件路径
		videoPath := r.URL.Query().Get("path")
		if videoPath == "" {
			http.Error(w, "Missing video path", http.StatusBadRequest)
			return
		}

		// 检查文件是否存在
		if _, err := os.Stat(videoPath); os.IsNotExist(err) {
			http.Error(w, "Video file not found", http.StatusNotFound)
			return
		}

		// 打开文件
		file, err := os.Open(videoPath)
		if err != nil {
			http.Error(w, "Cannot open video file", http.StatusInternalServerError)
			return
		}
		defer file.Close()

		// 获取文件信息
		fileInfo, err := file.Stat()
		if err != nil {
			http.Error(w, "Cannot get file info", http.StatusInternalServerError)
			return
		}

		// 设置响应头
		w.Header().Set("Content-Type", "video/mp4")
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", fileInfo.Size()))
		w.Header().Set("Cache-Control", "public, max-age=31536000")

		// 支持 Range 请求（用于视频拖动）
		http.ServeContent(w, r, filepath.Base(videoPath), fileInfo.ModTime(), file)
	})

	a.videoServer = &http.Server{
		Addr:    fmt.Sprintf("127.0.0.1:%d", a.serverPort),
		Handler: mux,
	}

	// 在后台启动服务器
	go func() {
		log.Printf("本地视频服务器启动在端口: %d", a.serverPort)
		if err := a.videoServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("视频服务器错误: %v", err)
		}
	}()
}

// GetVideoURL 获取视频的本地服务器 URL
func (a *App) GetVideoURL(videoPath string) string {
	// URL 编码视频路径
	return fmt.Sprintf("http://127.0.0.1:%d/video/?path=%s", a.serverPort, videoPath)
}

// setupSystemProxy 检测并设置系统代理（应用启动时统一设置）
func (a *App) setupSystemProxy() {
	log.Println("=== 系统代理检测 ===")

	// 检查环境变量中是否已经设置了代理
	httpProxy := os.Getenv("HTTP_PROXY")
	httpsProxy := os.Getenv("HTTPS_PROXY")

	if httpProxy != "" || httpsProxy != "" {
		log.Println("✓ 检测到环境变量代理配置")
		if httpProxy != "" {
			log.Printf("  HTTP_PROXY: %s", httpProxy)
		}
		if httpsProxy != "" {
			log.Printf("  HTTPS_PROXY: %s", httpsProxy)
		}
		log.Println("==================")
		return
	}

	// 尝试获取 Windows 系统代理
	systemProxy := services.GetWindowsSystemProxy()
	if systemProxy != "" {
		log.Printf("✓ 检测到 Windows 系统代理: %s", systemProxy)

		// 设置到环境变量，让所有 HTTP 客户端使用
		os.Setenv("HTTP_PROXY", systemProxy)
		os.Setenv("HTTPS_PROXY", systemProxy)

		log.Println("✓ 已将系统代理设置到环境变量")
		log.Println("  所有网络请求（包括 REST API）将使用此代理")
	} else {
		log.Println("⚠ 未检测到系统代理")
		log.Println("  如果需要使用代理，请设置环境变量:")
		log.Println("  HTTP_PROXY=http://127.0.0.1:7890")
		log.Println("  HTTPS_PROXY=http://127.0.0.1:7890")
	}

	log.Println("==================")
}

// initializeService 初始化服务
func (a *App) initializeService() error {
	// 尝试从 API Key 管理器获取密钥
	keyConfig, err := a.keyManager.GetNextKey()
	if err != nil {
		log.Printf("警告: 无法从管理器获取 API 密钥: %v", err)

		// 尝试从环境变量获取
		envKey := os.Getenv("GEMINI_API_KEY")
		if envKey != "" {
			log.Println("使用环境变量中的 API 密钥")
			// 将环境变量的 key 添加到管理器
			keyConfig, _ = a.keyManager.AddKey(envKey, "环境变量密钥", "", "")
		} else {
			return fmt.Errorf("没有可用的 API 密钥")
		}
	}

	// 设置环境变量（供 Gemini 客户端使用）
	os.Setenv("GEMINI_API_KEY", keyConfig.Key)

	// 如果密钥有单独的代理配置，覆盖系统代理
	proxyURL := a.keyManager.GetProxyURL(keyConfig)
	if proxyURL != "" {
		log.Printf("✓ 使用密钥专属代理: %s", proxyURL)
		os.Setenv("HTTPS_PROXY", proxyURL)
		os.Setenv("HTTP_PROXY", proxyURL)
	}

	client, err := services.GetGeminiClient(a.ctx)
	if err != nil {
		log.Printf("警告: Gemini 客户端初始化失败: %v", err)
		return err
	}

	a.geminiClient = client

	// 设置默认输出目录
	homeDir, _ := os.UserHomeDir()
	outputDir := filepath.Join(homeDir, "Videos", "VeoGenerated")

	// 创建视频生成器
	a.videoGenerator = services.NewVideoGenerator(client, outputDir)

	// 初始化任务队列（最大并发数：2）
	a.taskQueue = services.GetTaskQueue(a.videoGenerator, 2)

	// 设置任务队列状态回调
	a.taskQueue.SetStatusCallback(func(taskID string, status models.GenerationStatus) {
		// 通知前端任务状态更新
		runtime.EventsEmit(a.ctx, "task:status", map[string]interface{}{
			"taskId": taskID,
			"status": status,
		})
	})

	log.Printf("Veo 视频生成服务已就绪（使用密钥: %s）", keyConfig.Name)
	return nil
}

// shutdown is called when the app is closing
func (a *App) shutdown(ctx context.Context) {
	if a.geminiClient != nil {
		a.geminiClient.Close()
	}

	// 关闭视频服务器
	if a.videoServer != nil {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := a.videoServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("关闭视频服务器失败: %v", err)
		} else {
			log.Println("视频服务器已关闭")
		}
	}

	// 关闭日志文件
	if a.logFile != nil {
		log.Println("==========================================")
		log.Printf("Veo 3.1 Desktop 关闭时间: %s", time.Now().Format("2006-01-02 15:04:05"))
		log.Println("==========================================")
		a.logFile.Close()
	}
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// CheckAPIKey 检查 API 密钥是否已配置
func (a *App) CheckAPIKey() bool {
	hasKey := a.videoGenerator != nil
	log.Printf("检查 API 密钥: %v", hasKey)
	return hasKey
}

// GetCurrentAPIKey 获取当前 API 密钥（脱敏显示）
func (a *App) GetCurrentAPIKey() string {
	keys := a.keyManager.GetAllKeys()
	if len(keys) == 0 {
		return ""
	}

	// 返回第一个启用的密钥
	for _, key := range keys {
		if key.Enabled {
			apiKey := key.Key
			if len(apiKey) > 8 {
				return apiKey[:4] + "****" + apiKey[len(apiKey)-4:]
			}
			return "****"
		}
	}

	return ""
}

// SetAPIKey 设置 API 密钥（临时设置到环境变量）
func (a *App) SetAPIKey(apiKey string) error {
	if (apiKey) == "" {
		return fmt.Errorf("API 密钥不能为空")
	}

	log.Println("正在设置 API 密钥...")

	// 设置环境变量
	os.Setenv("GEMINI_API_KEY", apiKey)

	// 重置单例，强制重新创建客户端
	services.ResetInstance()

	// 重新初始化服务
	err := a.initializeService()
	if err != nil {
		log.Printf("API 密钥验证失败: %v", err)
		return fmt.Errorf("API 密钥验证失败: %w", err)
	}

	log.Println("API 密钥已更新，服务已就绪")
	return nil
}

// ClearAPIKey 清除 API 密钥
func (a *App) ClearAPIKey() error {
	log.Println("清除 API 密钥...")

	// 清除环境变量
	os.Setenv("GEMINI_API_KEY", "")

	// 重置单例
	services.ResetInstance()

	// 清空服务
	if a.geminiClient != nil {
		a.geminiClient.Close()
	}
	a.geminiClient = nil
	a.videoGenerator = nil
	a.taskQueue = nil

	log.Println("API 密钥已清除")
	return nil
}

// ===== API Key 管理接口 =====

// AddAPIKey 添加 API 密钥
func (a *App) AddAPIKey(key, name, groupID, proxyURL string) error {
	_, err := a.keyManager.AddKey(key, name, groupID, proxyURL)
	if err != nil {
		return err
	}

	// 如果是第一个密钥，自动初始化服务
	if a.videoGenerator == nil {
		return a.initializeService()
	}

	return nil
}

// RemoveAPIKey 移除 API 密钥
func (a *App) RemoveAPIKey(keyID string) error {
	return a.keyManager.RemoveKey(keyID)
}

// UpdateAPIKey 更新 API 密钥
func (a *App) UpdateAPIKey(keyID string, updates map[string]interface{}) error {
	return a.keyManager.UpdateKey(keyID, updates)
}

// GetAllAPIKeys 获取所有 API 密钥
func (a *App) GetAllAPIKeys() []map[string]interface{} {
	keys := a.keyManager.GetAllKeys()
	result := make([]map[string]interface{}, 0, len(keys))

	for _, key := range keys {
		// 脱敏显示
		displayKey := key.Key
		if len(displayKey) > 8 {
			displayKey = displayKey[:4] + "****" + displayKey[len(displayKey)-4:]
		} else {
			displayKey = "****"
		}

		result = append(result, map[string]interface{}{
			"id":         key.ID,
			"key":        displayKey,
			"name":       key.Name,
			"groupId":    key.GroupID,
			"proxyUrl":   key.ProxyURL,
			"enabled":    key.Enabled,
			"lastUsed":   key.LastUsed,
			"usageCount": key.UsageCount,
			"createdAt":  key.CreatedAt,
		})
	}

	return result
}

// AddAPIKeyGroup 添加密钥组
func (a *App) AddAPIKeyGroup(name, proxyURL, description string) error {
	_, err := a.keyManager.AddGroup(name, proxyURL, description)
	return err
}

// RemoveAPIKeyGroup 移除密钥组
func (a *App) RemoveAPIKeyGroup(groupID string) error {
	return a.keyManager.RemoveGroup(groupID)
}

// GetAllAPIKeyGroups 获取所有密钥组
func (a *App) GetAllAPIKeyGroups() []map[string]interface{} {
	groups := a.keyManager.GetAllGroups()
	result := make([]map[string]interface{}, 0, len(groups))

	for _, group := range groups {
		result = append(result, map[string]interface{}{
			"id":          group.ID,
			"name":        group.Name,
			"proxyUrl":    group.ProxyURL,
			"description": group.Description,
			"keyCount":    len(group.Keys),
			"createdAt":   group.CreatedAt,
		})
	}

	return result
}

// SetActiveAPIKeyGroup 设置活跃密钥组
func (a *App) SetActiveAPIKeyGroup(groupID string) error {
	return a.keyManager.SetActiveGroup(groupID)
}

// GetActiveAPIKeyGroup 获取当前活跃组ID
func (a *App) GetActiveAPIKeyGroup() string {
	return a.keyManager.GetActiveGroupID()
}

// GenerateVideo 生成视频（添加到任务队列）
func (a *App) GenerateVideo(req models.VideoGenerationRequest) models.VideoGenerationResponse {
	log.Printf("收到视频生成请求: prompt=%s, model=%s", req.Prompt, req.Model)

	// 检查服务是否已初始化
	if a.taskQueue == nil {
		log.Println("错误: 任务队列未初始化")
		return models.VideoGenerationResponse{
			Success: false,
			Error:   "视频生成服务未初始化，请先配置 API 密钥",
		}
	}

	// 验证提示词
	if req.Prompt == "" {
		log.Println("错误: 提示词为空")
		return models.VideoGenerationResponse{
			Success: false,
			Error:   "请输入视频描述提示词",
		}
	}

	// 设置默认值
	if req.Model == "" {
		req.Model = "veo-3.1-generate-preview"
	}
	if req.AspectRatio == "" {
		req.AspectRatio = "16:9"
	}
	if req.Resolution == "" {
		req.Resolution = "720p"
	}
	if req.DurationSec == 0 {
		req.DurationSec = 8
	}
	// 不设置 personGeneration 的默认值，让它保持空字符串
	// API 不支持 allow_all，应该留空或不传递

	log.Printf("添加任务到队列 - 模型: %s, 分辨率: %s, 时长: %d秒", req.Model, req.Resolution, req.DurationSec)

	// 添加任务到队列
	taskID := a.taskQueue.AddTask(req)

	log.Printf("任务已加入队列: %s", taskID)

	// 立即返回任务ID
	return models.VideoGenerationResponse{
		Success:       true,
		Message:       "任务已加入队列",
		OperationName: taskID,
	}
}

// GetTaskStatus 获取任务状态
func (a *App) GetTaskStatus(taskID string) map[string]interface{} {
	if a.taskQueue == nil {
		return map[string]interface{}{
			"success": false,
			"error":   "任务队列未初始化",
		}
	}

	task, exists := a.taskQueue.GetTask(taskID)
	if !exists {
		return map[string]interface{}{
			"success": false,
			"error":   "任务不存在",
		}
	}

	return map[string]interface{}{
		"success": true,
		"task": map[string]interface{}{
			"id":        task.ID,
			"status":    task.Status,
			"createdAt": task.CreatedAt,
			"updatedAt": task.UpdatedAt,
		},
	}
}

// GetAllTasks 获取所有任务
func (a *App) GetAllTasks() []map[string]interface{} {
	if a.taskQueue == nil {
		return []map[string]interface{}{}
	}

	tasks := a.taskQueue.GetAllTasks()
	result := make([]map[string]interface{}, 0, len(tasks))

	for _, task := range tasks {
		result = append(result, map[string]interface{}{
			"id":        task.ID,
			"prompt":    task.Request.Prompt,
			"status":    task.Status,
			"createdAt": task.CreatedAt,
			"updatedAt": task.UpdatedAt,
		})
	}

	return result
}

// CancelTask 取消任务
func (a *App) CancelTask(taskID string) error {
	if a.taskQueue == nil {
		return fmt.Errorf("任务队列未初始化")
	}

	return a.taskQueue.CancelTask(taskID)
}

// RemoveTask 移除任务
func (a *App) RemoveTask(taskID string) error {
	if a.taskQueue == nil {
		return fmt.Errorf("任务队列未初始化")
	}

	return a.taskQueue.RemoveTask(taskID)
}

// SelectImageFile 选择图片文件
func (a *App) SelectImageFile() (string, error) {
	log.Println("打开图片选择对话框...")
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择图片",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "图片文件 (*.png;*.jpg;*.jpeg;*.webp)",
				Pattern:     "*.png;*.jpg;*.jpeg;*.webp",
			},
		},
	})

	if err != nil {
		log.Printf("选择图片失败: %v", err)
		return "", err
	}

	log.Printf("已选择图片: %s", filePath)
	return filePath, nil
}

// SelectVideoFile 选择视频文件（用于视频扩展）
func (a *App) SelectVideoFile() (string, error) {
	log.Println("打开视频选择对话框...")
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择视频",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "视频文件 (*.mp4)",
				Pattern:     "*.mp4",
			},
		},
	})

	if err != nil {
		log.Printf("选择视频失败: %v", err)
		return "", err
	}

	log.Printf("已选择视频: %s", filePath)
	return filePath, nil
}

// SelectMultipleImages 选择多张图片（用于参考图片，最多3张）
func (a *App) SelectMultipleImages() ([]string, error) {
	log.Println("打开多图片选择对话框...")

	var selectedImages []string
	for i := 0; i < 3; i++ {
		filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
			Title: fmt.Sprintf("选择参考图片 %d/3 (点击取消结束选择)", i+1),
			Filters: []runtime.FileFilter{
				{
					DisplayName: "图片文件 (*.png;*.jpg;*.jpeg;*.webp)",
					Pattern:     "*.png;*.jpg;*.jpeg;*.webp",
				},
			},
		})

		if err != nil || filePath == "" {
			// 用户取消或出错，结束选择
			break
		}

		selectedImages = append(selectedImages, filePath)
		log.Printf("已选择参考图片 %d: %s", i+1, filePath)
	}

	if len(selectedImages) == 0 {
		return nil, fmt.Errorf("未选择任何图片")
	}

	log.Printf("共选择了 %d 张参考图片", len(selectedImages))
	return selectedImages, nil
}

// SelectSaveLocation 选择保存位置
func (a *App) SelectSaveLocation(defaultName string) (string, error) {
	filePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "保存视频",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{
				DisplayName: "视频文件 (*.mp4)",
				Pattern:     "*.mp4",
			},
		},
	})

	if err != nil {
		return "", err
	}

	return filePath, nil
}

// OpenVideoFolder 打开视频输出文件夹
func (a *App) OpenVideoFolder() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	outputDir := filepath.Join(homeDir, "Videos", "VeoGenerated")

	// 确保目录存在
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return err
	}

	log.Printf("打开文件夹: %s", outputDir)

	// 使用系统命令打开文件夹
	runtime.BrowserOpenURL(a.ctx, "file:///"+outputDir)
	return nil
}

// OpenLogFolder 打开日志文件夹
func (a *App) OpenLogFolder() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	logDir := filepath.Join(homeDir, ".veo-desktop", "logs")

	// 确保目录存在
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return err
	}

	log.Printf("打开日志文件夹: %s", logDir)

	// 使用系统命令打开文件夹
	runtime.BrowserOpenURL(a.ctx, "file:///"+logDir)
	return nil
}

// GetLogPath 获取当前日志文件路径
func (a *App) GetLogPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	logFileName := fmt.Sprintf("veo_%s.log", time.Now().Format("20060102"))
	return filepath.Join(homeDir, ".veo-desktop", "logs", logFileName)
}

// OpenVideoInExplorer 在文件资源管理器中打开视频文件
func (a *App) OpenVideoInExplorer(videoPath string) error {
	if videoPath == "" {
		return fmt.Errorf("视频路径为空")
	}

	// 检查文件是否存在
	if _, err := os.Stat(videoPath); os.IsNotExist(err) {
		return fmt.Errorf("视频文件不存在: %s", videoPath)
	}

	log.Printf("在资源管理器中打开视频: %s", videoPath)

	// 使用系统默认程序打开视频
	runtime.BrowserOpenURL(a.ctx, "file:///"+videoPath)
	return nil
}
