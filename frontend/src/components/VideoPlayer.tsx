import { useState, useEffect } from 'react';
import './VideoPlayer.css';
import { GetVideoURL } from "../../wailsjs/go/main/App";

interface VideoPlayerProps {
  videoPath: string;
  onOpenFolder: () => Promise<any>;
}

function VideoPlayer({ videoPath, onOpenFolder }: VideoPlayerProps) {
  const [videoUrl, setVideoUrl] = useState<string>('');
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string>('');

  useEffect(() => {
    // 获取视频的本地服务器 URL
    const loadVideo = async () => {
      if (!videoPath) return;
      
      try {
        setLoading(true);
        setError('');
        const url = await GetVideoURL(videoPath);
        setVideoUrl(url);
        setLoading(false);
      } catch (err) {
        console.error('获取视频 URL 失败:', err);
        setError('加载视频失败: ' + err);
        setLoading(false);
      }
    };

    loadVideo();
  }, [videoPath]);

  const handleOpenFolder = async () => {
    try {
      await onOpenFolder();
    } catch (error) {
      console.error('打开文件夹失败:', error);
      alert('打开文件夹失败: ' + error);
    }
  };

  const handleVideoError = () => {
    setError('视频加载失败，请检查文件是否存在');
  };

  return (
    <div className="video-player">
      <div className="success-icon">🎉</div>
      <h3>视频生成成功！</h3>
      
      <div className="video-container">
        {loading && (
          <div className="video-loading">
            <div className="spinner-ring"></div>
            <p>正在加载视频...</p>
          </div>
        )}
        
        {error && (
          <div className="video-error">
            <p>⚠️ {error}</p>
          </div>
        )}
        
        {!loading && !error && videoUrl && (
          <video 
            controls 
            autoPlay
            src={videoUrl}
            className="video-element"
            onError={handleVideoError}
          >
            您的浏览器不支持视频播放
          </video>
        )}
      </div>
      
      <div className="video-info">
        <p className="video-path">
          <strong>保存位置：</strong>
          <span title={videoPath}>{videoPath}</span>
        </p>
      </div>
      
      <div className="video-actions">
        <button 
          onClick={handleOpenFolder}
          className="btn btn-secondary"
        >
          📁 打开文件夹
        </button>
      </div>
      
      <div className="tips-box">
        <p>💡 视频已自动保存到本地</p>
        <p className="tip-note">提示：您可以直接在应用内预览视频，支持播放控制和进度拖动</p>
      </div>
    </div>
  );
}

export default VideoPlayer;
