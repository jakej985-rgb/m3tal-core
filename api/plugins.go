package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jakej985-rgb/m3tal-core/core/state"
	"github.com/jakej985-rgb/m3tal-core/pkg/plugins"
)

// PluginHandlers provides REST endpoints for supervising external plugins.
type PluginHandlers struct {
	Manager *plugins.Manager
	Store   *state.Store
}

// NewPluginHandlers creates a handler set backed by the plugin Manager and optional state store.
func NewPluginHandlers(mgr *plugins.Manager, store ...*state.Store) *PluginHandlers {
	if mgr == nil {
		mgr = plugins.NewManager("v0.2.0")
	}
	h := &PluginHandlers{Manager: mgr}
	if len(store) > 0 && store[0] != nil {
		h.Store = store[0]
	}
	return h
}

// PluginDTO represents the JSON response for a managed plugin.
type PluginDTO struct {
	Name            string                         `json:"name"`
	Version         string                         `json:"version"`
	Description     string                         `json:"description,omitempty"`
	Author          string                         `json:"author,omitempty"`
	Icon            string                         `json:"icon,omitempty"`
	State           plugins.PluginState            `json:"state"`
	Capabilities    []plugins.Capability           `json:"capabilities"`
	Tabs            []plugins.PluginTabSpec        `json:"tabs,omitempty"`
	Widgets         []plugins.PluginWidget         `json:"widgets,omitempty"`
	Settings        []plugins.PluginSettingSection `json:"settings,omitempty"`
	Actions         []plugins.ActionSpec           `json:"actions,omitempty"`
	LastCollectedAt int64                          `json:"last_collected_at,omitempty"`
	LastError       string                         `json:"last_error,omitempty"`
	Manifest        plugins.PluginManifest         `json:"manifest"`
}

// ListPlugins returns all discovered and managed plugins.
// GET /api/v2/plugins
func (h *PluginHandlers) ListPlugins(w http.ResponseWriter, r *http.Request) {
	// Serve the discovery snapshot maintained by the background auto-discovery
	// loop instead of rescanning plugin directories on every poll. Fall back
	// to a live scan only if discovery has never run.
	discovered := h.Manager.GetDiscoveredManifests()
	if discovered == nil {
		discovered, _ = h.Manager.Discover()
	}

	allInstances := h.Manager.GetAllPlugins()
	instanceMap := make(map[string]*plugins.PluginInstance)
	for _, inst := range allInstances {
		instanceMap[inst.SnapshotPlugin().Manifest.Metadata.Name] = inst
	}

	var results []PluginDTO
	for _, m := range discovered {
		name := m.Metadata.Name
		dto := PluginDTO{
			Name:         name,
			Version:      m.Metadata.Version,
			Description:  m.Metadata.Description,
			Author:       m.Metadata.Author,
			Icon:         m.Metadata.Icon,
			State:        plugins.StateStopped,
			Capabilities: m.Spec.Capabilities,
			Widgets:      m.Spec.Widgets,
			Settings:     m.Spec.Settings,
			Manifest:     m,
		}

		if inst, found := instanceMap[name]; found {
			snap := inst.SnapshotPlugin()
			dto.State = snap.State
			dto.Capabilities = snap.Capabilities
			dto.Tabs = snap.Tabs
			dto.Actions = snap.Actions
			dto.LastError = snap.LastError
			if len(snap.Widgets) > 0 {
				dto.Widgets = snap.Widgets
			}
			if len(snap.Settings) > 0 {
				dto.Settings = snap.Settings
			}
			if !snap.LastCollectedAt.IsZero() {
				dto.LastCollectedAt = snap.LastCollectedAt.Unix()
			}
		}

		results = append(results, dto)
	}

	if results == nil {
		results = []PluginDTO{}
	}

	sendSuccess(w, http.StatusOK, results, nil)
}

// StartPlugin starts a plugin subprocess.
// POST /api/v2/plugins/{name}/start
func (h *PluginHandlers) StartPlugin(w http.ResponseWriter, r *http.Request) {
	name, ok := pluginNameParam(w, r)
	if !ok {
		return
	}

	// Discover in case it's not yet loaded into manager
	_, _ = h.Manager.Discover()

	err := h.Manager.StartPlugin(r.Context(), name)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "PLUGIN_START_FAILED", err.Error(), nil)
		return
	}

	sendSuccess(w, http.StatusOK, map[string]any{
		"name":    name,
		"started": true,
	}, nil)
}

// StopPlugin stops a plugin subprocess.
// POST /api/v2/plugins/{name}/stop
func (h *PluginHandlers) StopPlugin(w http.ResponseWriter, r *http.Request) {
	name, ok := pluginNameParam(w, r)
	if !ok {
		return
	}

	err := h.Manager.StopPlugin(name)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "PLUGIN_STOP_FAILED", err.Error(), nil)
		return
	}

	sendSuccess(w, http.StatusOK, map[string]any{
		"name":    name,
		"stopped": true,
	}, nil)
}

// CollectPlugin requests live telemetry from a running plugin over JSON-RPC 2.0.
// GET /api/v2/plugins/{name}/collect
func (h *PluginHandlers) CollectPlugin(w http.ResponseWriter, r *http.Request) {
	name, ok := pluginNameParam(w, r)
	if !ok {
		return
	}
	p := h.Manager.GetPlugin(name)
	if p == nil {
		sendError(w, http.StatusNotFound, "PLUGIN_NOT_FOUND", "plugin not found: "+name, nil)
		return
	}

	res, err := p.Collect(r.Context())
	if err != nil {
		sendError(w, http.StatusInternalServerError, "COLLECT_FAILED", err.Error(), nil)
		return
	}

	sendSuccess(w, http.StatusOK, res, nil)
}

