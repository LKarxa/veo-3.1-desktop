import { useState, useEffect } from 'react';
import './ApiKeyManager.css';
import { 
  GetAllAPIKeys, 
  GetAllAPIKeyGroups, 
  AddAPIKey, 
  RemoveAPIKey, 
  UpdateAPIKey,
  AddAPIKeyGroup,
  RemoveAPIKeyGroup,
  SetActiveAPIKeyGroup,
  GetActiveAPIKeyGroup
} from "../../wailsjs/go/main/App";

interface APIKey {
  id: string;
  key: string;
  name: string;
  groupId: string;
  proxyUrl: string;
  enabled: boolean;
  lastUsed: string;
  usageCount: number;
  createdAt: string;
}

interface APIKeyGroup {
  id: string;
  name: string;
  proxyUrl: string;
  description: string;
  keyCount: number;
  createdAt: string;
}

interface ApiKeyManagerProps {
  onClose: () => void;
}

function ApiKeyManager({ onClose }: ApiKeyManagerProps) {
  const [keys, setKeys] = useState<APIKey[]>([]);
  const [groups, setGroups] = useState<APIKeyGroup[]>([]);
  const [activeGroupId, setActiveGroupId] = useState<string>('');
  const [showAddKey, setShowAddKey] = useState(false);
  const [showAddGroup, setShowAddGroup] = useState(false);

  // 添加密钥表单
  const [newKey, setNewKey] = useState('');
  const [newKeyName, setNewKeyName] = useState('');
  const [newKeyGroup, setNewKeyGroup] = useState('');
  const [newKeyProxy, setNewKeyProxy] = useState('');

  // 添加组表单
  const [newGroupName, setNewGroupName] = useState('');
  const [newGroupProxy, setNewGroupProxy] = useState('');
  const [newGroupDesc, setNewGroupDesc] = useState('');

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      const [keysData, groupsData, activeGroup] = await Promise.all([
        GetAllAPIKeys(),
        GetAllAPIKeyGroups(),
        GetActiveAPIKeyGroup()
      ]);
      
      setKeys(keysData as APIKey[]);
      setGroups(groupsData as APIKeyGroup[]);
      setActiveGroupId(activeGroup);
    } catch (error) {
      console.error('加载数据失败:', error);
    }
  };

  const handleAddKey = async () => {
    if (!newKey || !newKeyName) {
      alert('请填写密钥和名称');
      return;
    }

    try {
      await AddAPIKey(newKey, newKeyName, newKeyGroup, newKeyProxy);
      setNewKey('');
      setNewKeyName('');
      setNewKeyGroup('');
      setNewKeyProxy('');
      setShowAddKey(false);
      await loadData();
      alert('密钥添加成功！');
    } catch (error) {
      alert('添加密钥失败: ' + error);
    }
  };

  const handleRemoveKey = async (keyId: string) => {
    if (!confirm('确定要删除这个密钥吗？')) return;

    try {
      await RemoveAPIKey(keyId);
      await loadData();
    } catch (error) {
      alert('删除密钥失败: ' + error);
    }
  };

  const handleToggleKey = async (keyId: string, enabled: boolean) => {
    try {
      await UpdateAPIKey(keyId, { enabled: !enabled });
      await loadData();
    } catch (error) {
      alert('更新密钥状态失败: ' + error);
    }
  };

  const handleAddGroup = async () => {
    if (!newGroupName) {
      alert('请填写组名称');
      return;
    }

    try {
      await AddAPIKeyGroup(newGroupName, newGroupProxy, newGroupDesc);
      setNewGroupName('');
      setNewGroupProxy('');
      setNewGroupDesc('');
      setShowAddGroup(false);
      await loadData();
      alert('密钥组添加成功！');
    } catch (error) {
      alert('添加密钥组失败: ' + error);
    }
  };

  const handleRemoveGroup = async (groupId: string) => {
    if (!confirm('确定要删除这个组吗？组内的密钥将移到未分组。')) return;

    try {
      await RemoveAPIKeyGroup(groupId);
      await loadData();
    } catch (error) {
      alert('删除组失败: ' + error);
    }
  };

  const handleSetActiveGroup = async (groupId: string) => {
    try {
      await SetActiveAPIKeyGroup(groupId);
      setActiveGroupId(groupId);
      alert('已切换活跃组');
    } catch (error) {
      alert('切换活跃组失败: ' + error);
    }
  };

  const getGroupName = (groupId: string) => {
    if (!groupId) return '未分组';
    const group = groups.find(g => g.id === groupId);
    return group ? group.name : '未知组';
  };

  return (
    <div className="api-key-manager">
      <div className="manager-header">
        <h2>🔑 API 密钥管理</h2>
        <button className="close-btn" onClick={onClose}>✕</button>
      </div>

      <div className="manager-content">
        {/* 密钥组管理 */}
        <section className="section">
          <div className="section-header">
            <h3>📁 密钥组</h3>
            <button className="btn-add" onClick={() => setShowAddGroup(true)}>
              ➕ 添加组
            </button>
          </div>

          {showAddGroup && (
            <div className="add-form">
              <input
                type="text"
                placeholder="组名称"
                value={newGroupName}
                onChange={(e) => setNewGroupName(e.target.value)}
              />
              <input
                type="text"
                placeholder="反代地址（可选，如：https://api.example.com）"
                value={newGroupProxy}
                onChange={(e) => setNewGroupProxy(e.target.value)}
              />
              <textarea
                placeholder="描述（可选）"
                value={newGroupDesc}
                onChange={(e) => setNewGroupDesc(e.target.value)}
                rows={2}
              />
              <div className="form-actions">
                <button className="btn btn-primary" onClick={handleAddGroup}>确定</button>
                <button className="btn btn-secondary" onClick={() => setShowAddGroup(false)}>取消</button>
              </div>
            </div>
          )}

          <div className="group-list">
            <div 
              className={`group-item ${activeGroupId === '' ? 'active' : ''}`}
              onClick={() => handleSetActiveGroup('')}
            >
              <div className="group-info">
                <span className="group-name">🌐 所有密钥（默认）</span>
                <span className="group-count">{keys.length} 个密钥</span>
              </div>
              {activeGroupId === '' && <span className="active-badge">活跃</span>}
            </div>

            {groups.map(group => (
              <div 
                key={group.id} 
                className={`group-item ${activeGroupId === group.id ? 'active' : ''}`}
              >
                <div className="group-info" onClick={() => handleSetActiveGroup(group.id)}>
                  <div>
                    <span className="group-name">{group.name}</span>
                    {group.proxyUrl && <span className="proxy-badge">🔄 反代</span>}
                  </div>
                  <span className="group-count">{group.keyCount} 个密钥</span>
                </div>
                {activeGroupId === group.id && <span className="active-badge">活跃</span>}
                <button 
                  className="btn-delete"
                  onClick={() => handleRemoveGroup(group.id)}
                  title="删除组"
                >
                  🗑️
                </button>
              </div>
            ))}
          </div>
        </section>

        {/* 密钥管理 */}
        <section className="section">
          <div className="section-header">
            <h3>🔐 API 密钥</h3>
            <button className="btn-add" onClick={() => setShowAddKey(true)}>
              ➕ 添加密钥
            </button>
          </div>

          {showAddKey && (
            <div className="add-form">
              <input
                type="text"
                placeholder="API 密钥"
                value={newKey}
                onChange={(e) => setNewKey(e.target.value)}
              />
              <input
                type="text"
                placeholder="名称/备注"
                value={newKeyName}
                onChange={(e) => setNewKeyName(e.target.value)}
              />
              <select 
                value={newKeyGroup} 
                onChange={(e) => setNewKeyGroup(e.target.value)}
              >
                <option value="">选择组（可选）</option>
                {groups.map(group => (
                  <option key={group.id} value={group.id}>{group.name}</option>
                ))}
              </select>
              <input
                type="text"
                placeholder="反代地址（可选）"
                value={newKeyProxy}
                onChange={(e) => setNewKeyProxy(e.target.value)}
              />
              <div className="form-actions">
                <button className="btn btn-primary" onClick={handleAddKey}>确定</button>
                <button className="btn btn-secondary" onClick={() => setShowAddKey(false)}>取消</button>
              </div>
            </div>
          )}

          <div className="key-list">
            {keys.length === 0 ? (
              <p className="empty-message">暂无密钥，请添加</p>
            ) : (
              keys.map(key => (
                <div key={key.id} className={`key-item ${!key.enabled ? 'disabled' : ''}`}>
                  <div className="key-main">
                    <div className="key-info">
                      <span className="key-name">{key.name}</span>
                      <span className="key-value">{key.key}</span>
                      <div className="key-meta">
                        <span className="key-group">📁 {getGroupName(key.groupId)}</span>
                        {key.proxyUrl && <span className="proxy-badge">🔄 {key.proxyUrl}</span>}
                        <span className="key-usage">使用 {key.usageCount} 次</span>
                      </div>
                    </div>
                    <div className="key-actions">
                      <button
                        className={`btn-toggle ${key.enabled ? 'enabled' : 'disabled'}`}
                        onClick={() => handleToggleKey(key.id, key.enabled)}
                        title={key.enabled ? '禁用' : '启用'}
                      >
                        {key.enabled ? '✓' : '✕'}
                      </button>
                      <button
                        className="btn-delete"
                        onClick={() => handleRemoveKey(key.id)}
                        title="删除"
                      >
                        🗑️
                      </button>
                    </div>
                  </div>
                </div>
              ))
            )}
          </div>
        </section>

        <div className="manager-info">
          <p>💡 <strong>提示：</strong></p>
          <ul>
            <li>密钥将自动保存到本地配置文件</li>
            <li>支持多密钥轮询，系统会自动切换使用</li>
            <li>可以为不同组设置不同的反代地址</li>
            <li>点击组名可以切换活跃组</li>
          </ul>
        </div>
      </div>
    </div>
  );
}

export default ApiKeyManager;
