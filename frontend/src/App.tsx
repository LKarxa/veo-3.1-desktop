import { useState, useEffect } from 'react';
import './App.css';
import { CheckAPIKey, GenerateVideo, SelectImageFile, OpenVideoFolder, GetCurrentAPIKey, ClearAPIKey, OpenLogFolder } from "../wailsjs/go/main/App";
import ApiKeySettings from './components/ApiKeySettings';
import VideoGenerationForm from './components/VideoGenerationForm';
import VideoPlayer from './components/VideoPlayer';
import TaskQueue from './components/TaskQueue';
import ApiKeyManager from './components/ApiKeyManager';

function App() {
  const [hasApiKey, setHasApiKey] = useState(false);
  const [videoPath, setVideoPath] = useState<string>('');
  const [showSettings, setShowSettings] = useState(false);
  const [showKeyManager, setShowKeyManager] = useState(false);
  const [currentApiKey, setCurrentApiKey] = useState<string>('');

  useEffect(() => {
    // 检查 API 密钥
    CheckAPIKey().then((hasKey) => {
      setHasApiKey(hasKey);
      if (hasKey) {
        loadCurrentApiKey();
      }
    });
  }, []);

  const loadCurrentApiKey = async () => {
    try {
      const key = await GetCurrentAPIKey();
      setCurrentApiKey(key);
    } catch (error) {
      console.error('获取 API 密钥失败:', error);
    }
  };

  const handleGenerate = async (params: any) => {
    try {
      const response = await GenerateVideo(params);
      
      if (!response.success) {
        alert('生成失败: ' + response.error);
      } else {
        // 任务已加入队列，显示提示
        console.log('任务已加入队列:', response.operationName);
      }
    } catch (error) {
      console.error('生成视频出错:', error);
      alert('生成视频出错: ' + error);
    }
  };

  const handlePlayVideo = (path: string) => {
    setVideoPath(path);
  };

  const handleApiKeySet = () => {
    setHasApiKey(true);
    setShowSettings(false);
    loadCurrentApiKey();
  };

  const handleClearApiKey = async () => {
    if (confirm('确定要清除 API 密钥吗？这将需要重新配置。')) {
      try {
        await ClearAPIKey();
        setHasApiKey(false);
        setCurrentApiKey('');
        setShowSettings(false);
      } catch (error) {
        alert('清除 API 密钥失败: ' + error);
      }
    }
  };

  return (
    <div className="app-container">
      <header className="app-header">
        <h1>🎬 Veo 3.1 Desktop</h1>
        <p>AI 视频生成器 - 由 Google Gemini 驱动 | 支持多任务并发 | 多密钥轮询</p>
        {hasApiKey && (
          <div className="header-actions">
            <button 
              className="settings-btn log-btn"
              onClick={() => OpenLogFolder()}
              title="打开日志文件夹"
            >
              📋 日志
            </button>
            <button 
              className="settings-btn manager-btn"
              onClick={() => setShowKeyManager(true)}
              title="API 密钥管理"
            >
              🔑 密钥管理
            </button>
            <button 
              className="settings-btn"
              onClick={() => setShowSettings(!showSettings)}
              title="快速设置"
            >
              ⚙️ 快速设置
            </button>
          </div>
        )}
      </header>

      <main className="app-main">
        {!hasApiKey || showSettings ? (
          <div>
            <ApiKeySettings 
              onApiKeySet={handleApiKeySet}
              onCancel={hasApiKey ? () => setShowSettings(false) : undefined}
            />
            {hasApiKey && currentApiKey && (
              <div className="current-key-info">
                <p><strong>当前密钥:</strong> {currentApiKey}</p>
                <button onClick={() => setShowKeyManager(true)} className="btn btn-primary">
                  🔑 管理所有密钥
                </button>
              </div>
            )}
          </div>
        ) : (
          <div className="content-grid">
            <div className="left-panel">
              <VideoGenerationForm 
                onGenerate={handleGenerate}
                isGenerating={false}
                onSelectImage={SelectImageFile}
              />
            </div>

            <div className="right-panel">
              <div className="right-panel-content">
                {/* 任务队列 */}
                <TaskQueue onPlayVideo={handlePlayVideo} />

                {/* 视频预览 */}
                {videoPath && (
                  <div className="video-preview-section">
                    <h3 className="section-title">📺 视频预览</h3>
                    <VideoPlayer 
                      videoPath={videoPath}
                      onOpenFolder={OpenVideoFolder}
                    />
                  </div>
                )}

                {!videoPath && (
                  <div className="placeholder">
                    <div className="placeholder-icon">🎥</div>
                    <p>输入提示词开始生成视频</p>
                    <p className="placeholder-hint">
                      支持多任务并发，可同时生成多个视频
                    </p>
                  </div>
                )}
              </div>
            </div>
          </div>
        )}
      </main>

      {/* API 密钥管理器弹窗 */}
      {showKeyManager && (
        <ApiKeyManager onClose={() => {
          setShowKeyManager(false);
          loadCurrentApiKey();
          // 重新检查是否有可用密钥
          CheckAPIKey().then(setHasApiKey);
        }} />
      )}

      <footer className="app-footer">
        <p>Powered by Google Veo 3.1 API | Made with Wails | 支持多任务队列 + 多密钥轮询</p>
        <p className="footer-hint">💡 遇到问题？点击顶部 "📋 日志" 按钮查看日志文件，方便反馈 bug</p>
      </footer>
    </div>
  );
}

export default App;
