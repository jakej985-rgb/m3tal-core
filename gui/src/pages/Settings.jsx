import { useState, useEffect, useCallback } from 'react';
import { api, getApiBase, getToken, setToken } from '../api';
import {
  IconSettings,
  IconLock,
  IconRefresh,
  IconCheck,
  IconCopy,
  IconPlugins,
  IconKey,
  IconTrash,
} from '../components/Icons';

// Catalog of API key permission scopes (mirrors core/state/permissions.go)
const API_KEY_SCOPES = [
  { id: '*', label: 'Full Access', description: 'Unrestricted access to every API endpoint' },
  { id: 'system:read', label: 'System Monitor (Read)', description: 'View metrics, health, processes, and specs' },
  { id: 'system:write', label: 'System Control (Write)', description: 'Kill processes and other system mutations' },
  { id: 'plugins:read', label: 'Plugins (Read)', description: 'List plugins, view settings, collect telemetry' },
  { id: 'plugins:write', label: 'Plugins (Write)', description: 'Install, start, stop, and configure plugins' },
  { id: 'settings:write', label: 'Settings & Repositories', description: 'Modify core settings and APT repositories' },
  { id: 'keys:manage', label: 'Manage API Keys', description: 'Create and revoke API keys' },
  { id: 'mesh:access', label: 'Mesh Fleet Access', description: 'Authenticate to mesh node telemetry endpoints' },
];

// Preset plugin-settings categories. The backend also sends `categories` and
// injects `category` on each section; these are fallbacks for older backends.
const FALLBACK_SETTINGS_CATEGORIES = [
  { id: 'containers', title: 'Containers' },
  { id: 'network', title: 'Network & Proxy' },
  { id: 'file-sharing', title: 'File Sharing' },
  { id: 'ai', title: 'AI & LLM' },
  { id: 'hardware', title: 'Hardware & Diagnostics' },
  { id: 'other', title: 'Other Plugins' },
];

const PRESET_PLUGIN_CATEGORY = {
  'docker-monitor': 'containers', docker: 'containers', 'm3tal-docker': 'containers',
  compose: 'containers', 'm3tal-compose': 'containers',
  'stack-orchestrator': 'containers', stacks: 'containers', 'm3tal-stacks': 'containers',
  mesh: 'network', 'm3tal-mesh': 'network', 'mesh-node': 'network', 'm3tal-mesh-node': 'network',
  'gluetun-vpn': 'network', vpn: 'network', 'm3tal-vpn': 'network',
  'traefik-gateway': 'network', traefik: 'network', 'm3tal-traefik': 'network',
  'samba-nfs': 'file-sharing', 'm3tal-samba-nfs': 'file-sharing',
  'ai-engine': 'ai', ai: 'ai', 'm3tal-ai': 'ai',
  'smart-disk': 'hardware', smart: 'hardware', 'm3tal-smart': 'hardware',
  'system-bench': 'hardware', bench: 'hardware', 'm3tal-bench': 'hardware',
};

const effectiveSectionCategory = (sec) =>
  sec.category || PRESET_PLUGIN_CATEGORY[sec.plugin] || 'other';

