import { useState } from 'react';
import { SetAPIKey } from '../../wailsjs/go/main/App';
import './ApiKeySettings.css';

interface ApiKeySettingsProps {
  onApiKeySet: () => void;
  onCancel?: () => void;
}

function ApiKeySettings({ onApiKeySet, onCancel }: ApiKeySettingsProps) {
  const [apiKey, setApiKey] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!apiKey.trim()) {
      setError('请输入 API 密钥');
      return;
    }

    setIsLoading(true);
    setError('');

    try {
      await SetAPIKey(apiKey);
      onApiKeySet();
    } catch (err: any) {
      setError(err.toString());
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="api-key-settings">
      <div className="welcome-card">
        <div className="welcome-icon">🔑</div>
        <h2>{onCancel ? '更改 API 密钥' : '欢迎使用 Veo 3.1 Desktop'}</h2>
        <p className="welcome-desc">
          {onCancel ? '输入新的 API 密钥以更新配置' : '开始使用前，请先配置您的 Google Gemini API 密钥'}
        </p>

        <form onSubmit={handleSubmit} className="api-key-form">
          <div className="form-group">
            <label htmlFor="apiKey">API 密钥</label>
            <input
              id="apiKey"
              type="password"
              value={apiKey}
              onChange={(e) => setApiKey(e.target.value)}
              placeholder="输入您的 GEMINI_API_KEY"
              disabled={isLoading}
            />
          </div>

          {error && (
            <div className="error-message">
              ⚠️ {error}
            </div>
          )}

          <div className="button-group">
            <button 
              type="submit" 
              className="btn btn-submit"
              disabled={isLoading}
            >
              {isLoading ? '验证中...' : '保存并继续'}
            </button>
            {onCancel && (
              <button
                type="button"
                onClick={onCancel}
                className="btn btn-secondary"
                disabled={isLoading}
              >
                取消
              </button>
            )}
          </div>
        </form>

        {!onCancel && (
          <div className="help-text">
            <p>💡 <strong>如何获取 API 密钥？</strong></p>
            <ol>
              <li>访问 <a href="https://aistudio.google.com/apikey" target="_blank" rel="noopener noreferrer">Google AI Studio</a></li>
              <li>登录您的 Google 账户</li>
              <li>创建新的 API 密钥</li>
              <li>复制密钥并粘贴到上方输入框</li>
            </ol>
            <p className="note">注意：API 密钥将在本次会话中保存，不会存储到磁盘</p>
          </div>
        )}
      </div>
    </div>
  );
}

export default ApiKeySettings;
