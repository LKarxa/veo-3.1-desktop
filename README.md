# Veo 3.1 Desktop - AI 视频生成器

## 项目简介

这是一个基于 Wails 和 React + TypeScript 构建的桌面应用，用于通过 Google Gemini Veo 3.1 API 生成 AI 视频。

### 主要功能

- 🎬 **AI 视频生成**：通过文本提示词生成高质量视频
- 🔑 **API 密钥管理**：支持多密钥管理、分组管理和轮询策略
- 📋 **任务队列**：支持批量任务管理和并发控制
- 🖼️ **图片/视频输入**：支持图生视频、视频扩展等高级功能
- 🎨 **自定义参数**：支持分辨率、时长、宽高比等参数配置
- 📊 **实时进度**：实时显示生成进度和任务状态
- 🎥 **内置播放器**：本地视频服务器，支持视频预览和播放

## 技术栈

- **前端**：React 18 + TypeScript + Vite
- **后端**：Go + Wails v2
- **API**：Google Gemini Veo 3.1 API

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 16+
- Wails CLI v2

### 安装 Wails CLI

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

### 安装依赖

```bash
# 安装前端依赖
cd frontend
npm install
cd ..

# 安装 Go 依赖
go mod download
```

### 开发模式

在开发模式下运行应用（支持热重载）：

```bash
wails dev
```

这将启动一个 Vite 开发服务器，提供快速的前端热重载。同时你可以通过浏览器访问 http://localhost:34115 进行调试。

### 构建应用

构建生产版本的可执行文件：

```bash
wails build
```

构建完成后，可执行文件将位于 `build/bin/` 目录下。

## 配置说明

### API 密钥配置

首次运行应用时，需要配置 Google Gemini API 密钥：

1. 访问 [Google AI Studio](https://aistudio.google.com/app/apikey) 获取 API 密钥
2. 在应用的 "API 密钥管理" 界面添加密钥
3. 支持添加多个密钥并分组管理

### 代理配置

应用会自动检测 Windows 系统代理设置。你也可以：

- 设置环境变量：`HTTP_PROXY` 和 `HTTPS_PROXY`
- 为每个 API 密钥配置独立代理地址

### 视频输出目录

生成的视频默认保存在：
```
~/Videos/VeoGenerated/
```

### 日志文件位置

应用日志保存在：
```
~/.veo-desktop/logs/veo_YYYYMMDD.log
```

## 使用说明

### 基本视频生成

1. 在主界面输入视频描述提示词（中英文均可）
2. 选择模型、分辨率、时长等参数
3. 点击"生成视频"按钮
4. 在任务队列中查看生成进度
5. 完成后可直接在应用内预览或打开文件位置

### 高级功能

- **图生视频**：点击"选择图片"上传参考图片
- **视频扩展**：点击"选择视频"上传基础视频进行扩展
- **参考图片**：最多可添加 3 张参考图片
- **批量生成**：支持同时添加多个任务到队列

## 项目结构

```
.
├── main.go              # 应用入口
├── app.go               # 核心应用逻辑
├── models/              # 数据模型
│   ├── api_config.go
│   ├── video_request.go
│   └── video_response.go
├── services/            # 业务服务
│   ├── api_key_manager.go
│   ├── gemini_client.go
│   └── video_generator.go
├── frontend/            # 前端代码
│   └── src/
│       ├── App.tsx
│       └── components/  # React 组件
└── build/               # 构建输出目录
```

## 常见问题

### 1. API 密钥无效

- 确保从 [Google AI Studio](https://aistudio.google.com/app/apikey) 获取有效的 API 密钥
- 检查密钥是否已启用 Gemini API 访问权限

### 2. 视频生成失败

- 查看日志文件获取详细错误信息
- 确认提示词符合 Google 内容政策
- 检查 API 配额是否已用完

## 许可证

本项目仅供学习和研究使用。

## 致谢

- [Wails](https://wails.io/) - 跨平台桌面应用框架
- [Google Gemini](https://ai.google.dev/) - AI 模型和 API
- [React](https://react.dev/) - 前端框架
