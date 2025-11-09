package services

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"google.golang.org/genai"
)

// GeminiClient Gemini API 客户端
type GeminiClient struct {
	client *genai.Client
	ctx    context.Context
	mu     sync.Mutex
}

var (
	instance *GeminiClient
	once     sync.Once
	mu       sync.Mutex // 保护 instance 和 once 的互斥锁
)

// ResetInstance 重置单例（用于重新初始化客户端）
func ResetInstance() {
	mu.Lock()
	defer mu.Unlock()
	instance = nil
	once = sync.Once{}
}

// createHTTPClient 创建配置了代理的 HTTP 客户端
func createHTTPClient() *http.Client {
	// 创建自定义的 Transport，使用环境变量中的代理配置
	transport := &http.Transport{
		// 使用 http.ProxyFromEnvironment 自动读取环境变量
		Proxy: http.ProxyFromEnvironment,

		// 优化连接设置
		DialContext: (&net.Dialer{
			Timeout:   60 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,

		// TLS 配置
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: false,
		},

		// 连接池设置
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   30 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,

		// 允许 HTTP/2
		ForceAttemptHTTP2: true,
	}

	return &http.Client{
		Transport: transport,
		Timeout:   180 * time.Second, // 整体超时
	}
}

// DiagnoseNetworkIssue 诊断网络问题（仅在请求失败时调用）
func DiagnoseNetworkIssue() {
	log.Println("")
	log.Println("=== 开始网络诊断 ===")

	// 检查环境变量
	httpProxy := os.Getenv("HTTP_PROXY")
	httpsProxy := os.Getenv("HTTPS_PROXY")
	noProxy := os.Getenv("NO_PROXY")

	log.Println("1. 检查代理配置:")
	if httpProxy != "" {
		log.Printf("   ✓ HTTP_PROXY: %s", httpProxy)
	} else {
		log.Println("   ✗ HTTP_PROXY 未设置")
	}

	if httpsProxy != "" {
		log.Printf("   ✓ HTTPS_PROXY: %s", httpsProxy)
	} else {
		log.Println("   ✗ HTTPS_PROXY 未设置")
	}

	if noProxy != "" {
		log.Printf("   NO_PROXY: %s", noProxy)
	}

	// 测试代理连接
	if httpsProxy != "" || httpProxy != "" {
		log.Println("")
		log.Println("2. 测试代理服务器连接:")
		testProxyConnection(httpsProxy)
	} else {
		log.Println("")
		log.Println("2. ⚠ 未检测到代理配置")
		log.Println("   如果您使用 VPN，请确保:")
		log.Println("   • VPN 是全局代理模式（不是智能/PAC模式）")
		log.Println("   • 或者使用 Clash/V2Ray 并设置环境变量:")
		log.Println("     set HTTP_PROXY=http://127.0.0.1:7890")
		log.Println("     set HTTPS_PROXY=http://127.0.0.1:7890")
	}

	// 测试 Google API 连接
	log.Println("")
	log.Println("3. 测试 Google API 连接:")
	testGoogleConnection()

	log.Println("")
	log.Println("=== 诊断完成 ===")
	log.Println("")
}

// testProxyConnection 测试代理连接
func testProxyConnection(proxyURL string) {
	if proxyURL == "" {
		return
	}

	parsedURL, err := url.Parse(proxyURL)
	if err != nil {
		log.Printf("   ✗ 代理 URL 解析失败: %v", err)
		return
	}

	conn, err := net.DialTimeout("tcp", parsedURL.Host, 5*time.Second)
	if err != nil {
		log.Printf("   ✗ 无法连接到代理服务器: %v", err)
		return
	}
	conn.Close()
	log.Printf("   ✓ 代理服务器连接成功")
}

// testGoogleConnection 测试 Google API 连接
func testGoogleConnection() {
	// 测试 DNS
	addrs, err := net.LookupHost("generativelanguage.googleapis.com")
	if err != nil {
		log.Printf("   ✗ DNS 解析失败: %v", err)
		return
	}
	log.Printf("   ✓ DNS 解析成功: 共 %d 个 IP 地址", len(addrs))

	// 测试所有 IP 的 TCP 连接
	var lastError error
	successCount := 0

	for i, addr := range addrs {
		conn, err := net.DialTimeout("tcp", addr+":443", 5*time.Second)
		if err != nil {
			log.Printf("   ✗ [%d/%d] %s:443 连接失败: %v", i+1, len(addrs), addr, err)
			lastError = err
			continue
		}

		conn.Close()
		successCount++
		log.Printf("   ✓ [%d/%d] %s:443 连接成功", i+1, len(addrs), addr)

		// 找到一个可用的就够了
		if successCount >= 1 {
			log.Printf("   ✓ 找到 %d 个可用的 IP 地址", successCount)
			return
		}
	}

	// 所有 IP 都连接失败
	if successCount == 0 {
		log.Printf("   ✗ 所有 %d 个 IP 地址连接均失败", len(addrs))
		if lastError != nil {
			log.Printf("   错误: %v", lastError)
		}
	}
}

// GetWindowsSystemProxy 获取 Windows 系统代理设置（导出函数供外部使用）
func GetWindowsSystemProxy() string {
	// 尝试多种方式获取系统代理

	// 1. 首先检查环境变量
	if proxy := os.Getenv("HTTPS_PROXY"); proxy != "" {
		return proxy
	}
	if proxy := os.Getenv("HTTP_PROXY"); proxy != "" {
		return proxy
	}
	if proxy := os.Getenv("https_proxy"); proxy != "" {
		return proxy
	}
	if proxy := os.Getenv("http_proxy"); proxy != "" {
		return proxy
	}

	// 2. 尝试使用 WinHTTP 检测系统代理
	proxy := getWinHTTPProxy()
	if proxy != "" {
		return proxy
	}

	return ""
}

// getWinHTTPProxy 使用 WinHTTP API 获取系统代理设置
func getWinHTTPProxy() string {
	// 加载 winhttp.dll
	winhttp := syscall.NewLazyDLL("winhttp.dll")
	getIEProxyConfig := winhttp.NewProc("WinHttpGetIEProxyConfigForCurrentUser")

	// WINHTTP_CURRENT_USER_IE_PROXY_CONFIG 结构
	type WINHTTP_CURRENT_USER_IE_PROXY_CONFIG struct {
		fAutoDetect       int32
		lpszAutoConfigUrl *uint16
		lpszProxy         *uint16
		lpszProxyBypass   *uint16
	}

	var proxyConfig WINHTTP_CURRENT_USER_IE_PROXY_CONFIG

	ret, _, _ := getIEProxyConfig.Call(uintptr(unsafe.Pointer(&proxyConfig)))

	if ret != 0 && proxyConfig.lpszProxy != nil {
		// 转换为 Go 字符串
		proxy := syscall.UTF16ToString((*[1 << 16]uint16)(unsafe.Pointer(proxyConfig.lpszProxy))[:])

		// 清理内存（WinHTTP 分配的内存需要用 GlobalFree 释放）
		kernel32 := syscall.NewLazyDLL("kernel32.dll")
		globalFree := kernel32.NewProc("GlobalFree")
		if proxyConfig.lpszProxy != nil {
			globalFree.Call(uintptr(unsafe.Pointer(proxyConfig.lpszProxy)))
		}
		if proxyConfig.lpszAutoConfigUrl != nil {
			globalFree.Call(uintptr(unsafe.Pointer(proxyConfig.lpszAutoConfigUrl)))
		}
		if proxyConfig.lpszProxyBypass != nil {
			globalFree.Call(uintptr(unsafe.Pointer(proxyConfig.lpszProxyBypass)))
		}

		// 解析代理字符串（可能是 "http=proxy:port;https=proxy:port" 格式）
		if proxy != "" {
			// 如果包含 "https="，提取 https 代理
			if idx := len(proxy); idx > 0 {
				// 简单处理：如果有多个代理，取第一个
				if len(proxy) > 0 && proxy[0] != ';' {
					// 移除协议前缀（如果有）
					if len(proxy) > 7 && proxy[:7] == "http://" {
						return proxy
					} else if len(proxy) > 8 && proxy[:8] == "https://" {
						return proxy
					} else {
						// 没有协议前缀，添加 http://
						return "http://" + proxy
					}
				}
			}
		}
	}

	return ""
}

// GetGeminiClient 获取 Gemini 客户端单例
func GetGeminiClient(ctx context.Context) (*GeminiClient, error) {
	var err error
	once.Do(func() {
		apiKey := os.Getenv("GEMINI_API_KEY")
		if apiKey == "" {
			err = fmt.Errorf("GEMINI_API_KEY 环境变量未设置")
			return
		}

		// 创建配置了代理的 HTTP 客户端（使用环境变量中的代理配置）
		httpClient := createHTTPClient()

		// 配置 Gemini 客户端
		config := &genai.ClientConfig{
			APIKey:     apiKey,
			Backend:    genai.BackendGeminiAPI,
			HTTPClient: httpClient,
		}

		// 使用自定义配置创建 Gemini 客户端
		client, clientErr := genai.NewClient(ctx, config)
		if clientErr != nil {
			err = fmt.Errorf("创建 Gemini 客户端失败: %w", clientErr)
			return
		}

		instance = &GeminiClient{
			client: client,
			ctx:    ctx,
		}
	})

	if err != nil {
		return nil, err
	}

	if instance == nil {
		return nil, fmt.Errorf("客户端初始化失败")
	}

	return instance, nil
}

// Close 关闭客户端
func (gc *GeminiClient) Close() error {
	// genai.Client 没有 Close 方法，不需要手动关闭
	return nil
}

// GetClient 获取原始客户端
func (gc *GeminiClient) GetClient() *genai.Client {
	if gc == nil {
		return nil
	}
	return gc.client
}

// GetContext 获取上下文
func (gc *GeminiClient) GetContext() context.Context {
	if gc == nil {
		return context.Background()
	}
	return gc.ctx
}
