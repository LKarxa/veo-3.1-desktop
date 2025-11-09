import { useState, useEffect } from 'react';
import './TaskQueue.css';
import { GetAllTasks, CancelTask, RemoveTask } from "../../wailsjs/go/main/App";
import { EventsOn } from "../../wailsjs/runtime/runtime";

interface TaskStatus {
  status: string;
  progress: number;
  message: string;
  videoPath: string;
}

interface Task {
  id: string;
  prompt: string;
  status: TaskStatus;
  createdAt: string;
  updatedAt: string;
}

interface TaskQueueProps {
  onPlayVideo: (videoPath: string) => void;
}

function TaskQueue({ onPlayVideo }: TaskQueueProps) {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [expandedTasks, setExpandedTasks] = useState<Set<string>>(new Set());

  useEffect(() => {
    // 加载所有任务
    loadTasks();

    // 监听任务状态更新
    EventsOn('task:status', (data: any) => {
      console.log('任务状态更新:', data);
      updateTaskStatus(data.taskId, data.status);
    });

    // 定期刷新任务列表
    const interval = setInterval(() => {
      loadTasks();
    }, 5000);

    return () => clearInterval(interval);
  }, []);

  const loadTasks = async () => {
    try {
      const allTasks = await GetAllTasks();
      if (allTasks && allTasks.length > 0) {
        // 按创建时间排序：最新的在上面，最早的在下面
        const sortedTasks = (allTasks as Task[]).sort((a, b) => {
          return new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime();
        });
        setTasks(sortedTasks);
      }
    } catch (error) {
      console.error('加载任务列表失败:', error);
    }
  };

  const updateTaskStatus = (taskId: string, status: TaskStatus) => {
    setTasks(prev => {
      const updated = prev.map(task => 
        task.id === taskId ? { ...task, status, updatedAt: new Date().toISOString() } : task
      );
      // 保持排序：按创建时间降序
      return updated.sort((a, b) => 
        new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
      );
    });
  };

  const handleCancelTask = async (taskId: string) => {
    if (confirm('确定要取消这个任务吗？')) {
      try {
        await CancelTask(taskId);
        await loadTasks();
      } catch (error) {
        alert('取消任务失败: ' + error);
      }
    }
  };

  const handleRemoveTask = async (taskId: string) => {
    try {
      await RemoveTask(taskId);
      setTasks(prev => prev.filter(task => task.id !== taskId));
    } catch (error) {
      alert('移除任务失败: ' + error);
    }
  };

  const toggleTaskExpand = (taskId: string) => {
    setExpandedTasks(prev => {
      const newSet = new Set(prev);
      if (newSet.has(taskId)) {
        newSet.delete(taskId);
      } else {
        newSet.add(taskId);
      }
      return newSet;
    });
  };

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'queued':
        return '⏸️';
      case 'processing':
      case 'generating':
      case 'polling':
        return '⏳';
      case 'completed':
        return '✅';
      case 'error':
        return '❌';
      case 'cancelled':
        return '🚫';
      default:
        return '❓';
    }
  };

  const getStatusText = (status: string) => {
    switch (status) {
      case 'queued':
        return '队列中';
      case 'processing':
        return '处理中';
      case 'generating':
        return '生成中';
      case 'polling':
        return '生成中';
      case 'completed':
        return '已完成';
      case 'error':
        return '失败';
      case 'cancelled':
        return '已取消';
      default:
        return '未知';
    }
  };

  const formatTime = (dateStr: string) => {
    const date = new Date(dateStr);
    return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' });
  };

  if (tasks.length === 0) {
    return (
      <div className="task-queue empty">
        <p className="empty-message">📋 暂无任务</p>
      </div>
    );
  }

  return (
    <div className="task-queue">
      <div className="task-queue-header">
        <h3>🎬 任务队列</h3>
        <span className="task-count">{tasks.length} 个任务</span>
      </div>

      <div className="task-list">
        {tasks.map(task => (
          <div key={task.id} className={`task-item ${task.status.status}`}>
            <div className="task-header" onClick={() => toggleTaskExpand(task.id)}>
              <div className="task-icon">{getStatusIcon(task.status.status)}</div>
              <div className="task-info">
                <div className="task-prompt">{task.prompt.substring(0, 50)}{task.prompt.length > 50 ? '...' : ''}</div>
                <div className="task-meta">
                  <span className="task-status">{getStatusText(task.status.status)}</span>
                  <span className="task-time">{formatTime(task.updatedAt)}</span>
                </div>
              </div>
              <div className="task-expand">
                {expandedTasks.has(task.id) ? '▼' : '▶'}
              </div>
            </div>

            {expandedTasks.has(task.id) && (
              <div className="task-details">
                {(task.status.status === 'generating' || task.status.status === 'polling' || task.status.status === 'processing') && (
                  <div className="task-progress">
                    <div className="progress-bar-container">
                      <div 
                        className="progress-bar-fill"
                        style={{ width: `${task.status.progress}%` }}
                      />
                    </div>
                    <div className="progress-text">
                      {Math.round(task.status.progress)}% - {task.status.message}
                    </div>
                  </div>
                )}

                {task.status.status === 'completed' && task.status.videoPath && (
                  <div className="task-actions">
                    <button 
                      className="btn btn-primary btn-sm"
                      onClick={() => onPlayVideo(task.status.videoPath)}
                    >
                      ▶️ 播放视频
                    </button>
                    <button 
                      className="btn btn-secondary btn-sm"
                      onClick={() => handleRemoveTask(task.id)}
                    >
                      🗑️ 移除
                    </button>
                  </div>
                )}

                {(task.status.status === 'queued' || task.status.status === 'processing' || task.status.status === 'generating' || task.status.status === 'polling') && (
                  <div className="task-actions">
                    <button 
                      className="btn btn-danger btn-sm"
                      onClick={() => handleCancelTask(task.id)}
                    >
                      ⛔ 取消任务
                    </button>
                  </div>
                )}

                {(task.status.status === 'error' || task.status.status === 'cancelled') && (
                  <div className="task-actions">
                    <p className="error-message">{task.status.message}</p>
                    <button 
                      className="btn btn-secondary btn-sm"
                      onClick={() => handleRemoveTask(task.id)}
                    >
                      🗑️ 移除
                    </button>
                  </div>
                )}
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}

export default TaskQueue;