export default function Settings() {
  const [activeSection, setActiveSection] = useState('core_general');
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [toast, setToast] = useState(null);

  // Core settings state
  const [coreConfig, setCoreConfig] = useState({
    node_name: 'm3tal-node-01',
    poll_interval: 5,
    theme: 'dark',
    api_host: getApiBase(),
    api_token: getToken() === 'change_me_api_token' ? '' : getToken(),
  });

  // Plugin settings state
  const [pluginSections, setPluginSections] = useState([]);
  const [pluginConfigs, setPluginConfigs] = useState({});
  const [settingsCategories, setSettingsCategories] = useState([]);

  // UI state for password visibility
  const [showToken, setShowToken] = useState(false);
  const [showPasswordMap, setShowPasswordMap] = useState({});
  const [copiedHost, setCopiedHost] = useState(false);
  const [copiedToken, setCopiedToken] = useState(false);

  // Plugin Repositories state
  const [repositories, setRepositories] = useState({
    official: null,
    custom: [],
    packages: [],
    last_checked: null,
  });
  const [showAddRepoModal, setShowAddRepoModal] = useState(false);
  const [newRepoForm, setNewRepoForm] = useState({
    name: '',
    url: '',
    distribution: 'stable',
    component: 'main',
    key_url: '',
  });
  const [selectedChannel, setSelectedChannel] = useState('stable');

  // API Keys manager state
  const [apiKeys, setApiKeys] = useState([]);
  const [keyTab, setKeyTab] = useState('local'); // 'local' (This PC) or 'remote' (Other PCs & Apps)
  const [showAddKeyModal, setShowAddKeyModal] = useState(false);
  const [newKeyForm, setNewKeyForm] = useState({ name: '', token: '', target: '', permissions: ['*'] });
  const [createdKeyAlert, setCreatedKeyAlert] = useState(null);
  const [showKeyMap, setShowKeyMap] = useState({});
  const [copiedKeyMap, setCopiedKeyMap] = useState({});

  const showToast = (message, type = 'info') => {
    setToast({ message, type });
    setTimeout(() => {
      setToast(null);
    }, 4000);
  };

  const copyKeyToClipboard = (token, id) => {
    navigator.clipboard.writeText(token);
    setCopiedKeyMap((prev) => ({ ...prev, [id]: true }));
    showToast('API Key copied to clipboard', 'success');
    setTimeout(() => {
      setCopiedKeyMap((prev) => ({ ...prev, [id]: false }));
    }, 2000);
  };

  const loadApiKeys = useCallback(async () => {
    try {
      const res = await api.getApiKeys();
      if (res?.status !== 'success' || !Array.isArray(res.data)) return;
      setApiKeys(res.data);

      const defaultKey =
        res.data.find((k) => k.name === 'Default Key' && k.direction !== 'remote') ||
        res.data.find((k) => k.direction === 'local');
      if (!defaultKey?.token) return;

      setCoreConfig((prev) =>
        !prev.api_token || prev.api_token === 'change_me_api_token'
          ? { ...prev, api_token: defaultKey.token }
          : prev
      );
      const currentToken = getToken();
      if (!currentToken || currentToken === 'change_me_api_token') {
        setToken(defaultKey.token);
      }
    } catch (err) {
      console.error('Failed to load API keys:', err);
    }
  }, []);

  const handleCreateApiKey = async (e) => {
    if (e) e.preventDefault();
    const isRemote = keyTab === 'remote';
    if (!newKeyForm.name.trim()) {
      showToast('Application name is required', 'error');
      return;
    }
    if (isRemote && !newKeyForm.token.trim()) {
      showToast('Remote API keys require the token issued by the remote machine', 'error');
      return;
    }
    if (!isRemote && newKeyForm.permissions.length === 0) {
      showToast('Select at least one permission scope for this key', 'error');
      return;
    }
    setSaving(true);
    try {
      const payload = isRemote
        ? {
            direction: 'remote',
            token: newKeyForm.token.trim(),
            target: newKeyForm.target.trim(),
          }
        : {
            direction: 'local',
            permissions: newKeyForm.permissions.includes('*') ? ['*'] : newKeyForm.permissions,
          };
      const res = await api.createApiKey(newKeyForm.name.trim(), payload);
      if (res?.status === 'success' && res.data) {
        showToast(`API Key for "${res.data.name}" generated successfully.`, 'success');
        setCreatedKeyAlert(res.data);
        setNewKeyForm({ name: '', token: '', target: '', permissions: ['*'] });
        setShowAddKeyModal(false);
        loadApiKeys();
      } else {
        showToast(res?.error || 'Failed to generate API key', 'error');
      }
    } catch (err) {
      showToast(err.message || 'Error generating API key', 'error');
    } finally {
      setSaving(false);
    }
  };

  const handleDeleteApiKey = async (id, name) => {
    if (!window.confirm(`Are you sure you want to revoke the API key for "${name}"? Applications using this key will immediately lose access.`)) return;
    setSaving(true);
    try {
      const res = await api.deleteApiKey(id);
      if (res?.status === 'success') {
        showToast(`API key for "${name}" revoked.`, 'info');
        if (createdKeyAlert?.id === id) setCreatedKeyAlert(null);
        loadApiKeys();
      } else {
        showToast(res?.error || 'Failed to revoke API key', 'error');
      }
    } catch (err) {
      showToast(err.message || 'Error revoking API key', 'error');
    } finally {
      setSaving(false);
    }
  };

  const applyCoreSettings = useCallback((core) => {
    const currentToken = getToken();
    const fallbackToken = currentToken === 'change_me_api_token' ? '' : currentToken;
    const loadedToken = core.api_token || fallbackToken;
    setCoreConfig((prev) => ({
      ...prev,
      ...core,
      api_host: core.api_host || getApiBase(),
      api_token: loadedToken,
    }));
    if (core.api_token && (!currentToken || currentToken === 'change_me_api_token')) {
      setToken(core.api_token);
    }
  }, []);

  const loadAllSettings = useCallback(async () => {
    setLoading(true);
    try {
      const res = await api.getSettings();
      if (res?.status === 'success' && res.data) {
        if (res.data.core) {
          applyCoreSettings(res.data.core);
        }
        if (Array.isArray(res.data.sections)) {
          setPluginSections(res.data.sections);
        }
        if (Array.isArray(res.data.categories)) {
          setSettingsCategories(res.data.categories);
        }
        if (res.data.plugin_configs && typeof res.data.plugin_configs === 'object') {
          setPluginConfigs(res.data.plugin_configs);
        }
      } else {
        showToast(res?.error || 'Failed to load settings payload', 'error');
      }

      // Fetch APT Repositories
      try {
        const repoRes = await api.getRepositories();
        if (repoRes?.status === 'success' && repoRes.data) {
          setRepositories(repoRes.data);
          if (repoRes.data.official?.channel) {
            setSelectedChannel(repoRes.data.official.channel);
          }
        }
      } catch (repoErr) {
        console.error('Failed to load repositories', repoErr);
      }

      // Fetch API Keys
      await loadApiKeys();
    } catch (err) {
      showToast(err.message || 'Error connecting to settings service', 'error');
    } finally {
      setLoading(false);
    }
  }, [applyCoreSettings, loadApiKeys]);

  const handleRefreshRepositories = async () => {
    setSaving(true);
    try {
      const res = await api.refreshRepositories();
      if (res?.status === 'success' && res.data) {
        setRepositories((prev) => ({
          ...prev,
          packages: res.data.packages,
          last_checked: res.data.last_checked,
        }));
        showToast('APT repository cache refreshed and candidate versions updated.', 'success');
      } else {
        showToast(res?.error || 'Failed to refresh APT repositories', 'error');
      }
    } catch (err) {
      showToast(err.message || 'Error refreshing APT repositories', 'error');
    } finally {
      setSaving(false);
    }
  };

  const handleSaveCustomRepo = async (e) => {
    if (e) e.preventDefault();
    if (!newRepoForm.url) {
      showToast('Repository URL is required', 'error');
      return;
    }
    setSaving(true);
    try {
      const res = await api.saveRepository({
        ...newRepoForm,
        enabled: true,
      });
      if (res?.status === 'success') {
        showToast('Custom repository added successfully.', 'success');
        setShowAddRepoModal(false);
        setNewRepoForm({ name: '', url: '', distribution: 'stable', component: 'main', key_url: '' });
        const repoRes = await api.getRepositories();
        if (repoRes?.status === 'success' && repoRes.data) {
          setRepositories(repoRes.data);
        }
      } else {
        showToast(res?.error || 'Failed to save repository', 'error');
      }
    } catch (err) {
      showToast(err.message || 'Error saving custom repository', 'error');
    } finally {
      setSaving(false);
    }
  };

  const handleDeleteCustomRepo = async (id) => {
    if (!window.confirm('Are you sure you want to remove this repository?')) return;
    setSaving(true);
    try {
      const res = await api.deleteRepository(id);
      if (res?.status === 'success') {
        showToast('Repository removed.', 'info');
        const repoRes = await api.getRepositories();
        if (repoRes?.status === 'success' && repoRes.data) {
          setRepositories(repoRes.data);
        }
      } else {
        showToast(res?.error || 'Failed to delete repository', 'error');
      }
    } catch (err) {
      showToast(err.message || 'Error deleting repository', 'error');
    } finally {
      setSaving(false);
    }
  };

  useEffect(() => {
    loadAllSettings();
  }, [loadAllSettings]);

  // Handle saving Core Preferences
  const handleSaveCore = async (e) => {
    if (e) e.preventDefault();
    setSaving(true);
    try {
      // Synchronize client-side token first if modified
      if (coreConfig.api_token) {
        setToken(coreConfig.api_token);
      }

      const res = await api.saveCoreSettings(coreConfig);
      if (res?.status === 'success') {
        showToast('Core system preferences saved successfully.', 'success');
      } else {
        showToast(res?.error || 'Failed to save core preferences', 'error');
      }
    } catch (err) {
      showToast(err.message || 'Error saving core preferences', 'error');
    } finally {
      setSaving(false);
    }
  };

  // Handle saving specific Plugin settings
  const handleSavePlugin = async (pluginName) => {
    setSaving(true);
    try {
      const currentConfig = pluginConfigs[pluginName] || {};
      const res = await api.savePluginSettings(pluginName, currentConfig);
      if (res?.status === 'success') {
        showToast(`Settings for plugin "${pluginName}" saved and dispatched to daemon.`, 'success');
      } else {
        showToast(res?.error || `Failed to save settings for "${pluginName}"`, 'error');
      }
    } catch (err) {
      showToast(err.message || `Error saving settings for "${pluginName}"`, 'error');
    } finally {
      setSaving(false);
    }
  };

  // Handle field change in a plugin section
  const handlePluginFieldChange = (pluginName, fieldKey, value) => {
    setPluginConfigs((prev) => ({
      ...prev,
      [pluginName]: {
        ...(prev[pluginName] || {}),
        [fieldKey]: value,
      },
    }));
  };

  // Reset plugin settings to defaults
  const handleResetPluginDefaults = (section) => {
    const defaultVals = {};
    if (Array.isArray(section.fields)) {
      section.fields.forEach((f) => {
        if (f.default !== undefined) {
          defaultVals[f.key] = f.default;
        }
      });
    }
    setPluginConfigs((prev) => ({
      ...prev,
      [section.plugin]: defaultVals,
    }));
    showToast(`Restored default values for ${section.title}. Remember to save changes.`, 'info');
  };

  // Reset Dashboard grid layout
  const handleResetDashboardLayout = () => {
    try {
      localStorage.removeItem('m3tal_dashboard_layout_v1');
      showToast('Dashboard layout reset to default. Return to Dashboard to view.', 'success');
    } catch (err) {
      showToast('Failed to reset dashboard layout: ' + err.message, 'error');
    }
  };

  // Copy helper
  const copyToClipboard = (text, type) => {
    navigator.clipboard.writeText(text);
    if (type === 'host') {
      setCopiedHost(true);
      setTimeout(() => setCopiedHost(false), 2000);
    } else if (type === 'token') {
      setCopiedToken(true);
      setTimeout(() => setCopiedToken(false), 2000);
    }
  };

  // API keys split by direction: local = This PC (inbound), remote = Other PCs & Apps
  const localKeys = apiKeys.filter((k) => (k.direction || 'local') === 'local');
  const remoteKeys = apiKeys.filter((k) => k.direction === 'remote');
  const visibleKeys = keyTab === 'remote' ? remoteKeys : localKeys;

  // Group plugin settings sections into preset categories
  const categoriesToShow = settingsCategories.length > 0 ? settingsCategories : FALLBACK_SETTINGS_CATEGORIES;
  const sectionsByCategory = {};
  pluginSections.forEach((sec) => {
    const catId = effectiveSectionCategory(sec);
    if (!sectionsByCategory[catId]) sectionsByCategory[catId] = [];
    sectionsByCategory[catId].push(sec);
  });

  const toggleKeyPermission = (scopeId) => {
    setNewKeyForm((prev) => {
      let perms;
      if (scopeId === '*') {
        perms = prev.permissions.includes('*') ? [] : ['*'];
      } else {
        perms = prev.permissions.filter((p) => p !== '*');
        perms = perms.includes(scopeId) ? perms.filter((p) => p !== scopeId) : [...perms, scopeId];
      }
      return { ...prev, permissions: perms };
    });
  };

  return (
    <div className="w-full h-full flex flex-col space-y-6">
      {/* Top Banner / Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-[#30363d]">
        <div className="flex items-center gap-3">
          <div className="p-2.5 bg-emerald-950/60 border border-emerald-500/30 rounded-xl text-emerald-400 shadow-sm">
            <IconSettings className="w-6 h-6" />
          </div>
          <div>
            <h1 className="text-xl font-bold text-white tracking-wide flex items-center gap-2">
              System Settings & Configurations
            </h1>
            <p className="text-xs text-slate-400">
              Manage core preferences, API credentials, host maintenance, and external plugin options.
            </p>
          </div>
        </div>

        <div className="flex items-center gap-3">
          <button
            onClick={loadAllSettings}
            disabled={loading}
            className="px-3.5 py-1.5 rounded-lg border border-[#30363d] bg-[#161b22] hover:bg-[#21262d] text-slate-300 text-xs font-semibold flex items-center gap-2 transition-all"
          >
            <IconRefresh className={`w-3.5 h-3.5 ${loading ? 'animate-spin' : ''}`} />
            <span>Reload</span>
          </button>
        </div>
      </div>

      {/* Main Two-Pane Settings Layout */}
      <div className="flex-1 flex flex-col lg:flex-row gap-6 min-h-0">
        {/* Left Navigation Sidebar */}
        <div className="w-full lg:w-72 flex-shrink-0 flex flex-col gap-6">
          {/* Core Categories */}
          <div className="bg-[#161b22] border border-[#30363d] rounded-xl p-3">
            <div className="px-3 py-2 text-[11px] font-bold uppercase tracking-wider text-slate-400">
              Core Preferences
            </div>
            <div className="space-y-1">
              <button
                onClick={() => setActiveSection('core_general')}
                className={`w-full text-left px-3 py-2 rounded-lg text-xs font-semibold flex items-center gap-2.5 transition-all ${
                  activeSection === 'core_general'
                    ? 'bg-emerald-600 text-white shadow-sm'
                    : 'text-slate-300 hover:bg-[#21262d] hover:text-white'
                }`}
              >
                <IconSettings className="w-4 h-4 flex-shrink-0 text-emerald-400" />
                <span>General & Appearance</span>
              </button>

              <button
                onClick={() => setActiveSection('core_connection')}
                className={`w-full text-left px-3 py-2 rounded-lg text-xs font-semibold flex items-center gap-2.5 transition-all ${
                  activeSection === 'core_connection'
                    ? 'bg-emerald-600 text-white shadow-sm'
                    : 'text-slate-300 hover:bg-[#21262d] hover:text-white'
                }`}
              >
                <IconLock className="w-4 h-4 flex-shrink-0 text-cyan-400" />
                <span>Connection & Security</span>
              </button>

              <button
                onClick={() => setActiveSection('core_apikeys')}
                className={`w-full text-left px-3 py-2 rounded-lg text-xs font-semibold flex items-center justify-between gap-2.5 transition-all ${
                  activeSection === 'core_apikeys'
                    ? 'bg-emerald-600 text-white shadow-sm'
                    : 'text-slate-300 hover:bg-[#21262d] hover:text-white'
                }`}
              >
                <div className="flex items-center gap-2.5">
                  <IconKey className="w-4 h-4 flex-shrink-0 text-amber-300" />
                  <span>API Key Manager</span>
                </div>
                {apiKeys.length > 0 && (
                  <span className="text-[10px] px-1.5 py-0.5 rounded bg-[#0d1117] text-slate-300 border border-[#30363d]">
                    {localKeys.length + remoteKeys.length}
                  </span>
                )}
              </button>

              <button
                onClick={() => setActiveSection('core_repositories')}
                className={`w-full text-left px-3 py-2 rounded-lg text-xs font-semibold flex items-center gap-2.5 transition-all ${
                  activeSection === 'core_repositories'
                    ? 'bg-emerald-600 text-white shadow-sm'
                    : 'text-slate-300 hover:bg-[#21262d] hover:text-white'
                }`}
              >
                <IconPlugins className="w-4 h-4 flex-shrink-0 text-emerald-400" />
                <span>Plugin Repositories</span>
              </button>
            </div>
          </div>

          {/* Plugin Categories */}
          <div className="bg-[#161b22] border border-[#30363d] rounded-xl p-3">
            <div className="px-3 py-2 text-[11px] font-bold uppercase tracking-wider text-slate-400 flex items-center justify-between">
              <span>Plugin Settings</span>
              <span className="text-[10px] px-1.5 py-0.5 rounded bg-slate-800 text-slate-400 border border-slate-700">
                {pluginSections.length}
              </span>
            </div>
            <div className="space-y-1">
              {pluginSections.length === 0 ? (
                <div className="px-3 py-4 text-center text-xs text-slate-500 italic">
                  No plugins have registered settings sections yet.
                </div>
              ) : (
                (() => {
                  const knownIds = new Set(categoriesToShow.map((c) => c.id));
                  const extraCatIds = Object.keys(sectionsByCategory).filter((id) => !knownIds.has(id)).sort();
                  const orderedCategories = [
                    ...categoriesToShow.map((c) => ({ id: c.id, title: c.title })),
                    ...extraCatIds.map((id) => ({ id, title: id })),
                  ];
                  return orderedCategories.map((cat) => {
                    const secs = sectionsByCategory[cat.id];
                    if (!secs || secs.length === 0) return null;
                    return (
                      <div key={cat.id} className="pt-2 first:pt-0">
                        <div className="px-3 pb-1 text-[10px] font-bold uppercase tracking-wider text-slate-500">
                          {cat.title}
                        </div>
                        <div className="space-y-1">
                          {secs.map((sec) => {
                            const isSecActive = activeSection === `plugin_${sec.plugin}_${sec.id}`;
                            return (
                              <button
                                key={`${sec.plugin}_${sec.id}`}
                                onClick={() => setActiveSection(`plugin_${sec.plugin}_${sec.id}`)}
                                className={`w-full text-left px-3 py-2 rounded-lg text-xs font-semibold flex items-center justify-between transition-all ${
                                  isSecActive
                                    ? 'bg-emerald-600 text-white shadow-sm'
                                    : 'text-slate-300 hover:bg-[#21262d] hover:text-white'
                                }`}
                              >
                                <div className="flex items-center gap-2.5 truncate">
                                  <IconPlugins className="w-4 h-4 flex-shrink-0 text-cyan-400" />
                                  <span className="truncate">{sec.title || sec.id}</span>
                                </div>
                                <span className="text-[10px] uppercase font-mono px-1.5 py-0.5 rounded bg-slate-800/80 text-slate-400 border border-slate-700 flex-shrink-0">
                                  {sec.plugin}
                                </span>
                              </button>
                            );
                          })}
                        </div>
                      </div>
                    );
                  });
                })()
              )}
            </div>
          </div>
        </div>

        {/* Right Viewport Content */}
        <div className="flex-1 bg-[#161b22] border border-[#30363d] rounded-xl p-6 overflow-y-auto">
          {/* SECTION: Core General */}
          {activeSection === 'core_general' && (
            <div className="space-y-6 max-w-2xl">
              <div>
                <h2 className="text-lg font-bold text-white flex items-center gap-2">
                  <IconSettings className="w-5 h-5 text-emerald-400" />
                  General & Appearance
                </h2>
                <p className="text-xs text-slate-400 mt-1">
                  Configure local node identity, polling cadence, and dashboard layout states.
                </p>
              </div>

              <div className="space-y-4 pt-2">
                <div>
                  <label className="block text-xs font-semibold text-slate-300 mb-1.5">
                    Node Display Name
                  </label>
                  <input
                    type="text"
                    value={coreConfig.node_name || ''}
                    onChange={(e) => setCoreConfig({ ...coreConfig, node_name: e.target.value })}
                    className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-sm text-white focus:outline-none focus:border-emerald-500 font-mono"
                    placeholder="m3tal-node-01"
                  />
                  <p className="text-[11px] text-slate-500 mt-1">
                    Canonical identifier displayed on the main dashboard and multi-node federation peers.
                  </p>
                </div>

                <div>
                  <label className="block text-xs font-semibold text-slate-300 mb-1.5">
                    Telemetry Polling Interval (Seconds)
                  </label>
                  <input
                    type="number"
                    min="1"
                    max="60"
                    value={coreConfig.poll_interval || 5}
                    onChange={(e) =>
                      setCoreConfig({ ...coreConfig, poll_interval: parseInt(e.target.value, 10) || 5 })
                    }
                    className="w-32 bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-sm text-white focus:outline-none focus:border-emerald-500 font-mono"
                  />
                  <p className="text-[11px] text-slate-500 mt-1">
                    Frequency at which hardware metrics (CPU, RAM, GPU, Storage, Network) are queried (1–60s).
                  </p>
                </div>

                <div>
                  <label className="block text-xs font-semibold text-slate-300 mb-1.5">
                    UI Theme
                  </label>
                  <select
                    value={coreConfig.theme || 'dark'}
                    onChange={(e) => setCoreConfig({ ...coreConfig, theme: e.target.value })}
                    className="bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-sm text-white focus:outline-none focus:border-emerald-500"
                  >
                    <option value="dark">Dark Slate (Default)</option>
                    <option value="cyber">Midnight Cyber</option>
                    <option value="high-contrast">High Contrast</option>
                  </select>
                </div>

                <div className="pt-4 border-t border-[#30363d]">
                  <label className="block text-xs font-semibold text-slate-300 mb-1">
                    Dashboard Grid Layout
                  </label>
                  <p className="text-[11px] text-slate-500 mb-3">
                    If tiles have been rearranged or hidden, you can restore the factory 4-column layout.
                  </p>
                  <button
                    type="button"
                    onClick={handleResetDashboardLayout}
                    className="px-3.5 py-1.5 rounded-lg border border-[#30363d] bg-[#21262d] hover:bg-[#30363d] text-slate-300 text-xs font-semibold transition-colors"
                  >
                    Reset Dashboard Grid Layout
                  </button>
                </div>
              </div>

              <div className="pt-6 border-t border-[#30363d] flex items-center justify-end">
                <button
                  type="button"
                  onClick={handleSaveCore}
                  disabled={saving}
                  className="px-5 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs transition-all shadow-md shadow-emerald-900/30 flex items-center gap-2"
                >
                  {saving ? <IconRefresh className="w-3.5 h-3.5 animate-spin" /> : <IconCheck className="w-3.5 h-3.5" />}
                  <span>Save General Preferences</span>
                </button>
              </div>
            </div>
          )}

          {/* SECTION: Core Connection & Security */}
          {activeSection === 'core_connection' && (
            <div className="space-y-6 max-w-2xl">
              <div>
                <h2 className="text-lg font-bold text-white flex items-center gap-2">
                  <IconLock className="w-5 h-5 text-cyan-400" />
                  Connection & Security
                </h2>
                <p className="text-xs text-slate-400 mt-1">
                  Manage API endpoints, security authentication tokens, and gateway connectivity.
                </p>
              </div>

              <div className="space-y-4 pt-2">
                <div>
                  <label className="block text-xs font-semibold text-slate-300 mb-1.5">
                    Core API Host Base URL
                  </label>
                  <div className="flex items-center gap-2">
                    <input
                      type="text"
                      readOnly
                      value={coreConfig.api_host || getApiBase()}
                      className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-sm text-slate-400 font-mono focus:outline-none"
                    />
                    <button
                      type="button"
                      onClick={() => copyToClipboard(coreConfig.api_host || getApiBase(), 'host')}
                      className="p-2.5 rounded-lg border border-[#30363d] bg-[#21262d] hover:bg-[#30363d] text-slate-300 text-xs transition-colors"
                      title="Copy API Host"
                    >
                      {copiedHost ? <IconCheck className="w-4 h-4 text-emerald-400" /> : <IconCopy className="w-4 h-4" />}
                    </button>
                  </div>
                  <p className="text-[11px] text-slate-500 mt-1">
                    Configured via <code>/etc/m3tal/core.yaml</code> or environment variable <code>M3TAL_BIND_ADDR</code>.
                  </p>
                </div>

                <div>
                  <label className="block text-xs font-semibold text-slate-300 mb-1.5">
                    API Authentication Token
                  </label>
                  <div className="flex items-center gap-2">
                    <div className="relative w-full">
                      <input
                        type={showToken ? 'text' : 'password'}
                        value={coreConfig.api_token || ''}
                        onChange={(e) => setCoreConfig({ ...coreConfig, api_token: e.target.value })}
                        className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 pr-10 text-sm text-white font-mono focus:outline-none focus:border-emerald-500"
                        placeholder="Enter API Token..."
                      />
                      <button
                        type="button"
                        onClick={() => setShowToken(!showToken)}
                        className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white text-xs font-semibold"
                      >
                        {showToken ? 'Hide' : 'Show'}
                      </button>
                    </div>
                    <button
                      type="button"
                      onClick={() => copyToClipboard(coreConfig.api_token || '', 'token')}
                      className="p-2.5 rounded-lg border border-[#30363d] bg-[#21262d] hover:bg-[#30363d] text-slate-300 text-xs transition-colors"
                      title="Copy Token"
                    >
                      {copiedToken ? <IconCheck className="w-4 h-4 text-emerald-400" /> : <IconCopy className="w-4 h-4" />}
                    </button>
                  </div>
                  <p className="text-[11px] text-slate-500 mt-1">
                    Sent via <code>X-API-Token</code> HTTP header and WebSocket query parameter for authorized IPC calls.
                  </p>
                </div>

                <div className="p-4 bg-[#0d1117] border border-[#30363d] rounded-lg flex items-center justify-between">
                  <div className="flex items-center gap-3">
                    <div className="w-3 h-3 rounded-full bg-emerald-400 animate-pulse" />
                    <div>
                      <div className="text-xs font-semibold text-white">WebSocket Gateway Live</div>
                      <div className="text-[11px] text-slate-500 font-mono">
                        {getApiBase().replace(/^http/, 'ws')}/api/v2/ws
                      </div>
                    </div>
                  </div>
                  <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-emerald-950 text-emerald-400 border border-emerald-800">
                    Connected
                  </span>
                </div>
              </div>

              <div className="pt-6 border-t border-[#30363d] flex items-center justify-end">
                <button
                  type="button"
                  onClick={handleSaveCore}
                  disabled={saving}
                  className="px-5 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs transition-all shadow-md shadow-emerald-900/30 flex items-center gap-2"
                >
                  {saving ? <IconRefresh className="w-3.5 h-3.5 animate-spin" /> : <IconCheck className="w-3.5 h-3.5" />}
                  <span>Save Connection Settings</span>
                </button>
              </div>
            </div>
          )}

          {/* SECTION: Core API Keys Manager */}
          {activeSection === 'core_apikeys' && (
            <div className="space-y-6 max-w-3xl">
              <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
                <div>
                  <h2 className="text-lg font-bold text-white flex items-center gap-2">
                    <IconKey className="w-5 h-5 text-amber-300" />
                    API Key Manager
                  </h2>
                  <p className="text-xs text-slate-400 mt-1">
                    Manage API keys for this PC&apos;s services and credentials used to reach other machines (including Mesh Fleet).
                  </p>
                </div>
                <button
                  type="button"
                  onClick={() => setShowAddKeyModal(true)}
                  className="px-4 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs transition-all shadow-md shadow-emerald-900/30 flex items-center gap-2 self-start sm:self-auto"
                >
                  <IconKey className="w-4 h-4" />
                  <span>{keyTab === 'remote' ? 'Register Remote Key' : 'Generate New API Key'}</span>
                </button>
              </div>

              {/* Direction Tabs: This PC (local inbound) vs Other PCs & Apps (remote outbound) */}
              <div className="flex items-center gap-2 bg-[#0d1117] border border-[#30363d] p-1 rounded-lg w-fit">
                <button
                  type="button"
                  onClick={() => setKeyTab('local')}
                  className={`px-4 py-1.5 text-xs font-semibold rounded-md transition-colors ${
                    keyTab === 'local'
                      ? 'bg-emerald-600 text-white shadow-sm'
                      : 'text-slate-400 hover:text-white'
                  }`}
                >
                  This PC ({localKeys.length})
                </button>
                <button
                  type="button"
                  onClick={() => setKeyTab('remote')}
                  className={`px-4 py-1.5 text-xs font-semibold rounded-md transition-colors ${
                    keyTab === 'remote'
                      ? 'bg-emerald-600 text-white shadow-sm'
                      : 'text-slate-400 hover:text-white'
                  }`}
                >
                  Other PCs &amp; Apps ({remoteKeys.length})
                </button>
              </div>

              {keyTab === 'local' ? (
                <div className="p-4 bg-[#161b22] border border-[#30363d] rounded-xl flex items-start gap-3">
                  <IconLock className="w-5 h-5 text-cyan-400 flex-shrink-0 mt-0.5" />
                  <div className="text-xs text-slate-300 leading-relaxed">
                    <span className="font-semibold text-white">This PC keys: </span>
                    Authenticate anything accessing this machine&apos;s API — the dashboard, plugins, and mesh nodes. Keys are generated automatically using cryptographically secure random entropy; custom key strings cannot be entered manually. Each key can be scoped to specific API areas via permissions.
                  </div>
                </div>
              ) : (
                <div className="p-4 bg-[#161b22] border border-[#30363d] rounded-xl flex items-start gap-3">
                  <IconKey className="w-5 h-5 text-amber-300 flex-shrink-0 mt-0.5" />
                  <div className="text-xs text-slate-300 leading-relaxed">
                    <span className="font-semibold text-white">Remote credentials: </span>
                    Tokens issued by <em>other</em> machines or apps that this PC uses to reach their APIs (e.g. mesh peers, remote M3TAL nodes). Paste the token exactly as issued by the remote machine — it is stored for outbound use only and can never authenticate into this PC.
                  </div>
                </div>
              )}

              {/* Newly Created Key Flash Alert */}
              {createdKeyAlert && (
                <div className="p-4 bg-emerald-950/40 border border-emerald-500/40 rounded-xl space-y-2">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-bold text-emerald-400 flex items-center gap-2">
                      <IconCheck className="w-4 h-4 text-emerald-400" />
                      New API Key Generated: {createdKeyAlert.name}
                    </span>
                    <button
                      type="button"
                      onClick={() => setCreatedKeyAlert(null)}
                      className="text-slate-400 hover:text-white text-xs font-bold px-1.5 py-0.5"
                    >
                      ✕
                    </button>
                  </div>
                  <div className="flex items-center gap-2">
                    <input
                      type="text"
                      readOnly
                      value={createdKeyAlert.token}
                      className="w-full bg-[#0d1117] border border-emerald-500/40 rounded-lg px-3 py-2 text-xs font-mono text-emerald-300 select-all"
                    />
                    <button
                      type="button"
                      onClick={() => copyKeyToClipboard(createdKeyAlert.token, 'alert')}
                      className="px-3 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs flex items-center gap-1.5 flex-shrink-0"
                    >
                      {copiedKeyMap['alert'] ? <IconCheck className="w-4 h-4" /> : <IconCopy className="w-4 h-4" />}
                      <span>{copiedKeyMap['alert'] ? 'Copied' : 'Copy Key'}</span>
                    </button>
                  </div>
                  <p className="text-[11px] text-slate-400">
                    Make sure to copy your API key now. For your security, this key cannot be recovered if lost.
                  </p>
                </div>
              )}

              {/* Keys List */}
              <div className="bg-[#161b22] border border-[#30363d] rounded-xl overflow-hidden">
                <div className="px-4 py-3 border-b border-[#30363d] flex items-center justify-between">
                  <span className="text-xs font-bold uppercase tracking-wider text-slate-400">
                    {keyTab === 'remote' ? 'Remote Credentials' : 'Active API Keys'} ({visibleKeys.length})
                  </span>
                  <button
                    type="button"
                    onClick={loadApiKeys}
                    className="p-1 rounded text-slate-400 hover:text-slate-200 text-xs transition-colors"
                    title="Refresh keys"
                  >
                    <IconRefresh className="w-3.5 h-3.5" />
                  </button>
                </div>

                {visibleKeys.length === 0 ? (
                  <div className="p-8 text-center text-slate-500 text-xs">
                    {keyTab === 'remote'
                      ? 'No remote credentials registered. Use "Register Remote Key" to store a token issued by another machine.'
                      : 'No API keys found. Click "Generate New API Key" above to create one.'}
                  </div>
                ) : (
                  <div className="divide-y divide-[#30363d]">
                    {visibleKeys.map((key) => {
                      const isRevealed = !!showKeyMap[key.id];
                      const isCopied = !!copiedKeyMap[key.id];
                      return (
                        <div key={key.id} className="p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4 hover:bg-[#1c2128] transition-colors">
                          <div className="space-y-1.5 min-w-0">
                            <div className="flex items-center gap-2 flex-wrap">
                              <span className="text-sm font-semibold text-white truncate">{key.name}</span>
                              {key.name === 'Default Key' && key.direction !== 'remote' && (
                                <span className="text-[10px] px-1.5 py-0.5 rounded bg-cyan-950 text-cyan-400 border border-cyan-800 font-semibold">
                                  System Default
                                </span>
                              )}
                              {key.direction === 'remote' && (
                                <>
                                  <span className="text-[10px] px-1.5 py-0.5 rounded bg-violet-950 text-violet-300 border border-violet-800 font-semibold">
                                    Remote
                                  </span>
                                  {key.target && (
                                    <span className="text-[10px] px-1.5 py-0.5 rounded bg-slate-800 text-slate-300 border border-slate-700 font-mono">
                                      {key.target}
                                    </span>
                                  )}
                                </>
                              )}
                              {key.direction !== 'remote' && Array.isArray(key.permissions) && key.permissions.length > 0 && key.permissions[0] !== '*' && (
                                <span className="flex items-center gap-1 flex-wrap">
                                  {key.permissions.map((p) => (
                                    <span key={p} className="text-[10px] px-1.5 py-0.5 rounded bg-slate-800 text-slate-300 border border-slate-700 font-mono">
                                      {p}
                                    </span>
                                  ))}
                                </span>
                              )}
                              {key.direction !== 'remote' && (!Array.isArray(key.permissions) || key.permissions.length === 0 || key.permissions.includes('*')) && (
                                <span className="text-[10px] px-1.5 py-0.5 rounded bg-emerald-950 text-emerald-400 border border-emerald-800 font-semibold">
                                  Full Access
                                </span>
                              )}
                            </div>
                            <div className="flex items-center gap-2">
                              <span className="text-xs font-mono text-slate-300 bg-[#0d1117] border border-[#30363d] px-2 py-1 rounded select-all">
                                {isRevealed ? key.token : '••••••••••••••••••••••••••••••••'}
                              </span>
                              <button
                                type="button"
                                onClick={() => setShowKeyMap((prev) => ({ ...prev, [key.id]: !isRevealed }))}
                                className="text-[11px] text-slate-400 hover:text-slate-200 px-1 py-0.5"
                              >
                                {isRevealed ? 'Hide' : 'Reveal'}
                              </button>
                              <button
                                type="button"
                                onClick={() => copyKeyToClipboard(key.token, key.id)}
                                className="p-1 text-slate-400 hover:text-white"
                                title="Copy API key"
                              >
                                {isCopied ? <IconCheck className="w-3.5 h-3.5 text-emerald-400" /> : <IconCopy className="w-3.5 h-3.5" />}
                              </button>
                            </div>
                            <div className="flex items-center gap-4 text-[11px] text-slate-500">
                              <span>Created: {key.created_at || 'Recently'}</span>
                              {key.last_used_at && <span>Last used: {key.last_used_at}</span>}
                            </div>
                          </div>
                          <div className="flex items-center gap-2 self-end sm:self-center">
                            <button
                              type="button"
                              onClick={() => handleDeleteApiKey(key.id, key.name)}
                              disabled={saving}
                              className="p-2 rounded-lg border border-rose-900/40 bg-rose-950/20 hover:bg-rose-900/40 text-rose-400 text-xs transition-colors"
                              title="Revoke API Key"
                            >
                              <IconTrash className="w-4 h-4" />
                            </button>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                )}
              </div>
            </div>
          )}

          {/* SECTION 4: Plugin Repositories */}
          {activeSection === 'core_repositories' && (
            <div className="space-y-6 max-w-4xl">
              <div>
                <h2 className="text-lg font-bold text-white flex items-center gap-2">
                  <IconPlugins className="w-5 h-5 text-emerald-400" />
                  <span>Plugin Repositories & APT Keyrings</span>
                </h2>
                <p className="text-xs text-slate-400 mt-1">
                  Manage APT distribution sources for external plugins, inspect candidate versions directly from keyrings, and poll for live updates.
                </p>
              </div>

              {/* Official Repository Card */}
              <div className="bg-[#161b22] border border-[#30363d] rounded-xl p-5 space-y-4">
                <div className="flex items-start justify-between">
                  <div>
                    <div className="flex items-center gap-2">
                      <span className="text-sm font-bold text-white">Official M3TAL APT Keyring</span>
                      <span className="text-[10px] px-2 py-0.5 rounded-full font-mono font-bold bg-emerald-950/70 text-emerald-400 border border-emerald-800">
                        OFFICIAL
                      </span>
                      {repositories.official?.keyring_valid && (
                        <span className="text-[10px] px-2 py-0.5 rounded-full font-mono font-bold bg-cyan-950/70 text-cyan-400 border border-cyan-800 flex items-center gap-1">
                          <IconCheck className="w-3 h-3" /> GPG SIGNED
                        </span>
                      )}
                    </div>
                    <p className="text-xs text-slate-400 mt-1 font-mono">
                      {repositories.official?.url || 'https://jakej985-rgb.github.io/m3tal-apt-key'}
                    </p>
                  </div>
                  <button
                    onClick={handleRefreshRepositories}
                    disabled={saving}
                    className="px-3.5 py-2 text-xs font-semibold rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white transition-colors flex items-center gap-1.5 shadow-sm"
                  >
                    <IconRefresh className={`w-3.5 h-3.5 ${saving ? 'animate-spin' : ''}`} />
                    <span>{saving ? 'Checking APT...' : 'Check for Updates Now'}</span>
                  </button>
                </div>

                <div className="grid grid-cols-1 md:grid-cols-3 gap-3 pt-2 text-xs">
                  <div className="bg-[#0d1117] border border-[#30363d] p-3 rounded-lg">
                    <span className="text-slate-500 text-[11px] block font-medium">Release Channel</span>
                    <div className="mt-1.5 flex items-center gap-2">
                      <button
                        onClick={() => setSelectedChannel('stable')}
                        className={`px-2.5 py-1 rounded text-[11px] font-semibold transition-all ${
                          selectedChannel === 'stable'
                            ? 'bg-emerald-600 text-white shadow-sm'
                            : 'bg-[#21262d] text-slate-400 hover:text-white'
                        }`}
                      >
                        Stable
                      </button>
                      <button
                        onClick={() => setSelectedChannel('beta')}
                        className={`px-2.5 py-1 rounded text-[11px] font-semibold transition-all ${
                          selectedChannel === 'beta'
                            ? 'bg-amber-600 text-white shadow-sm'
                            : 'bg-[#21262d] text-slate-400 hover:text-white'
                        }`}
                      >
                        Beta / Testing
                      </button>
                    </div>
                  </div>

                  <div className="bg-[#0d1117] border border-[#30363d] p-3 rounded-lg">
                    <span className="text-slate-500 text-[11px] block font-medium">Sources List Entry</span>
                    <span className="mt-1 font-mono text-slate-300 block truncate" title={repositories.official?.sources_path || '/etc/apt/sources.list.d/m3tal.list'}>
                      {repositories.official?.sources_path || '/etc/apt/sources.list.d/m3tal.list'}
                    </span>
                  </div>

                  <div className="bg-[#0d1117] border border-[#30363d] p-3 rounded-lg">
                    <span className="text-slate-500 text-[11px] block font-medium">GPG Keyring File</span>
                    <span className="mt-1 font-mono text-slate-300 block truncate" title={repositories.official?.keyring_path || '/etc/apt/keyrings/m3tal-archive-keyring.gpg'}>
                      {repositories.official?.keyring_path || '/etc/apt/keyrings/m3tal-archive-keyring.gpg'}
                    </span>
                  </div>
                </div>
              </div>

              {/* Discovered Candidate Packages Table */}
              <div className="bg-[#161b22] border border-[#30363d] rounded-xl overflow-hidden">
                <div className="p-4 border-b border-[#30363d] flex items-center justify-between">
                  <div>
                    <h3 className="text-sm font-semibold text-white">Discovered Plugin Packages in APT Keyring</h3>
                    <p className="text-xs text-slate-400 mt-0.5">
                      Live candidate and installed versions reported by local APT cache
                    </p>
                  </div>
                  <span className="text-[11px] font-mono px-2 py-0.5 rounded bg-[#21262d] text-slate-400 border border-[#30363d]">
                    {repositories.packages?.length || 0} packages
                  </span>
                </div>

                {(!repositories.packages || repositories.packages.length === 0) ? (
                  <div className="p-8 text-center text-xs text-slate-500">
                    No plugin packages indexed yet. Click &quot;Check for Updates Now&quot; to query the APT cache.
                  </div>
                ) : (
                  <div className="divide-y divide-[#30363d] overflow-x-auto">
                    <table className="w-full text-left text-xs">
                      <thead className="bg-[#0d1117] text-slate-400 uppercase text-[10px] tracking-wider font-semibold">
                        <tr>
                          <th className="p-3">Package Name</th>
                          <th className="p-3">Candidate (Available)</th>
                          <th className="p-3">Installed</th>
                          <th className="p-3">Status</th>
                          <th className="p-3">Source Repository</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-[#30363d]">
                        {repositories.packages.map((pkg) => (
                          <tr key={pkg.package_name} className="hover:bg-[#1f242c] transition-colors">
                            <td className="p-3 font-mono font-medium text-slate-200">
                              {pkg.package_name}
                            </td>
                            <td className="p-3 font-mono font-bold text-emerald-400">
                              {pkg.candidate_version ? `v${pkg.candidate_version}` : '—'}
                            </td>
                            <td className="p-3 font-mono text-slate-300">
                              {pkg.installed_version ? `v${pkg.installed_version}` : <span className="text-slate-500 italic">Not installed</span>}
                            </td>
                            <td className="p-3">
                              {pkg.status === 'installed' ? (
                                <span className="px-2 py-0.5 rounded-full text-[10px] font-mono font-bold bg-emerald-950 text-emerald-400 border border-emerald-800">
                                  UP TO DATE
                                </span>
                              ) : pkg.candidate_version ? (
                                <span className="px-2 py-0.5 rounded-full text-[10px] font-mono font-bold bg-cyan-950 text-cyan-400 border border-cyan-800">
                                  AVAILABLE
                                </span>
                              ) : (
                                <span className="px-2 py-0.5 rounded-full text-[10px] font-mono font-bold bg-slate-800 text-slate-400 border border-slate-700">
                                  PLANNED
                                </span>
                              )}
                            </td>
                            <td className="p-3 font-mono text-slate-500 text-[11px] truncate max-w-xs">
                              {pkg.repository_url || 'https://jakej985-rgb.github.io/m3tal-apt-key'}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </div>

              {/* Custom Repositories Card */}
              <div className="bg-[#161b22] border border-[#30363d] rounded-xl p-5 space-y-4">
                <div className="flex items-center justify-between">
                  <div>
                    <h3 className="text-sm font-semibold text-white">Custom & Community Repositories</h3>
                    <p className="text-xs text-slate-400 mt-0.5">
                      Add third-party or internal plugin repositories to discover additional plugins
                    </p>
                  </div>
                  <button
                    onClick={() => setShowAddRepoModal(true)}
                    className="px-3 py-1.5 text-xs font-semibold rounded-lg bg-[#21262d] hover:bg-[#30363d] text-emerald-400 border border-[#30363d] transition-colors"
                  >
                    + Add Custom Repository
                  </button>
                </div>

                {(!repositories.custom || repositories.custom.length === 0) ? (
                  <div className="p-6 text-center text-xs text-slate-500 border border-dashed border-[#30363d] rounded-lg">
                    No custom repositories configured. M3TAL will discover plugins exclusively from the official keyring.
                  </div>
                ) : (
                  <div className="space-y-2">
                    {repositories.custom.map((repo) => (
                      <div key={repo.id} className="p-3 bg-[#0d1117] border border-[#30363d] rounded-lg flex items-center justify-between">
                        <div>
                          <div className="text-xs font-bold text-white">{repo.name || repo.id}</div>
                          <div className="text-[11px] font-mono text-slate-400 mt-0.5">{repo.url} ({repo.distribution} {repo.component})</div>
                        </div>
                        <button
                          onClick={() => handleDeleteCustomRepo(repo.id)}
                          className="px-2.5 py-1 text-xs text-rose-400 hover:text-rose-300 hover:bg-rose-950/40 rounded border border-rose-900/50 transition-colors"
                        >
                          Remove
                        </button>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            </div>
          )}

          {/* DYNAMIC SECTION: Plugin Preferences */}
          {activeSection.startsWith('plugin_') && (() => {
            const sec = pluginSections.find((s) => `plugin_${s.plugin}_${s.id}` === activeSection);
            if (!sec) {
              return (
                <div className="text-center py-12 text-slate-500 text-xs">
                  Plugin section not found or plugin was removed.
                </div>
              );
            }

            const currentConfig = pluginConfigs[sec.plugin] || {};

            return (
              <div className="space-y-6 max-w-2xl">
                <div>
                  <div className="flex items-center gap-2">
                    <h2 className="text-lg font-bold text-white">{sec.title || sec.id}</h2>
                    <span className="text-[10px] uppercase font-mono px-2 py-0.5 rounded bg-slate-800 text-slate-400 border border-slate-700">
                      Plugin: {sec.plugin}
                    </span>
                  </div>
                  {sec.description && (
                    <p className="text-xs text-slate-400 mt-1">{sec.description}</p>
                  )}
                </div>

                <div className="space-y-5 pt-2">
                  {Array.isArray(sec.fields) && sec.fields.map((field) => {
                    const rawVal = currentConfig[field.key];
                    const val = rawVal !== undefined ? rawVal : (field.default !== undefined ? field.default : '');
                    const isPasswordType = field.type === 'password';
                    const passKey = `${sec.plugin}_${field.key}`;
                    const isPassVisible = showPasswordMap[passKey];

                    return (
                      <div key={field.key} className="space-y-1.5">
                        <div className="flex items-center justify-between">
                          <label className="text-xs font-semibold text-slate-300">
                            {field.label || field.key}
                          </label>
                          <span className="text-[10px] text-slate-500 font-mono">
                            {field.key}
                          </span>
                        </div>

                        {/* Text / String */}
                        {field.type === 'text' && (
                          <input
                            type="text"
                            value={val}
                            onChange={(e) => handlePluginFieldChange(sec.plugin, field.key, e.target.value)}
                            className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-sm text-white font-mono focus:outline-none focus:border-emerald-500"
                          />
                        )}

                        {/* Password */}
                        {isPasswordType && (
                          <div className="relative w-full">
                            <input
                              type={isPassVisible ? 'text' : 'password'}
                              value={val}
                              onChange={(e) => handlePluginFieldChange(sec.plugin, field.key, e.target.value)}
                              className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 pr-12 text-sm text-white font-mono focus:outline-none focus:border-emerald-500"
                            />
                            <button
                              type="button"
                              onClick={() =>
                                setShowPasswordMap((prev) => ({ ...prev, [passKey]: !prev[passKey] }))
                              }
                              className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white text-xs font-semibold"
                            >
                              {isPassVisible ? 'Hide' : 'Show'}
                            </button>
                          </div>
                        )}

                        {/* Number */}
                        {field.type === 'number' && (
                          <input
                            type="number"
                            value={val}
                            onChange={(e) =>
                              handlePluginFieldChange(sec.plugin, field.key, parseFloat(e.target.value) || 0)
                            }
                            className="w-36 bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-sm text-white font-mono focus:outline-none focus:border-emerald-500"
                          />
                        )}

                        {/* Boolean Toggle */}
                        {field.type === 'boolean' && (
                          <div className="flex items-center gap-3 pt-1">
                            <button
                              type="button"
                              role="switch"
                              aria-checked={Boolean(val)}
                              onClick={() => handlePluginFieldChange(sec.plugin, field.key, !val)}
                              className={`relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none ${
                                val ? 'bg-emerald-600' : 'bg-slate-700'
                              }`}
                            >
                              <span
                                className={`pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out ${
                                  val ? 'translate-x-5' : 'translate-x-0'
                                }`}
                              />
                            </button>
                            <span className="text-xs text-slate-400">
                              {val ? 'Enabled' : 'Disabled'}
                            </span>
                          </div>
                        )}

                        {/* Select Dropdown */}
                        {field.type === 'select' && (
                          <select
                            value={val}
                            onChange={(e) => handlePluginFieldChange(sec.plugin, field.key, e.target.value)}
                            className="bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-sm text-white focus:outline-none focus:border-emerald-500"
                          >
                            {Array.isArray(field.options) &&
                              field.options.map((opt) => (
                                <option key={opt.value} value={opt.value}>
                                  {opt.label || opt.value}
                                </option>
                              ))}
                          </select>
                        )}

                        {field.description && (
                          <p className="text-[11px] text-slate-500 mt-1">{field.description}</p>
                        )}
                      </div>
                    );
                  })}
                </div>

                <div className="pt-6 border-t border-[#30363d] flex items-center justify-between">
                  <button
                    type="button"
                    onClick={() => handleResetPluginDefaults(sec)}
                    className="px-3.5 py-1.5 rounded-lg border border-[#30363d] bg-[#21262d] hover:bg-[#30363d] text-slate-300 text-xs font-semibold transition-colors"
                  >
                    Reset Defaults
                  </button>
                  <button
                    type="button"
                    onClick={() => handleSavePlugin(sec.plugin)}
                    disabled={saving}
                    className="px-5 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs transition-all shadow-md shadow-emerald-900/30 flex items-center gap-2"
                  >
                    {saving ? <IconRefresh className="w-3.5 h-3.5 animate-spin" /> : <IconCheck className="w-3.5 h-3.5" />}
                    <span>Save {sec.plugin} Settings</span>
                  </button>
                </div>
              </div>
            );
          })()}
        </div>
      </div>

      {/* Add Custom Repository Modal */}
      {showAddRepoModal && (
        <div className="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-[#161b22] border border-[#30363d] rounded-2xl max-w-lg w-full p-6 space-y-4 shadow-2xl">
            <div className="flex items-center justify-between border-b border-[#30363d] pb-3">
              <h3 className="text-sm font-bold text-white flex items-center gap-2">
                <IconPlugins className="w-4 h-4 text-emerald-400" />
                <span>Add Custom APT Repository</span>
              </h3>
              <button
                onClick={() => setShowAddRepoModal(false)}
                className="text-slate-400 hover:text-white text-sm"
              >
                ✕
              </button>
            </div>

            <form onSubmit={handleSaveCustomRepo} className="space-y-3 text-xs">
              <div>
                <label className="block text-slate-400 font-semibold mb-1">Repository Name</label>
                <input
                  type="text"
                  placeholder="e.g. My Lab Plugins"
                  value={newRepoForm.name}
                  onChange={(e) => setNewRepoForm({ ...newRepoForm, name: e.target.value })}
                  className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-white focus:outline-none focus:border-emerald-500"
                />
              </div>

              <div>
                <label className="block text-slate-400 font-semibold mb-1">Repository Base URL *</label>
                <input
                  type="url"
                  required
                  placeholder="https://example.com/m3tal-apt"
                  value={newRepoForm.url}
                  onChange={(e) => setNewRepoForm({ ...newRepoForm, url: e.target.value })}
                  className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-white font-mono focus:outline-none focus:border-emerald-500"
                />
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-slate-400 font-semibold mb-1">Distribution</label>
                  <input
                    type="text"
                    value={newRepoForm.distribution}
                    onChange={(e) => setNewRepoForm({ ...newRepoForm, distribution: e.target.value })}
                    className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-white font-mono focus:outline-none focus:border-emerald-500"
                  />
                </div>
                <div>
                  <label className="block text-slate-400 font-semibold mb-1">Component</label>
                  <input
                    type="text"
                    value={newRepoForm.component}
                    onChange={(e) => setNewRepoForm({ ...newRepoForm, component: e.target.value })}
                    className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-white font-mono focus:outline-none focus:border-emerald-500"
                  />
                </div>
              </div>

              <div>
                <label className="block text-slate-400 font-semibold mb-1">GPG Public Key URL (Optional)</label>
                <input
                  type="url"
                  placeholder="https://example.com/m3tal-apt/key.gpg"
                  value={newRepoForm.key_url}
                  onChange={(e) => setNewRepoForm({ ...newRepoForm, key_url: e.target.value })}
                  className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-white font-mono focus:outline-none focus:border-emerald-500"
                />
              </div>

              <div className="flex items-center justify-end gap-2 pt-3 border-t border-[#30363d]">
                <button
                  type="button"
                  onClick={() => setShowAddRepoModal(false)}
                  className="px-3.5 py-1.5 rounded-lg bg-[#21262d] text-slate-300 hover:text-white"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={saving}
                  className="px-4 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-semibold"
                >
                  {saving ? 'Adding...' : 'Add Repository'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Modal: Generate / Register API Key */}
      {showAddKeyModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm animate-fade-in">
          <div className="bg-[#161b22] border border-[#30363d] rounded-2xl w-full max-w-md p-6 shadow-2xl relative space-y-5">
            <div className="flex items-center justify-between border-b border-[#30363d] pb-3">
              <h3 className="text-base font-bold text-white flex items-center gap-2">
                <IconKey className="w-5 h-5 text-amber-300" />
                {keyTab === 'remote' ? 'Register Remote API Key' : 'Generate New API Key'}
              </h3>
              <button
                type="button"
                onClick={() => setShowAddKeyModal(false)}
                className="text-slate-400 hover:text-white text-sm"
              >
                ✕
              </button>
            </div>

            <form onSubmit={handleCreateApiKey} className="space-y-4">
              <div>
                <label className="block text-xs font-semibold text-slate-300 mb-1.5">
                  {keyTab === 'remote' ? 'Remote Machine / App Name' : 'Application / Client Name'}
                </label>
                <input
                  type="text"
                  required
                  autoFocus
                  value={newKeyForm.name}
                  onChange={(e) => setNewKeyForm({ ...newKeyForm, name: e.target.value })}
                  placeholder={keyTab === 'remote' ? 'e.g. NAS Node, Home Assistant' : 'e.g. Mesh Fleet, Home Assistant, Backup Daemon'}
                  className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-sm text-white focus:outline-none focus:border-emerald-500"
                />
                <p className="text-[11px] text-slate-500 mt-1.5">
                  {keyTab === 'remote'
                    ? 'A descriptive identifier for the remote machine or service this credential belongs to.'
                    : 'A descriptive identifier for the connecting service or external application.'}
                </p>
              </div>

              {keyTab === 'remote' ? (
                <>
                  <div>
                    <label className="block text-xs font-semibold text-slate-300 mb-1.5">
                      Remote API Token *
                    </label>
                    <input
                      type="text"
                      required
                      value={newKeyForm.token}
                      onChange={(e) => setNewKeyForm({ ...newKeyForm, token: e.target.value })}
                      placeholder="Paste the token issued by the remote machine"
                      className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-sm text-white font-mono focus:outline-none focus:border-emerald-500"
                    />
                    <p className="text-[11px] text-slate-500 mt-1.5">
                      Issued by the remote machine&apos;s own API Key Manager. Stored for outbound use only — it cannot authenticate into this PC.
                    </p>
                  </div>
                  <div>
                    <label className="block text-xs font-semibold text-slate-300 mb-1.5">
                      Target Host / Address (Optional)
                    </label>
                    <input
                      type="text"
                      value={newKeyForm.target}
                      onChange={(e) => setNewKeyForm({ ...newKeyForm, target: e.target.value })}
                      placeholder="e.g. 192.168.1.20, nas.local:5050"
                      className="w-full bg-[#0d1117] border border-[#30363d] rounded-lg px-3 py-2 text-sm text-white font-mono focus:outline-none focus:border-emerald-500"
                    />
                  </div>
                </>
              ) : (
                <>
                  <div>
                    <label className="block text-xs font-semibold text-slate-300 mb-2">
                      Permission Scopes
                    </label>
                    <div className="space-y-1.5 max-h-56 overflow-y-auto pr-1">
                      {API_KEY_SCOPES.map((scope) => {
                        const checked = newKeyForm.permissions.includes(scope.id);
                        return (
                          <label
                            key={scope.id}
                            className={`flex items-start gap-2.5 p-2 rounded-lg border cursor-pointer transition-colors ${
                              checked
                                ? 'border-emerald-600/60 bg-emerald-950/30'
                                : 'border-[#30363d] bg-[#0d1117] hover:border-slate-600'
                            }`}
                          >
                            <input
                              type="checkbox"
                              checked={checked}
                              onChange={() => toggleKeyPermission(scope.id)}
                              className="mt-0.5 accent-emerald-500"
                            />
                            <span className="min-w-0">
                              <span className="block text-xs font-semibold text-slate-200 font-mono">{scope.id}</span>
                              <span className="block text-[11px] text-slate-500">{scope.description}</span>
                            </span>
                          </label>
                        );
                      })}
                    </div>
                  </div>

                  <div className="p-3 bg-[#0d1117] border border-[#30363d] rounded-lg text-xs text-slate-400 space-y-1">
                    <div className="flex items-center gap-1.5 font-semibold text-slate-300">
                      <IconLock className="w-3.5 h-3.5 text-cyan-400" />
                      <span>Automatic Key Generation</span>
                    </div>
                    <div>
                      The API key will be securely generated by the server upon creation. Manual custom key entries are prohibited for this PC.
                    </div>
                  </div>
                </>
              )}

              <div className="flex items-center justify-end gap-3 pt-3 border-t border-[#30363d]">
                <button
                  type="button"
                  onClick={() => setShowAddKeyModal(false)}
                  className="px-4 py-2 rounded-lg border border-[#30363d] hover:bg-[#21262d] text-slate-300 text-xs font-semibold"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={saving || !newKeyForm.name.trim() || (keyTab === 'remote' && !newKeyForm.token.trim())}
                  className="px-4 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-white text-xs font-semibold shadow-md shadow-emerald-900/30 flex items-center gap-1.5"
                >
                  {saving ? <IconRefresh className="w-3.5 h-3.5 animate-spin" /> : <IconKey className="w-3.5 h-3.5" />}
                  <span>{keyTab === 'remote' ? 'Register Key' : 'Generate Key'}</span>
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Floating Toast Notification */}
      {toast && (
        <div
          className={`fixed bottom-6 right-6 z-50 px-4 py-3 rounded-lg shadow-xl border text-xs font-semibold flex items-center gap-3 transition-all ${
            toast.type === 'success'
              ? 'bg-emerald-950/90 border-emerald-500/50 text-emerald-200'
              : toast.type === 'error'
              ? 'bg-red-950/90 border-red-500/50 text-red-200'
              : 'bg-slate-900/90 border-[#30363d] text-slate-200'
          }`}
        >
          <span className="text-sm">
            {toast.type === 'success' ? '✓' : toast.type === 'error' ? '⚠️' : 'ℹ️'}
          </span>
          <span>{toast.message}</span>
          <button
            onClick={() => setToast(null)}
            className="text-slate-400 hover:text-white ml-2 text-xs"
          >
            ✕
          </button>
        </div>
      )}
    </div>
  );
}
