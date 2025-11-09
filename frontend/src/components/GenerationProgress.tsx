import './GenerationProgress.css';

interface GenerationStatus {
  status: string;
  progress: number;
  message: string;
  videoPath: string;
}

interface GenerationProgressProps {
  status: GenerationStatus;
}

function GenerationProgress({ status }: GenerationProgressProps) {
  const getStatusIcon = () => {
    switch (status.status) {
      case 'generating':
        return '🚀';
      case 'polling':
        return '⏳';
      case 'completed':
        return '✅';
      case 'error':
        return '❌';
      default:
        return '⏳';
    }
  };

  const getStatusText = () => {
    switch (status.status) {
      case 'generating':
        return '正在提交请求';
      case 'polling':
        return '正在生成视频';
      case 'completed':
        return '生成完成';
      case 'error':
        return '生成失败';
      default:
        return '处理中';
    }
  };

  return (
    <div className="generation-progress">
      <div className="progress-icon">{getStatusIcon()}</div>
      
      <h3 className="progress-title">{getStatusText()}</h3>
      
      <div className="progress-bar-container">
        <div 
          className="progress-bar-fill"
          style={{ width: `${status.progress}%` }}
        />
      </div>
      
      <div className="progress-percentage">
        {Math.round(status.progress)}%
      </div>
      
      <p className="progress-message">{status.message}</p>
      
      {status.status === 'polling' && (
        <div className="progress-tips">
          <p>💡 <strong>温馨提示：</strong></p>
          <ul>
            <li>视频生成通常需要 11 秒 - 6 分钟</li>
            <li>请耐心等待，不要关闭窗口</li>
            <li>生成的视频会自动保存到本地</li>
          </ul>
        </div>
      )}
      
      {status.status === 'generating' && (
        <div className="spinner">
          <div className="spinner-ring"></div>
        </div>
      )}
    </div>
  );
}

export default GenerationProgress;
