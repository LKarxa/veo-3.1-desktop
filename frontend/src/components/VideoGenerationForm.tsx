import { useState } from 'react';
import './VideoGenerationForm.css';

interface VideoGenerationFormProps {
  onGenerate: (params: any) => void;
  isGenerating: boolean;
  onSelectImage: () => Promise<string>;
}

function VideoGenerationForm({ onGenerate, isGenerating, onSelectImage }: VideoGenerationFormProps) {
  const [prompt, setPrompt] = useState('');
  const [negativePrompt, setNegativePrompt] = useState('');
  const [model, setModel] = useState('veo-3.1-generate-preview');
  const [aspectRatio, setAspectRatio] = useState('16:9');
  const [resolution, setResolution] = useState('720p');
  const [duration, setDuration] = useState(8);
  const [mode, setMode] = useState<'text' | 'image' | 'video-extend' | 'interpolation' | 'reference'>('text');
  
  // 文件路径
  const [imagePath, setImagePath] = useState('');
  const [videoPath, setVideoPath] = useState('');
  const [lastFramePath, setLastFramePath] = useState('');
  const [referenceImages, setReferenceImages] = useState<string[]>([]);
  
  // 高级选项
  const [seed, setSeed] = useState(0);
  const [personGeneration, setPersonGeneration] = useState('');  // 改为空字符串，不设置默认值
  const [showAdvanced, setShowAdvanced] = useState(false);

  const handleSelectImage = async () => {
    try {
      const path = await onSelectImage();
      if (path) {
        setImagePath(path);
      }
    } catch (error) {
      console.error('选择图片失败:', error);
    }
  };

  const handleSelectVideo = async () => {
    try {
      const { SelectVideoFile } = await import("../../wailsjs/go/main/App");
      const path = await SelectVideoFile();
      if (path) {
        setVideoPath(path);
      }
    } catch (error) {
      console.error('选择视频失败:', error);
    }
  };

  const handleSelectLastFrame = async () => {
    try {
      const path = await onSelectImage();
      if (path) {
        setLastFramePath(path);
      }
    } catch (error) {
      console.error('选择尾帧失败:', error);
    }
  };

  const handleSelectReferences = async () => {
    try {
      const { SelectMultipleImages } = await import("../../wailsjs/go/main/App");
      const paths = await SelectMultipleImages();
      if (paths && paths.length > 0) {
        setReferenceImages(paths);
      }
    } catch (error) {
      console.error('选择参考图片失败:', error);
    }
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!prompt.trim()) {
      alert('请输入视频描述');
      return;
    }

    // 根据模式验证必填项
    if (mode === 'image' && !imagePath) {
      alert('请选择起始图片');
      return;
    }
    if (mode === 'video-extend' && !videoPath) {
      alert('请选择要扩展的视频');
      return;
    }
    if (mode === 'interpolation' && (!imagePath || !lastFramePath)) {
      alert('请选择首帧和尾帧图片');
      return;
    }
    if (mode === 'reference' && referenceImages.length === 0) {
      alert('请至少选择1张参考图片（最多3张）');
      return;
    }

    onGenerate({
      prompt,
      negativePrompt,
      model,
      aspectRatio,
      resolution,
      durationSec: duration,
      imagePath: (mode === 'image' || mode === 'interpolation') ? imagePath : '',
      videoPath: mode === 'video-extend' ? videoPath : '',
      lastFramePath: mode === 'interpolation' ? lastFramePath : '',
      referenceImages: mode === 'reference' ? referenceImages : [],
      seed: seed > 0 ? seed : 0,
      personGeneration,
    });
  };

  const getModeDescription = () => {
    switch (mode) {
      case 'text':
        return '使用文字描述生成全新的视频';
      case 'image':
        return '从一张图片开始生成动画视频';
      case 'video-extend':
        return '扩展已生成的 Veo 视频，延长 7 秒（最多扩展 20 次）';
      case 'interpolation':
        return '指定首尾两帧，AI 生成中间的过渡动画';
      case 'reference':
        return '提供参考图片（人物/角色/产品），保持其在视频中的外观';
      default:
        return '';
    }
  };

  return (
    <div className="video-generation-form">
      <h2>📝 视频生成配置</h2>

      <form onSubmit={handleSubmit}>
        {/* 生成模式选择 */}
        <div className="mode-selector-grid">
          <button
            type="button"
            className={`mode-btn ${mode === 'text' ? 'active' : ''}`}
            onClick={() => setMode('text')}
            title="文本到视频"
          >
            📝 文本
          </button>
          <button
            type="button"
            className={`mode-btn ${mode === 'image' ? 'active' : ''}`}
            onClick={() => setMode('image')}
            title="图片到视频"
          >
            🖼️ 图片
          </button>
          <button
            type="button"
            className={`mode-btn ${mode === 'video-extend' ? 'active' : ''}`}
            onClick={() => setMode('video-extend')}
            title="视频扩展"
          >
            📹 扩展
          </button>
          <button
            type="button"
            className={`mode-btn ${mode === 'interpolation' ? 'active' : ''}`}
            onClick={() => setMode('interpolation')}
            title="首尾帧插值"
          >
            🎞️ 插值
          </button>
          <button
            type="button"
            className={`mode-btn ${mode === 'reference' ? 'active' : ''}`}
            onClick={() => setMode('reference')}
            title="参考图片引导"
          >
            🎨 参考
          </button>
        </div>

        <div className="mode-description">
          💡 {getModeDescription()}
        </div>

        {/* 文件上传区域 */}
        {mode === 'image' && (
          <div className="form-group">
            <label>起始图片 *</label>
            <div className="file-upload">
              <button type="button" onClick={handleSelectImage} className="btn btn-secondary" disabled={isGenerating}>
                {imagePath ? '✓ 已选择' : '选择图片'}
              </button>
              {imagePath && <span className="file-name">{imagePath.split('\\').pop()}</span>}
            </div>
          </div>
        )}

        {mode === 'video-extend' && (
          <div className="form-group">
            <label>要扩展的视频 * <span className="hint">（必须是 Veo 生成的视频，最长 141 秒）</span></label>
            <div className="file-upload">
              <button type="button" onClick={handleSelectVideo} className="btn btn-secondary" disabled={isGenerating}>
                {videoPath ? '✓ 已选择' : '选择视频'}
              </button>
              {videoPath && <span className="file-name">{videoPath.split('\\').pop()}</span>}
            </div>
          </div>
        )}

        {mode === 'interpolation' && (
          <>
            <div className="form-group">
              <label>首帧图片 *</label>
              <div className="file-upload">
                <button type="button" onClick={handleSelectImage} className="btn btn-secondary" disabled={isGenerating}>
                  {imagePath ? '✓ 已选择' : '选择首帧'}
                </button>
                {imagePath && <span className="file-name">{imagePath.split('\\').pop()}</span>}
              </div>
            </div>
            <div className="form-group">
              <label>尾帧图片 *</label>
              <div className="file-upload">
                <button type="button" onClick={handleSelectLastFrame} className="btn btn-secondary" disabled={isGenerating}>
                  {lastFramePath ? '✓ 已选择' : '选择尾帧'}
                </button>
                {lastFramePath && <span className="file-name">{lastFramePath.split('\\').pop()}</span>}
              </div>
            </div>
          </>
        )}

        {mode === 'reference' && (
          <div className="form-group">
            <label>参考图片 * <span className="hint">（1-3 张，用于保持人物/角色/产品外观）</span></label>
            <div className="file-upload">
              <button type="button" onClick={handleSelectReferences} className="btn btn-secondary" disabled={isGenerating}>
                {referenceImages.length > 0 ? `✓ 已选择 ${referenceImages.length} 张` : '选择参考图片'}
              </button>
              {referenceImages.length > 0 && (
                <div className="reference-list">
                  {referenceImages.map((img, idx) => (
                    <span key={idx} className="reference-item">{idx + 1}. {img.split('\\').pop()}</span>
                  ))}
                </div>
              )}
            </div>
          </div>
        )}

        {/* 提示词 */}
        <div className="form-group">
          <label htmlFor="prompt">
            视频描述 *
            <span className="label-hint">
              {mode === 'video-extend' ? '描述视频接下来的动作和场景' : '详细描述您想要生成的视频内容'}
            </span>
          </label>
          <textarea
            id="prompt"
            value={prompt}
            onChange={(e) => setPrompt(e.target.value)}
            placeholder={
              mode === 'text' ? "例如：A cinematic shot of a majestic lion walking in the savannah..." :
              mode === 'video-extend' ? "例如：The butterfly lands on a flower, and a puppy runs up..." :
              mode === 'interpolation' ? "例如：A ghostly woman slowly fades away from the swing..." :
              "例如：The woman walks confidently through the lagoon in the flamingo dress..."
            }
            disabled={isGenerating}
            rows={4}
          />
        </div>

        {/* 负面提示词 */}
        <div className="form-group">
          <label htmlFor="negativePrompt">
            负面提示词
            <span className="label-hint">描述不想出现的元素（不要用 "no" 或 "don't"）</span>
          </label>
          <input
            id="negativePrompt"
            type="text"
            value={negativePrompt}
            onChange={(e) => setNegativePrompt(e.target.value)}
            placeholder="例如：cartoon, drawing, low quality, blur"
            disabled={isGenerating}
          />
        </div>

        {/* 参数配置 */}
        <div className="params-grid">
          <div className="form-group">
            <label htmlFor="model">模型</label>
            <select id="model" value={model} onChange={(e) => setModel(e.target.value)} disabled={isGenerating}>
              <option value="veo-3.1-generate-preview">Veo 3.1 (标准)</option>
              <option value="veo-3.1-fast-generate-preview">Veo 3.1 Fast (快速)</option>
              <option value="veo-3.0-generate-001">Veo 3.0</option>
              <option value="veo-3.0-fast-generate-001">Veo 3.0 Fast</option>
            </select>
          </div>

          <div className="form-group">
            <label htmlFor="duration">时长</label>
            <select id="duration" value={duration} onChange={(e) => setDuration(Number(e.target.value))} disabled={isGenerating}>
              <option value={4}>4 秒</option>
              <option value={6}>6 秒</option>
              <option value={8}>8 秒</option>
            </select>
          </div>

          <div className="form-group">
            <label htmlFor="aspectRatio">宽高比</label>
            <select id="aspectRatio" value={aspectRatio} onChange={(e) => setAspectRatio(e.target.value)} disabled={isGenerating}>
              <option value="16:9">16:9 (横屏)</option>
              <option value="9:16">9:16 (竖屏)</option>
            </select>
          </div>

          <div className="form-group">
            <label htmlFor="resolution">分辨率</label>
            <select id="resolution" value={resolution} onChange={(e) => setResolution(e.target.value)} disabled={isGenerating}>
              <option value="720p">720p</option>
              <option value="1080p">1080p {duration !== 8 && '(仅8秒)'}</option>
            </select>
          </div>
        </div>

        {/* 高级选项 */}
        <div className="advanced-section">
          <button
            type="button"
            className="advanced-toggle"
            onClick={() => setShowAdvanced(!showAdvanced)}
          >
            {showAdvanced ? '▼' : '▶'} 高级选项
          </button>
          
          {showAdvanced && (
            <div className="advanced-options">
              <div className="form-group">
                <label htmlFor="seed">
                  种子值 (Seed)
                  <span className="label-hint">设置固定值以提高生成确定性（0 = 随机）</span>
                </label>
                <input
                  id="seed"
                  type="number"
                  value={seed}
                  onChange={(e) => setSeed(Number(e.target.value))}
                  placeholder="0"
                  min="0"
                  disabled={isGenerating}
                />
              </div>

              <div className="form-group">
                <label htmlFor="personGeneration">人物生成控制</label>
                <select
                  id="personGeneration"
                  value={personGeneration}
                  onChange={(e) => setPersonGeneration(e.target.value)}
                  disabled={isGenerating}
                >
                  <option value="allow_all">允许所有人物</option>
                  <option value="allow_adult">仅允许成年人</option>
                  <option value="dont_allow">不生成人物</option>
                </select>
              </div>
            </div>
          )}
        </div>

        {/* 生成按钮 */}
        <button
          type="submit"
          className="btn btn-generate"
          disabled={isGenerating || !prompt.trim()}
        >
          {isGenerating ? '⏳ 生成中...' : '🎬 开始生成'}
        </button>
      </form>
    </div>
  );
}

export default VideoGenerationForm;