// ExecuteAction executes a declared action on a running plugin.
// POST /api/v2/plugins/{name}/action
func (h *PluginHandlers) ExecuteAction(w http.ResponseWriter, r *http.Request) {
	name, ok := pluginNameParam(w, r)
	if !ok {
		return
	}
	p := h.Manager.GetPlugin(name)
	if p == nil {
		sendError(w, http.StatusNotFound, "PLUGIN_NOT_FOUND", "plugin not found: "+name, nil)
		return
	}

	var req struct {
		Action string         `json:"action"`
		Target string         `json:"target,omitempty"`
		Args   map[string]any `json:"args,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "INVALID_BODY", "failed to decode action payload", nil)
		return
	}

	res, err := p.Action(r.Context(), req.Action, req.Target, req.Args)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "ACTION_FAILED", err.Error(), nil)
		return
	}

	sendSuccess(w, http.StatusOK, res, nil)
}

// ListTabs returns all dynamic UI tabs declared by running plugins.
// GET /api/v2/plugins/tabs
func (h *PluginHandlers) ListTabs(w http.ResponseWriter, r *http.Request) {
	tabs := h.Manager.GetAllTabs()
	if tabs == nil {
		tabs = []plugins.PluginTabSpec{}
	}
	sendSuccess(w, http.StatusOK, tabs, nil)
}

// CatalogModeDTO represents an installation variant or mode for a catalog plugin.
type CatalogModeDTO struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	SubLabel    string `json:"sub_label,omitempty"`
	Description string `json:"description"`
	PackageName string `json:"package_name"`
	Version     string `json:"version,omitempty"`
	DebFilename string `json:"deb_filename,omitempty"`
	AptCommand  string `json:"apt_command"`
	ProcessName string `json:"process_name,omitempty"`
}

// CatalogPluginDTO represents a catalog entry with version, changelog, download, and install info.
type CatalogPluginDTO struct {
	Name             string               `json:"name"`
	Title            string               `json:"title"`
	ProcessName      string               `json:"process_name"`
	PackageName      string               `json:"package_name"`
	Category         string               `json:"category"`
	Description      string               `json:"description"`
	Capabilities     []plugins.Capability `json:"capabilities"`
	Status           string               `json:"status"` // "available", "installed", "planned"
	Version          string               `json:"version"`
	InstalledVersion string               `json:"installed_version,omitempty"`
	UpdateStatus     string               `json:"update_status,omitempty"`     // "up_to_date", "update_available", "dev_ahead", "not_installed"
	UpdateType       string               `json:"update_type,omitempty"`       // "patch", "minor", "major", "dev", "equal"
	CapabilitiesDiff []string             `json:"capabilities_diff,omitempty"` // newly added capabilities in catalog version
	HasDeb           bool                 `json:"has_deb"`
	DebFilename      string               `json:"deb_filename,omitempty"`
	DownloadURL      string               `json:"download_url,omitempty"`
	AptCommand       string               `json:"apt_command,omitempty"`
	Changelog        string               `json:"changelog,omitempty"`
	Modes            []CatalogModeDTO     `json:"modes,omitempty"`
}

var defaultCatalogEntries = []CatalogPluginDTO{
	{
		Name:         "docker-monitor",
		Title:        "Containers",
		ProcessName:  "m3tal-docker",
		PackageName:  "m3tal-plugin-docker-monitor",
		Category:     "Container Management",
		Description:  "Docker container fleet monitor, log inspector, container lifecycle controls, and image pruning.",
		Capabilities: []plugins.Capability{"collector", "actions", "ui_view", "ui_widget", "settings"},
		Version:      "",
		Status:       "planned",
		HasDeb:       false,
		AptCommand:   "sudo apt install -y m3tal-plugin-docker-monitor",
	},
	{
		Name:         "compose",
		Title:        "Compose Editor",
		ProcessName:  "m3tal-compose",
		PackageName:  "m3tal-plugin-compose",
		Category:     "Container Management",
		Description:  "Docker Compose visual editor, syntax validator, and multi-container stack lifecycle manager.",
		Capabilities: []plugins.Capability{"collector", "actions", "ui_view"},
		Version:      "",
		Status:       "planned",
		HasDeb:       false,
		AptCommand:   "sudo apt install -y m3tal-plugin-compose",
	},
	{
		Name:         "mesh",
		Title:        "Mesh Fleet",
		ProcessName:  "m3tal-mesh",
		PackageName:  "m3tal-plugin-mesh",
		Category:     "Networking & Fleet",
		Description:  "Local network discovery, multi-node clustering, and telemetry federation across M3TAL workstations, servers, and NAS nodes.",
		Capabilities: []plugins.Capability{"collector", "actions", "ui_view"},
		Version:      "",
		Status:       "planned",
		HasDeb:       false,
		AptCommand:   "sudo apt install -y m3tal-plugin-mesh",
		Modes: []CatalogModeDTO{
			{
				ID:          "mesh",
				Label:       "Mesh",
				SubLabel:    "Viewer",
				Description: "Reader & dashboard UI. Scans LAN to view and monitor other connected M3TAL nodes from your desktop.",
				PackageName: "m3tal-plugin-mesh",
				AptCommand:  "sudo apt install -y m3tal-plugin-mesh",
				ProcessName: "m3tal-mesh",
			},
			{
				ID:          "node",
				Label:       "Node",
				SubLabel:    "Sender",
				Description: "Headless sender daemon. Broadcasts CPU, GPU, and disk metrics without running a GUI. Ideal for servers & NAS.",
				PackageName: "m3tal-plugin-mesh-node",
				AptCommand:  "sudo apt install -y m3tal-plugin-mesh-node",
				ProcessName: "m3tal-mesh-node",
			},
		},
	},
	{
		Name:         "stack-orchestrator",
		Title:        "Compose Stacks (Template DB)",
		ProcessName:  "m3tal-stacks",
		PackageName:  "m3tal-plugin-stacks",
		Category:     "Compose Stacks",
		Description:  "Curated database of verified Docker Compose templates, argument presets, and 1-click community stacks.",
		Capabilities: []plugins.Capability{"orchestrator", "actions", "ui_view"},
		Version:      "",
		Status:       "planned",
		AptCommand:   "sudo apt install -y m3tal-plugin-stacks",
	},
	{
		Name:         "ai-engine",
		Title:        "Local AI & LLM",
		ProcessName:  "m3tal-ai",
		PackageName:  "m3tal-plugin-ai",
		Category:     "Local AI & LLM",
		Description:  "Local LLM inference manager (Ollama, vLLM), GPU VRAM stats, asynchronous job queue, and model catalog.",
		Capabilities: []plugins.Capability{"inference_runner", "job_queue", "ui_view"},
		Version:      "",
		Status:       "planned",
		AptCommand:   "sudo apt install -y m3tal-plugin-ai",
	},
	{
		Name:         "smart-disk",
		Title:        "Smart Disk Telemetry",
		ProcessName:  "m3tal-smart",
		PackageName:  "m3tal-plugin-smart",
		Category:     "Hardware Diagnostics",
		Description:  "Drive health telemetry, NVMe wear life, S.M.A.R.T. self-tests, and temperature history.",
		Capabilities: []plugins.Capability{"collector", "ui_widget", "alerts"},
		Version:      "",
		Status:       "planned",
		AptCommand:   "sudo apt install -y m3tal-plugin-smart",
	},
	{
		Name:         "traefik-gateway",
		Title:        "Traefik Gateway",
		ProcessName:  "m3tal-traefik",
		PackageName:  "m3tal-plugin-traefik",
		Category:     "Networking & Proxy",
		Description:  "Traefik v3 reverse proxy, automated Let's Encrypt SSL/TLS certificates, and dynamic routing.",
		Capabilities: []plugins.Capability{"proxy_generator", "route_provider"},
		Version:      "",
		Status:       "planned",
		AptCommand:   "sudo apt install -y m3tal-plugin-traefik",
	},
	{
		Name:         "gluetun-vpn",
		Title:        "VPN Tunnel",
		ProcessName:  "m3tal-vpn",
		PackageName:  "m3tal-plugin-vpn",
		Category:     "Network Privacy",
		Description:  "WireGuard/OpenVPN tunnel connectivity with container egress routing and leak protection.",
		Capabilities: []plugins.Capability{"network_tunnel", "status_checker"},
		Version:      "",
		Status:       "planned",
		AptCommand:   "sudo apt install -y m3tal-plugin-vpn",
	},
	{
		Name:         "samba-nfs",
		Title:        "File Shares",
		ProcessName:  "m3tal-samba-nfs",
		PackageName:  "m3tal-plugin-samba-nfs",
		Category:     "File Sharing",
		Description:  "Graphical Samba (SMB/CIFS) and NFS share manager: share provisioning, user credentials, guest permissions, active client monitoring, and network mounts.",
		Capabilities: []plugins.Capability{"collector", "actions", "ui_view", "settings"},
		Version:      "",
		Status:       "developing",
		AptCommand:   "sudo apt install -y m3tal-plugin-samba-nfs",
	},
	{
		Name:         "system-bench",
		Title:        "System Benchmarks",
		ProcessName:  "m3tal-bench",
		PackageName:  "m3tal-plugin-bench",
		Category:     "Diagnostics",
		Description:  "One-click benchmarking for CPU multi-threading, GPU compute, and disk I/O throughput.",
		Capabilities: []plugins.Capability{"benchmark_runner", "ui_view"},
		Version:      "",
		Status:       "planned",
		AptCommand:   "sudo apt install -y m3tal-plugin-bench",
	},
}

type pluginMeta struct {
	ProcessName string
	PackageName string
	FolderName  string
}

var pluginMetadataMap = map[string]pluginMeta{
	"docker-monitor":     {ProcessName: "m3tal-docker", PackageName: "m3tal-plugin-docker-monitor", FolderName: "m3tal-docker"},
	"docker":             {ProcessName: "m3tal-docker", PackageName: "m3tal-plugin-docker-monitor", FolderName: "m3tal-docker"},
	"m3tal-docker":       {ProcessName: "m3tal-docker", PackageName: "m3tal-plugin-docker-monitor", FolderName: "m3tal-docker"},
	"compose":            {ProcessName: "m3tal-compose", PackageName: "m3tal-plugin-compose", FolderName: "m3tal-compose"},
	"m3tal-compose":      {ProcessName: "m3tal-compose", PackageName: "m3tal-plugin-compose", FolderName: "m3tal-compose"},
	"mesh":               {ProcessName: "m3tal-mesh", PackageName: "m3tal-plugin-mesh", FolderName: "m3tal-mesh"},
	"m3tal-mesh":         {ProcessName: "m3tal-mesh", PackageName: "m3tal-plugin-mesh", FolderName: "m3tal-mesh"},
	"m3tal-mesh-node":    {ProcessName: "m3tal-mesh-node", PackageName: "m3tal-plugin-mesh-node", FolderName: "m3tal-mesh-node"},
	"stack-orchestrator": {ProcessName: "m3tal-stacks", PackageName: "m3tal-plugin-stacks", FolderName: "m3tal-stacks"},
	"stacks":             {ProcessName: "m3tal-stacks", PackageName: "m3tal-plugin-stacks", FolderName: "m3tal-stacks"},
	"m3tal-stacks":       {ProcessName: "m3tal-stacks", PackageName: "m3tal-plugin-stacks", FolderName: "m3tal-stacks"},
	"ai-engine":          {ProcessName: "m3tal-ai", PackageName: "m3tal-plugin-ai", FolderName: "m3tal-ai"},
	"ai":                 {ProcessName: "m3tal-ai", PackageName: "m3tal-plugin-ai", FolderName: "m3tal-ai"},
	"m3tal-ai":           {ProcessName: "m3tal-ai", PackageName: "m3tal-plugin-ai", FolderName: "m3tal-ai"},
	"smart-disk":         {ProcessName: "m3tal-smart", PackageName: "m3tal-plugin-smart", FolderName: "m3tal-smart"},
	"smart":              {ProcessName: "m3tal-smart", PackageName: "m3tal-plugin-smart", FolderName: "m3tal-smart"},
	"m3tal-smart":        {ProcessName: "m3tal-smart", PackageName: "m3tal-plugin-smart", FolderName: "m3tal-smart"},
	"traefik-gateway":    {ProcessName: "m3tal-traefik", PackageName: "m3tal-plugin-traefik", FolderName: "m3tal-traefik"},
	"traefik":            {ProcessName: "m3tal-traefik", PackageName: "m3tal-plugin-traefik", FolderName: "m3tal-traefik"},
	"m3tal-traefik":      {ProcessName: "m3tal-traefik", PackageName: "m3tal-plugin-traefik", FolderName: "m3tal-traefik"},
	"gluetun-vpn":        {ProcessName: "m3tal-vpn", PackageName: "m3tal-plugin-vpn", FolderName: "m3tal-vpn"},
	"vpn":                {ProcessName: "m3tal-vpn", PackageName: "m3tal-plugin-vpn", FolderName: "m3tal-vpn"},
	"m3tal-vpn":          {ProcessName: "m3tal-vpn", PackageName: "m3tal-plugin-vpn", FolderName: "m3tal-vpn"},
	"samba-nfs":          {ProcessName: "m3tal-samba-nfs", PackageName: "m3tal-plugin-samba-nfs", FolderName: "m3tal-samba-nfs"},
	"samba":              {ProcessName: "m3tal-samba-nfs", PackageName: "m3tal-plugin-samba-nfs", FolderName: "m3tal-samba-nfs"},
	"m3tal-samba-nfs":    {ProcessName: "m3tal-samba-nfs", PackageName: "m3tal-plugin-samba-nfs", FolderName: "m3tal-samba-nfs"},
	"system-bench":       {ProcessName: "m3tal-bench", PackageName: "m3tal-plugin-bench", FolderName: "m3tal-bench"},
	"bench":              {ProcessName: "m3tal-bench", PackageName: "m3tal-plugin-bench", FolderName: "m3tal-bench"},
	"m3tal-bench":        {ProcessName: "m3tal-bench", PackageName: "m3tal-plugin-bench", FolderName: "m3tal-bench"},
}

// findPluginDeb searches candidate locations for a built .deb package.
func findPluginDeb(name string) (string, string) {
	// Never let a caller-supplied name escape the candidate directories.
	if _, err := sanitizePluginName(name); err != nil {
		return "", ""
	}
	candidateDirs := pluginDebCandidateDirs()

	clean := strings.TrimPrefix(name, "m3tal-")
	nameVariations := []string{
		name,
		clean,
		"m3tal-" + clean,
		"m3tal-plugin-" + name,
		"m3tal-plugin-" + clean,
	}

	if meta, ok := pluginMetadataMap[name]; ok {
		nameVariations = append(nameVariations, meta.FolderName, meta.ProcessName, meta.PackageName, strings.TrimPrefix(meta.PackageName, "m3tal-plugin-"), strings.TrimPrefix(meta.FolderName, "m3tal-"))
	}
	if meta, ok := pluginMetadataMap[clean]; ok {
		nameVariations = append(nameVariations, meta.FolderName, meta.ProcessName, meta.PackageName, strings.TrimPrefix(meta.PackageName, "m3tal-plugin-"), strings.TrimPrefix(meta.FolderName, "m3tal-"))
	}

	for _, dir := range candidateDirs {
		for _, v := range nameVariations {
			// Pattern: m3tal-plugin-<v>_*.deb
			matches, err := filepath.Glob(filepath.Join(dir, fmt.Sprintf("m3tal-plugin-%s_*.deb", v)))
			if err == nil && len(matches) > 0 {
				return matches[0], filepath.Base(matches[0])
			}
			matchesDirect, err := filepath.Glob(filepath.Join(dir, fmt.Sprintf("%s_*.deb", v)))
			if err == nil && len(matchesDirect) > 0 {
				return matchesDirect[0], filepath.Base(matchesDirect[0])
			}
		}
	}
	// Check unversioned archives only after every versioned candidate. This
	// supports exact catalog package names without letting stale .deb files
	// shadow a newer versioned build.
	for _, dir := range candidateDirs {
		for _, v := range nameVariations {
			for _, exact := range []string{
				filepath.Join(dir, fmt.Sprintf("m3tal-plugin-%s.deb", v)),
				filepath.Join(dir, v+".deb"),
			} {
				if _, err := os.Stat(exact); err == nil {
					return exact, filepath.Base(exact)
				}
			}
		}
	}
	return "", ""
}

// versionFromDebFilename extracts the version segment from a package name
// such as "m3tal-plugin-mesh-node_0.5.2_amd64.deb".
func versionFromDebFilename(name string) string {
	base := strings.TrimSuffix(filepath.Base(name), ".deb")
	parts := strings.Split(base, "_")
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}

// pluginNameFromPackage returns the plugin identity encoded in a Debian
// package name by removing the m3tal packaging prefixes.
func pluginNameFromPackage(pkg string) string {
	name := strings.TrimPrefix(pkg, "m3tal-plugin-")
	name = strings.TrimPrefix(name, "m3tal-")
	return name
}

// catalogPluginNameForPackage maps a Debian package to the canonical plugin
// identity from the core catalog. The package suffix is not always the
// manifest name: ai-engine ships as m3tal-plugin-ai, and mesh-node is a mode
// of the Mesh item.
func catalogPluginNameForPackage(pkg string) string {
	for _, entry := range defaultCatalogEntries {
		if entry.PackageName == pkg {
			return entry.Name
		}
		for _, mode := range entry.Modes {
			if mode.PackageName != pkg {
				continue
			}
			if process := strings.TrimPrefix(mode.ProcessName, "m3tal-"); process != "" && process != mode.ProcessName {
				return process
			}
			if name := pluginNameFromPackage(pkg); name != "" {
				return name
			}
		}
	}
	return ""
}

// installNameFromDebFilename derives the installed plugin identity from the
// .deb that will actually be staged. This keeps mode-only installs aligned
// with the resolved package instead of the parent catalog item.
func installNameFromDebFilename(filename string) string {
	pkg := strings.TrimSuffix(filepath.Base(filename), ".deb")
	if i := strings.IndexByte(pkg, '_'); i > 0 {
		pkg = pkg[:i]
	}
	if pkg == "" {
		return ""
	}
	if canonical := catalogPluginNameForPackage(pkg); canonical != "" {
		return canonical
	}
	return pluginNameFromPackage(pkg)
}

// resolveModeDebMetadata selects a mode's package archive and version. A
// locally built .deb is preferred because InstallPlugin installs that file;
// the APT candidate is the fallback when no local package exists. This keeps
// the install modal's archive and version aligned with what installs.
func resolveModeDebMetadata(packageName, aptVersion string) (string, string) {
	if packageName == "" {
		return "", ""
	}
	if debPath, debName := findPluginDeb(packageName); debPath != "" {
		return debName, versionFromDebFilename(debName)
	}
	if aptVersion != "" {
		return fmt.Sprintf("%s_%s_amd64.deb", packageName, aptVersion), aptVersion
	}
	return "", ""
}

// findPluginChangelog finds changelog or roadmap documentation for a plugin.
func findPluginChangelog(name string) string {
	home, _ := os.UserHomeDir()
	clean := strings.TrimPrefix(name, "m3tal-")

	candidateDirs := []string{
		fmt.Sprintf("/home/m3tal/apps/m3tal-plugins/m3tal-%s", clean),
		fmt.Sprintf("/home/m3tal/apps/m3tal-plugins/%s", name),
		fmt.Sprintf("/home/m3tal/apps/m3tal-plugins/%s", clean),
		filepath.Join(home, "apps", "m3tal-plugins", "m3tal-"+clean),
		filepath.Join(home, "apps", "m3tal-plugins", name),
		fmt.Sprintf("/usr/lib/m3tal/plugins/%s", name),
		fmt.Sprintf("/usr/lib/m3tal/plugins/m3tal-%s", clean),
		fmt.Sprintf("/usr/share/doc/m3tal-plugin-%s", name),
		fmt.Sprintf("/usr/share/doc/m3tal-plugin-%s", clean),
		filepath.Join(home, ".config", "m3tal", "plugins", name),
		filepath.Join(home, ".config", "m3tal", "plugins", "m3tal-"+clean),
	}

	if meta, ok := pluginMetadataMap[name]; ok {
		candidateDirs = append(candidateDirs,
			filepath.Join("/home/m3tal/apps/m3tal-plugins", meta.FolderName),
			filepath.Join("/home/m3tal/apps/m3tal-plugins", meta.ProcessName),
			filepath.Join(home, "apps", "m3tal-plugins", meta.FolderName),
			filepath.Join("/usr/lib/m3tal/plugins", meta.FolderName),
			filepath.Join("/usr/lib/m3tal/plugins", meta.ProcessName),
			filepath.Join(home, ".config", "m3tal", "plugins", meta.FolderName),
		)
	}
	if meta, ok := pluginMetadataMap[clean]; ok {
		candidateDirs = append(candidateDirs,
			filepath.Join("/home/m3tal/apps/m3tal-plugins", meta.FolderName),
			filepath.Join("/home/m3tal/apps/m3tal-plugins", meta.ProcessName),
			filepath.Join(home, "apps", "m3tal-plugins", meta.FolderName),
			filepath.Join("/usr/lib/m3tal/plugins", meta.FolderName),
			filepath.Join("/usr/lib/m3tal/plugins", meta.ProcessName),
			filepath.Join(home, ".config", "m3tal", "plugins", meta.FolderName),
		)
	}

	// First look for CHANGELOG.md
	for _, dir := range candidateDirs {
		f := filepath.Join(dir, "CHANGELOG.md")
		if data, err := os.ReadFile(f); err == nil && len(data) > 0 {
			return string(data)
		}
	}

	// Fallback to README.md
	for _, dir := range candidateDirs {
		f := filepath.Join(dir, "README.md")
		if data, err := os.ReadFile(f); err == nil && len(data) > 0 {
			return string(data)
		}
	}

	// Fallback to synthesizing specification markdown from default catalog entries
	for _, entry := range defaultCatalogEntries {
		if entry.Name == name || entry.ProcessName == name || strings.TrimPrefix(entry.ProcessName, "m3tal-") == clean {
			var b strings.Builder
			b.WriteString(fmt.Sprintf("# %s (`%s`)\n\n", entry.Title, entry.ProcessName))
			b.WriteString(fmt.Sprintf("**Status**: %s (v%s)\n\n", entry.Status, entry.Version))
			b.WriteString(fmt.Sprintf("**Category**: %s\n\n", entry.Category))
			b.WriteString(fmt.Sprintf("## Description\n%s\n\n", entry.Description))
			if len(entry.Capabilities) > 0 {
				b.WriteString("## Target Capabilities\n")
				for _, c := range entry.Capabilities {
					b.WriteString(fmt.Sprintf("- `%s`\n", c))
				}
				b.WriteString("\n")
			}
			if entry.AptCommand != "" {
				b.WriteString(fmt.Sprintf("## APT Installation Command\n```bash\n%s\n```\n", entry.AptCommand))
			}
			return b.String()
		}
	}

	return ""
}

// Plugin catalog responses are expensive to build (manifest discovery plus
// per-entry .deb/CHANGELOG filesystem probes), while the Plugins page polls
// every 12s. Cache the assembled catalog briefly; mutations call
// invalidatePluginCatalogCache (directly or via InvalidateAptCache).
var (
	catalogCacheMu sync.Mutex
	catalogCache   []CatalogPluginDTO
	catalogCacheAt time.Time
)

const catalogCacheTTL = 30 * time.Second

func invalidatePluginCatalogCache() {
	catalogCacheMu.Lock()
	catalogCache = nil
	catalogCacheAt = time.Time{}
	catalogCacheMu.Unlock()
}

// GetPluginCatalog returns all plugins in the catalog with versions, deb, and changelog.
// GET /api/v2/plugins/catalog
func (h *PluginHandlers) GetPluginCatalog(w http.ResponseWriter, r *http.Request) {
	catalogCacheMu.Lock()
	if catalogCache != nil && time.Since(catalogCacheAt) < catalogCacheTTL {
		cached := catalogCache
		catalogCacheMu.Unlock()
		sendSuccess(w, http.StatusOK, cached, nil)
		return
	}
	catalogCacheMu.Unlock()

	results := h.buildPluginCatalog(r.Context())

	catalogCacheMu.Lock()
	catalogCache = results
	catalogCacheAt = time.Now()
	catalogCacheMu.Unlock()

	sendSuccess(w, http.StatusOK, results, nil)
}

func (h *PluginHandlers) buildPluginCatalog(ctx context.Context) []CatalogPluginDTO {
	discovered := h.Manager.GetDiscoveredManifests()
	if discovered == nil {
		discovered, _ = h.Manager.Discover()
	}
	installedMap := make(map[string]plugins.PluginManifest)
	for _, d := range discovered {
		installedMap[d.Metadata.Name] = d
		installedMap[strings.TrimPrefix(d.Metadata.Name, "m3tal-")] = d
		if d.Spec.ProcessName != "" {
			installedMap[d.Spec.ProcessName] = d
			installedMap[strings.TrimPrefix(d.Spec.ProcessName, "m3tal-")] = d
		}
	}

	// Use the first catalog.json that carries a valid signature. Unsigned or
	// tampered files are logged and skipped, so the built-in catalog remains
	// the fallback.
	catalogEntries := defaultCatalogEntries
	if dynamicEntries, ok := loadPluginCatalogEntries(); ok {
		catalogEntries = dynamicEntries
	}

	// Dynamic discovery: plugin.yaml manifests in m3tal-plugins, then any
	// m3tal-plugin-* packages in the APT index. New plugins appear without
	// editing a hardcoded list or regenerating catalog.json.
	catalogEntries = append([]CatalogPluginDTO(nil), catalogEntries...)
	catalogEntries = mergeCatalogEntries(catalogEntries, discoverManifestCatalogEntries(catalogManifestDirs()))
	catalogEntries = mergeCatalogEntries(catalogEntries, discoverAptCatalogEntries(ctx, catalogEntries))

	// Collect all package names to query dynamically from APT keyring
	var pkgsToQuery []string
	for _, entry := range catalogEntries {
		if entry.PackageName != "" {
			pkgsToQuery = append(pkgsToQuery, entry.PackageName)
		} else if entry.Name != "" {
			pkgsToQuery = append(pkgsToQuery, "m3tal-plugin-"+entry.Name)
		}
		for _, m := range entry.Modes {
			if m.PackageName != "" {
				pkgsToQuery = append(pkgsToQuery, m.PackageName)
			}
		}
	}

	aptCandidates, _ := QueryAptCandidates(ctx, pkgsToQuery, false)

	results := make([]CatalogPluginDTO, len(catalogEntries))
	for i, item := range catalogEntries {
		entry := item

		// Check APT candidate version
		var aptCand *AptPackageCandidate
		if cand, found := aptCandidates[entry.PackageName]; found && cand.CandidateVersion != "" {
			aptCand = &cand
		} else if cand, found := aptCandidates["m3tal-plugin-"+entry.Name]; found && cand.CandidateVersion != "" {
			aptCand = &cand
		}

		if aptCand != nil {
			entry.Version = aptCand.CandidateVersion
			entry.Status = "available"
			entry.HasDeb = true
			entry.DebFilename = fmt.Sprintf("%s_%s_amd64.deb", entry.PackageName, entry.Version)
			entry.DownloadURL = fmt.Sprintf("/api/v2/plugins/%s/download", entry.Name)
		} else {
			debPath, debName := findPluginDeb(entry.Name)
			if debPath != "" {
				entry.HasDeb = true
				entry.DebFilename = debName
				entry.DownloadURL = fmt.Sprintf("/api/v2/plugins/%s/download", entry.Name)
				if entry.Status != "installed" {
					entry.Status = "available"
				}
			}
		}

		// Fall back to default modes if dynamic catalog entry omitted them
		if len(entry.Modes) == 0 {
			for _, def := range defaultCatalogEntries {
				if (def.Name == entry.Name || def.ProcessName == entry.ProcessName) && len(def.Modes) > 0 {
					entry.Modes = def.Modes
					break
				}
			}
		}

		// Modes can share backing storage with defaultCatalogEntries. Copy them
		// before enriching so a local .deb or APT version cannot leak into the
		// package-level catalog and persist across later builds.
		if len(entry.Modes) > 0 {
			modes := make([]CatalogModeDTO, len(entry.Modes))
			copy(modes, entry.Modes)
			entry.Modes = modes
		}

		// Fill each mode's own archive and version from a local .deb or APT, so
		// the modal does not show the parent catalog item's version beside the
		// mode's package.
		for mi, m := range entry.Modes {
			aptVersion := ""
			if mCand, found := aptCandidates[m.PackageName]; found {
				aptVersion = mCand.CandidateVersion
			}
			debName, version := resolveModeDebMetadata(m.PackageName, aptVersion)
			if debName != "" {
				entry.Modes[mi].DebFilename = debName
			}
			if version != "" {
				entry.Modes[mi].Version = version
			}
		}

		var activeManifest *plugins.PluginManifest
		clean := strings.TrimPrefix(entry.Name, "m3tal-")
		if inst, found := installedMap[entry.Name]; found {
			activeManifest = &inst
		} else if inst, found := installedMap[clean]; found {
			activeManifest = &inst
		} else if inst, found := installedMap[entry.ProcessName]; found {
			activeManifest = &inst
		}

		if activeManifest != nil {
			entry.Status = "installed"
			entry.InstalledVersion = activeManifest.Metadata.Version

			if entry.Version == "" {
				// Installed locally without an active APT release
				entry.UpdateStatus = "dev_ahead"
				entry.UpdateType = "dev"
			} else {
				cmp, diffType := CompareSemVer(entry.InstalledVersion, entry.Version)
				if cmp == 0 {
					entry.UpdateStatus = "up_to_date"
					entry.UpdateType = "equal"
				} else if cmp < 0 {
					entry.UpdateStatus = "update_available"
					entry.UpdateType = diffType
				} else {
					entry.UpdateStatus = "dev_ahead"
					entry.UpdateType = "dev"
				}
			}

			// Calculate capabilities diff (new capabilities in catalog version)
			instCapsMap := make(map[string]bool)
			for _, c := range activeManifest.Spec.Capabilities {
				instCapsMap[string(c)] = true
			}
			for _, c := range entry.Capabilities {
				if !instCapsMap[string(c)] {
					entry.CapabilitiesDiff = append(entry.CapabilitiesDiff, string(c))
				}
			}
		} else {
			if entry.Version == "" {
				entry.Status = "planned"
			}
			entry.UpdateStatus = "not_installed"
			entry.UpdateType = ""
		}

		changelog := findPluginChangelog(entry.Name)
		if changelog != "" {
			entry.Changelog = changelog
		}

		results[i] = entry
	}

	return results
}

// CompareSemVer compares two semantic version strings (v1 vs v2).
// Returns:
//
//	 1 if v1 > v2
//	-1 if v1 < v2
//	 0 if v1 == v2
//
// And diff level: "major", "minor", "patch", or "equal".
func CompareSemVer(v1, v2 string) (int, string) {
	parse := func(s string) (int, int, int) {
		s = strings.TrimPrefix(s, "v")
		parts := strings.Split(s, ".")
		var maj, min, pat int
		if len(parts) > 0 {
			maj, _ = strconv.Atoi(parts[0])
		}
		if len(parts) > 1 {
			min, _ = strconv.Atoi(parts[1])
		}
		if len(parts) > 2 {
			sub := strings.Split(parts[2], "-")[0]
			pat, _ = strconv.Atoi(sub)
		}
		return maj, min, pat
	}

	maj1, min1, pat1 := parse(v1)
	maj2, min2, pat2 := parse(v2)

	if maj1 > maj2 {
		return 1, "major"
	} else if maj1 < maj2 {
		return -1, "major"
	}

	if min1 > min2 {
		return 1, "minor"
	} else if min1 < min2 {
		return -1, "minor"
	}

	if pat1 > pat2 {
		return 1, "patch"
	} else if pat1 < pat2 {
		return -1, "patch"
	}

	return 0, "equal"
}

// GetPluginChangelog returns the changelog for a specific plugin.
// GET /api/v2/plugins/{name}/changelog
func (h *PluginHandlers) GetPluginChangelog(w http.ResponseWriter, r *http.Request) {
	name, ok := pluginNameParam(w, r)
	if !ok {
		return
	}

	cl := findPluginChangelog(name)
	if cl == "" {
		sendError(w, http.StatusNotFound, "NOT_FOUND", "changelog not available for "+name, nil)
		return
	}

	sendSuccess(w, http.StatusOK, map[string]string{
		"name":      name,
		"changelog": cl,
	}, nil)
}

// DownloadPluginDeb streams the compiled .deb file.
// GET /api/v2/plugins/{name}/download
func (h *PluginHandlers) DownloadPluginDeb(w http.ResponseWriter, r *http.Request) {
	name, ok := pluginNameParam(w, r)
	if !ok {
		return
	}

	debPath, debName := findPluginDeb(name)
	if debPath != "" {
		validated, err := validatePluginDebPath(debPath)
		if err != nil {
			sendError(w, http.StatusForbidden, "UNTRUSTED_PACKAGE", err.Error(), nil)
			return
		}
		debPath = validated
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		packageName, err := resolveAptInstallPackage(ctx, name, "", "")
		if err != nil {
			sendError(w, http.StatusNotFound, "DEB_NOT_FOUND",
				"Debian package not found locally or in APT for "+name, nil)
			return
		}
		dir, err := os.MkdirTemp("", "m3tal-plugin-download-")
		if err != nil {
			sendError(w, http.StatusInternalServerError, "TEMP_FAILED", err.Error(), nil)
			return
		}
		defer os.RemoveAll(dir)
		downloadedPath, downloadedName, err := downloadAptPluginDeb(ctx, dir, packageName)
		if err != nil {
			sendError(w, http.StatusBadGateway, "DEB_DOWNLOAD_FAILED",
				"Could not download "+packageName+" from APT: "+err.Error(), nil)
			return
		}
		debPath, debName = downloadedPath, downloadedName
	}

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", debName))
	w.Header().Set("Content-Type", "application/vnd.debian.binary-package")
	http.ServeFile(w, r, debPath)
}

// pluginStageDir is the private staging directory for package payloads
// before they reach dpkg/dpkg-deb. Exec call sites build their paths from
// this fixed root, never from request data, so package-manager argv stays
// constant.
const pluginStageDir = "/tmp/m3tal-plugin-install"

// pluginStageRoot and pluginInstallEUID are variables so tests can exercise
// the root-gated system install without root and without the shared /tmp
// staging path. Production always uses the values above.
var (
	pluginStageRoot   = pluginStageDir
	pluginInstallEUID = os.Geteuid
)

// pluginInstallMu serializes the whole stage → dpkg → cleanup sequence so
// concurrent installs cannot overwrite or delete each other's staged payload.
var pluginInstallMu sync.Mutex

// ensurePluginStageDir creates (or verifies) a private staging directory owned
// by the service user with no group/other access. A pre-existing directory
// with wrong ownership or permissions is rejected rather than reused, which
// prevents symlink/planting attacks in the shared temp dir.
func ensurePluginStageDir() error {
	if err := os.MkdirAll(pluginStageRoot, 0700); err != nil {
		return err
	}
	// Lstat: a pre-planted symlink (e.g. to /root) must be rejected, not followed.
	info, err := os.Lstat(pluginStageRoot)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("plugin staging dir %s has unsafe permissions", pluginStageRoot)
	}
	if st, ok := info.Sys().(*syscall.Stat_t); !ok || int(st.Uid) != os.Geteuid() {
		return fmt.Errorf("plugin staging dir %s is not owned by the service user", pluginStageRoot)
	}
	return nil
}

// stagePluginDeb copies a validated .deb into the staging directory under a
// fixed name so downstream package-manager invocations use constant argv.
func stagePluginDeb(debPath string) error {
	src, err := os.Open(debPath)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(filepath.Join(pluginStageRoot, "install.deb"), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer dst.Close()
	_, err = io.Copy(dst, src)
	return err
}

// aptInstallPackageCandidates lists package names to try for an APT download
// when no local .deb is staged. The catalog normally sends the exact mode
// package; these fallbacks keep direct API callers working.
func aptInstallPackageCandidates(name, mode, requested string) []string {
	candidates := make([]string, 0, 8)
	add := func(candidate string) {
		if candidate == "" {
			return
		}
		if _, err := sanitizePluginName(candidate); err != nil {
			return
		}
		for _, existing := range candidates {
			if existing == candidate {
				return
			}
		}
		candidates = append(candidates, candidate)
	}

	add(requested)
	if requested != "" {
		// An explicit package is authoritative; never let a caller fall back to
		// the route name or a mode target and install a different plugin.
		return candidates
	}
	clean := strings.TrimPrefix(strings.TrimPrefix(name, "m3tal-plugin-"), "m3tal-")
	if mode != "" && mode != clean {
		add("m3tal-plugin-" + clean + "-" + mode)
	}
	for _, key := range []string{name, strings.TrimPrefix(name, "m3tal-")} {
		if meta, ok := pluginMetadataMap[key]; ok {
			add(meta.PackageName)
		}
	}
	add("m3tal-plugin-" + clean)
	if mode != "" && mode != clean {
		add("m3tal-plugin-" + mode)
	}
	return candidates
}

// resolveAptInstallPackage returns the first candidate the configured APT
// sources can provide.
func resolveAptInstallPackage(ctx context.Context, name, mode, requested string) (string, error) {
	candidates := aptInstallPackageCandidates(name, mode, requested)
	if len(candidates) == 0 {
		return "", fmt.Errorf("no candidate package names for %s", name)
	}
	found, err := QueryAptCandidates(ctx, candidates, false)
	if err != nil {
		return "", err
	}
	for _, candidate := range candidates {
		if cand, ok := found[candidate]; ok && cand.CandidateVersion != "" {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("no APT candidate for %s", strings.Join(candidates, ", "))
}

// downloadAptPluginDeb downloads an APT package with apt-get, which verifies
// the repository metadata, into dir. It returns the downloaded file and name.
func downloadAptPluginDeb(ctx context.Context, dir, packageName string) (string, string, error) {
	if _, err := sanitizePluginName(packageName); err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", "", err
	}
	cmd := exec.CommandContext(ctx, "apt-get", "download", packageName)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive", "LC_ALL=C")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", "", fmt.Errorf("apt-get download %s: %w: %s", packageName, err, strings.TrimSpace(string(out)))
	}
	matches, err := filepath.Glob(filepath.Join(dir, packageName+"_*.deb"))
	if err != nil || len(matches) == 0 {
		return "", "", fmt.Errorf("apt-get download %s produced no .deb", packageName)
	}
	if len(matches) != 1 {
		return "", "", fmt.Errorf("apt-get download %s produced %d .deb files", packageName, len(matches))
	}
	return matches[0], filepath.Base(matches[0]), nil
}

// resolveExtractedPluginDir finds the plugin payload directory inside an
// extracted .deb. Packages install under a plugin directory name, which can
// differ from the manifest identity: the mesh-node package ships
// "m3tal-mesh-node" with a "mesh-node" alias symlink. The returned path is the
// real directory, because copying the alias itself installs a relative
// symlink that is broken inside the user plugin directory. A symlinked or
// escaping payload path is rejected rather than followed outside the extract
// root.
func resolveExtractedPluginDir(extractDir, name string) (string, error) {
	pluginsRoot := filepath.Join(extractDir, "usr", "lib", "m3tal", "plugins")
	rootInfo, err := os.Lstat(pluginsRoot)
	if err != nil {
		return "", fmt.Errorf("plugin payload directory missing from package: %w", err)
	}
	if rootInfo.Mode()&os.ModeSymlink != 0 || !rootInfo.IsDir() {
		return "", fmt.Errorf("plugin payload root %q is not a real directory", pluginsRoot)
	}

	clean := strings.TrimPrefix(name, "m3tal-")
	candidates := make([]string, 0, 8)
	addCandidate := func(candidate string) {
		if candidate == "" {
			return
		}
		for _, existing := range candidates {
			if existing == candidate {
				return
			}
		}
		candidates = append(candidates, candidate)
	}
	addCandidate(name)
	addCandidate(clean)
	addCandidate("m3tal-" + clean)
	// Some payload folders use the process name rather than the catalog name
	// (docker-monitor installs from "m3tal-docker").
	for _, key := range []string{name, clean} {
		if meta, ok := pluginMetadataMap[key]; ok {
			addCandidate(meta.FolderName)
			addCandidate(meta.ProcessName)
			addCandidate(strings.TrimPrefix(meta.PackageName, "m3tal-plugin-"))
		}
	}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		resolved, err := filepath.EvalSymlinks(filepath.Join(pluginsRoot, candidate))
		if err != nil || !pathWithinDir(pluginsRoot, resolved) {
			continue
		}
		if info, err := os.Stat(resolved); err == nil && info.IsDir() {
			return resolved, nil
		}
	}
	return "", fmt.Errorf("plugin payload directory %q not found in package", name)
}

// pathWithinDir reports whether child resolves inside parent.
func pathWithinDir(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// pluginRunning reports whether the named plugin is running or starting. It
// reads the instance state under the instance lock.
func (h *PluginHandlers) pluginRunning(name string) bool {
	existing := h.Manager.GetPlugin(name)
	if existing == nil {
		return false
	}
	state, _, _ := existing.Snapshot()
	return state == plugins.StateRunning || state == plugins.StateStarting
}

// InstallPlugin installs a plugin package via system dpkg (root service) or
// user profile extraction.
// POST /api/v2/plugins/{name}/install
func (h *PluginHandlers) InstallPlugin(w http.ResponseWriter, r *http.Request) {
	name, ok := pluginNameParam(w, r)
	if !ok {
		return
	}

	var req struct {
		Method  string `json:"method"`  // "system" (default, root service) or "user"; "sudo" accepted as alias
		Mode    string `json:"mode"`    // optional mode e.g. "mesh", "node"
		Package string `json:"package"` // optional explicit package name
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	if req.Method == "" {
		req.Method = "system"
	}
	if req.Method == "sudo" {
		req.Method = "system"
	}
	if req.Package != "" {
		if _, err := sanitizePluginName(req.Package); err != nil {
			sendError(w, http.StatusBadRequest, "INVALID_PACKAGE", "invalid package name", nil)
			return
		}
	}
	if req.Mode != "" {
		if _, err := sanitizePluginName(req.Mode); err != nil {
			sendError(w, http.StatusBadRequest, "INVALID_MODE", "invalid install mode", nil)
			return
		}
	}

	installName := name
	if strings.HasPrefix(req.Package, "m3tal-plugin-") {
		if target := strings.TrimPrefix(req.Package, "m3tal-plugin-"); target != "" {
			installName = target
		}
	}
	searchTargets := []string{name}
	if req.Package != "" {
		// An explicit package is authoritative: the route name or a mode
		// target must not silently install a different package.
		searchTargets = []string{req.Package}
	} else if req.Mode != "" {
		// Do not fall back to the parent item's local .deb: a Node install
		// must resolve a Node package, and no local Node build should fall
		// through to APT rather than installing the Mesh viewer.
		searchTargets = []string{
			req.Mode,
			name + "-" + req.Mode,
			"m3tal-" + name + "-" + req.Mode,
			"m3tal-plugin-" + name + "-" + req.Mode,
		}
	}

	var debPath, debName string
	for _, target := range searchTargets {
		dp, dn := findPluginDeb(target)
		if dp != "" {
			debPath, debName = dp, dn
			break
		}
	}
	if debPath != "" {
		// Re-verify containment before the path reaches the filesystem or
		// package manager: the glob result must be a regular .deb inside a
		// trusted package directory.
		validated, err := validatePluginDebPath(debPath)
		if err != nil {
			sendError(w, http.StatusForbidden, "UNTRUSTED_PACKAGE", err.Error(), nil)
			return
		}
		debPath = validated
	}

	// Check privileges before staging or downloading.
	if req.Method == "system" && pluginInstallEUID() != 0 {
		sendError(w, http.StatusForbidden, "ROOT_REQUIRED",
			"system installs require the API service to run as root; use method \"user\" for user-space installs", nil)
		return
	}
	pluginInstallMu.Lock()
	defer pluginInstallMu.Unlock()
	if err := ensurePluginStageDir(); err != nil {
		sendError(w, http.StatusInternalServerError, "STAGING_FAILED", err.Error(), nil)
		return
	}
	defer os.RemoveAll(pluginStageRoot)

	if debPath == "" {
		// No locally built package: fetch the same package from the configured
		// APT sources. apt-get verifies the repository metadata, and the
		// download stays inside the private staging directory.
		downloadCtx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		packageName, err := resolveAptInstallPackage(downloadCtx, name, req.Mode, req.Package)
		if err != nil {
			sendError(w, http.StatusNotFound, "DEB_NOT_FOUND",
				"Debian package not found locally or in APT for "+installName, nil)
			return
		}
		aptDir := filepath.Join(pluginStageRoot, "apt")
		_ = os.RemoveAll(aptDir)
		downloadedPath, downloadedName, err := downloadAptPluginDeb(downloadCtx, aptDir, packageName)
		if err != nil {
			sendError(w, http.StatusBadGateway, "DEB_DOWNLOAD_FAILED",
				"Could not download "+packageName+" from APT: "+err.Error(), nil)
			return
		}
		debPath, debName = downloadedPath, downloadedName
	}
	if target := installNameFromDebFilename(debName); target != "" {
		installName = target
	}

	if err := stagePluginDeb(debPath); err != nil {
		sendError(w, http.StatusInternalServerError, "STAGING_FAILED", err.Error(), nil)
		return
	}

	// Gracefully stop plugin subprocess if currently running before updating binary
	wasRunning := h.pluginRunning(installName)
	if wasRunning {
		_ = h.Manager.StopPlugin(installName)
		time.Sleep(100 * time.Millisecond)
	}

	if req.Method == "system" {
		// System installs require the API service itself to run as root
		// (the systemd unit does); root was verified before staging.
		// dpkg/apt-get argv uses only fixed paths: the validated payload was
		// staged under a fixed private name, so no request-derived value
		// reaches the privileged command line.
		cmd := exec.Command("dpkg", "-i", filepath.Join(pluginStageRoot, "install.deb"))

		var stdoutBuf, stderrBuf bytes.Buffer
		cmd.Stdout = &stdoutBuf
		cmd.Stderr = &stderrBuf

		err := cmd.Run()
		if err != nil {
			errStr := stderrBuf.String()

			// If dpkg encountered dependency problems, automatically resolve and configure via apt-get install -f -y
			if strings.Contains(errStr, "dependency problems") || strings.Contains(errStr, "depends on") || strings.Contains(errStr, "unmet dependencies") {
				fixCmd := exec.Command("apt-get", "install", "-f", "-y")
				var fixOut, fixErr bytes.Buffer
				fixCmd.Stdout = &fixOut
				fixCmd.Stderr = &fixErr

				if fixCode := fixCmd.Run(); fixCode == nil {
					// Dependencies cleanly auto-resolved from APT keyring!
					goto SystemInstalled
				}
			}

			sendError(w, http.StatusInternalServerError, "INSTALL_FAILED", fmt.Sprintf("dpkg failed: %v: %s", err, errStr), nil)
			return
		}

	SystemInstalled:
	} else {
		// User space installation to ~/.config/m3tal/plugins/<name>
		home, err := os.UserHomeDir()
		if err != nil {
			sendError(w, http.StatusInternalServerError, "HOME_NOT_FOUND", err.Error(), nil)
			return
		}

		targetPluginDir := filepath.Join(home, ".config", "m3tal", "plugins", installName)
		_ = os.RemoveAll(targetPluginDir)
		_ = os.MkdirAll(filepath.Dir(targetPluginDir), 0755)

		// Extract the staged payload with constant argv.
		extractDir := filepath.Join(pluginStageRoot, "extract")
		_ = os.RemoveAll(extractDir)
		if err := os.MkdirAll(extractDir, 0700); err != nil {
			sendError(w, http.StatusInternalServerError, "TEMP_FAILED", err.Error(), nil)
			return
		}

		extractCmd := exec.Command("dpkg-deb", "-x", filepath.Join(pluginStageRoot, "install.deb"), filepath.Join(pluginStageRoot, "extract"))
		if out, err := extractCmd.CombinedOutput(); err != nil {
			sendError(w, http.StatusInternalServerError, "EXTRACT_FAILED", string(out), nil)
			return
		}

		sourceDir, err := resolveExtractedPluginDir(extractDir, installName)
		if err != nil {
			sendError(w, http.StatusInternalServerError, "PAYLOAD_NOT_FOUND",
				"Extracted package does not contain plugin directory for "+installName, nil)
			return
		}

		// Move to target
		cpCmd := exec.Command("cp", "-r", sourceDir, targetPluginDir)
		if out, err := cpCmd.CombinedOutput(); err != nil {
			sendError(w, http.StatusInternalServerError, "COPY_FAILED", string(out), nil)
			return
		}

		// Ensure binaries are executable
		binDir := filepath.Join(targetPluginDir, "bin")
		if entries, err := os.ReadDir(binDir); err == nil {
			for _, e := range entries {
				_ = os.Chmod(filepath.Join(binDir, e.Name()), 0755)
			}
		}
	}

	// Trigger re-discovery to reload new manifest and binary paths
	_, _ = h.Manager.Discover()
	invalidatePluginCatalogCache()

	// If plugin was running before update, restart it with the new version
	if wasRunning {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = h.Manager.StartPlugin(ctx, installName)
	}

	sendSuccess(w, http.StatusOK, map[string]any{
		"name":      installName,
		"installed": true,
		"package":   debName,
		"method":    req.Method,
	}, nil)
}

// dpkgStatusRemovable reports whether a dpkg package status (the
// db:Status-Status field) still has package files or pending configuration,
// i.e. `dpkg -r` has something to remove. "not-installed" and
// "config-files" (already removed, conffiles only) are not removable.
func dpkgStatusRemovable(status string) bool {
	switch status {
	case "installed", "unpacked", "half-configured", "half-installed",
		"triggers-awaited", "triggers-pending":
		return true
	}
	return false
}

// UninstallPlugin uninstalls a plugin.
// POST /api/v2/plugins/{name}/uninstall
func (h *PluginHandlers) UninstallPlugin(w http.ResponseWriter, r *http.Request) {
	name, ok := pluginNameParam(w, r)
	if !ok {
		return
	}

	var req struct {
		Method string `json:"method"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}

	// System package removal runs dpkg directly — the service executes as
	// root, so no sudo/password channel exists. "sudo" is accepted as an
	// alias for "system" for API compatibility.
	systemMethod := req.Method == "system" || req.Method == "sudo" || req.Method == ""
	pkgName := "m3tal-plugin-" + name
	systemInstalled := false
	if systemMethod {
		out, err := exec.Command("dpkg-query", "-W", "-f=${db:Status-Status}", pkgName).Output()
		systemInstalled = err == nil && dpkgStatusRemovable(strings.TrimSpace(string(out)))
	}
	// Refuse before touching anything (including stopping the plugin) if a
	// system package exists but the service cannot remove it.
	if systemInstalled && os.Geteuid() != 0 {
		sendError(w, http.StatusForbidden, "ROOT_REQUIRED",
			"system package "+pkgName+" is installed; removing it requires the API service to run as root", nil)
		return
	}

	// Stop plugin if running
	_ = h.Manager.StopPlugin(name)

	home, _ := os.UserHomeDir()
	userPluginDir := filepath.Join(home, ".config", "m3tal", "plugins", name)
	_, statErr := os.Stat(userPluginDir)
	userRemoved := statErr == nil && os.RemoveAll(userPluginDir) == nil

	systemRemoved := false
	if systemInstalled {
		if out, err := exec.Command("dpkg", "-r", pkgName).CombinedOutput(); err != nil {
			sendError(w, http.StatusInternalServerError, "UNINSTALL_FAILED",
				fmt.Sprintf("dpkg -r failed: %v: %s", err, out), nil)
			return
		}
		systemRemoved = true
	}

	// Re-discover
	_, _ = h.Manager.Discover()
	invalidatePluginCatalogCache()

	sendSuccess(w, http.StatusOK, map[string]any{
		"name":           name,
		"uninstalled":    userRemoved || systemRemoved,
		"user_removed":   userRemoved,
		"system_removed": systemRemoved,
	}, nil)
}
