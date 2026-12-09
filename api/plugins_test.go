package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jakej985-rgb/m3tal-core/pkg/plugins"
)

func TestListPlugins_Empty(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "m3tal-plugins-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	mgr := plugins.NewManager("v0.2.0", tempDir)
	h := NewPluginHandlers(mgr)

	req := httptest.NewRequest("GET", "/api/v2/plugins", nil)
	w := httptest.NewRecorder()

	h.ListPlugins(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Status string      `json:"status"`
		Data   []PluginDTO `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Status != "success" {
		t.Errorf("expected status 'success', got %q", resp.Status)
	}
	if len(resp.Data) != 0 {
		t.Errorf("expected 0 plugins, got %d", len(resp.Data))
	}
}

func TestListTabs_Empty(t *testing.T) {
	mgr := plugins.NewManager("v0.2.0")
	h := NewPluginHandlers(mgr)

	req := httptest.NewRequest("GET", "/api/v2/plugins/tabs", nil)
	w := httptest.NewRecorder()

	h.ListTabs(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp struct {
		Status string                  `json:"status"`
		Data   []plugins.PluginTabSpec `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if resp.Status != "success" {
		t.Errorf("expected success, got %q", resp.Status)
	}
}

func TestCollectPlugin_NotFound(t *testing.T) {
	mgr := plugins.NewManager("v0.2.0")
	h := NewPluginHandlers(mgr)

	req := httptest.NewRequest("GET", "/api/v2/plugins/nonexistent/collect", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "nonexistent")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	h.CollectPlugin(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestStartPlugin_NotFound(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "m3tal-test-plugin-start")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	mgr := plugins.NewManager("v0.2.0", tempDir)
	h := NewPluginHandlers(mgr)

	req := httptest.NewRequest("POST", "/api/v2/plugins/missing/start", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "missing")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	h.StartPlugin(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500 for missing plugin start, got %d", w.Code)
	}
}

func TestListPlugins_WithDiscovered(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "m3tal-plugins-disc")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a dummy plugin directory with plugin.yaml
	pDir := filepath.Join(tempDir, "dummy-plugin")
	_ = os.MkdirAll(pDir, 0755)

	manifestYAML := `
apiVersion: m3tal.io/v1alpha1
kind: Plugin
metadata:
  name: dummy-plugin
  version: "1.2.0"
  description: "A test dummy plugin"
spec:
  command: "./dummy"
  capabilities:
    - collector
`
	_ = os.WriteFile(filepath.Join(pDir, "plugin.yaml"), []byte(manifestYAML), 0644)

	mgr := plugins.NewManager("v0.2.0", tempDir)
	h := NewPluginHandlers(mgr)

	req := httptest.NewRequest("GET", "/api/v2/plugins", nil)
	w := httptest.NewRecorder()

	h.ListPlugins(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Status string      `json:"status"`
		Data   []PluginDTO `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	if len(resp.Data) != 1 {
		t.Fatalf("expected 1 discovered plugin, got %d", len(resp.Data))
	}
	if resp.Data[0].Name != "dummy-plugin" {
		t.Errorf("expected plugin name dummy-plugin, got %s", resp.Data[0].Name)
	}
	if resp.Data[0].State != plugins.StateStopped {
		t.Errorf("expected state stopped, got %s", resp.Data[0].State)
	}
}

func TestGetPluginCatalog(t *testing.T) {
	mgr := plugins.NewManager("v0.2.0")
	h := NewPluginHandlers(mgr)

	req := httptest.NewRequest("GET", "/api/v2/plugins/catalog", nil)
	w := httptest.NewRecorder()

	h.GetPluginCatalog(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Status string             `json:"status"`
		Data   []CatalogPluginDTO `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Data) == 0 {
		t.Fatalf("expected catalog items, got 0")
	}

	// Verify docker-monitor and the mesh catalog entry are present.
	foundDocker := false
	foundMesh := false
	for _, item := range resp.Data {
		if item.Name == "docker-monitor" {
			foundDocker = true
			if item.ProcessName != "m3tal-docker" {
				t.Errorf("expected processName m3tal-docker, got %s", item.ProcessName)
			}
			// APT candidate versions depend on the host's package indexes, so
			// this catalog-shape test does not assert a machine-specific version.
		}
		if item.Name == "mesh" {
			foundMesh = true
			if item.PackageName != "m3tal-plugin-mesh" {
				t.Errorf("expected mesh package m3tal-plugin-mesh, got %s", item.PackageName)
			}
			wantModes := map[string]string{
				"mesh": "m3tal-plugin-mesh",
				"node": "m3tal-plugin-mesh-node",
			}
			if len(item.Modes) != len(wantModes) {
				t.Errorf("expected %d modes for mesh, got %d", len(wantModes), len(item.Modes))
			}
			for _, mode := range item.Modes {
				wantPkg, ok := wantModes[mode.ID]
				if !ok {
					t.Errorf("unexpected mesh mode %q", mode.ID)
					continue
				}
				if mode.PackageName != wantPkg {
					t.Errorf("expected package %s for mesh mode %s, got %s", wantPkg, mode.ID, mode.PackageName)
				}
			}
		}
	}
	if !foundDocker {
		t.Errorf("expected docker-monitor in catalog")
	}
	if !foundMesh {
		t.Errorf("expected mesh in catalog")
	}
	if meta, ok := pluginMetadataMap["mesh"]; !ok || meta.PackageName != "m3tal-plugin-mesh" {
		t.Errorf("expected metadata alias mesh to resolve to m3tal-plugin-mesh, got %+v (found=%v)", meta, ok)
	}
}

// TestResolveModeDebMetadataUsesLocalDeb covers the no-APT user-space case: a
// locally built package must give the mode its own archive and version, and
// the local file the installer uses must win over a newer APT candidate.
func TestResolveModeDebMetadataUsesLocalDeb(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	debDir := filepath.Join(home, "apps", "m3tal-plugins")
	if err := os.MkdirAll(debDir, 0755); err != nil {
		t.Fatalf("create deb dir: %v", err)
	}
	const packageName = "m3tal-plugin-install-mode-test"
	const debName = packageName + "_0.5.2_amd64.deb"
	debPath := filepath.Join(debDir, debName)
	if err := os.WriteFile(debPath, []byte("!<arch>\n"), 0644); err != nil {
		t.Fatalf("write local deb: %v", err)
	}

	gotName, gotVersion := resolveModeDebMetadata(packageName, "0.6.0")
	if gotName != debName || gotVersion != "0.5.2" {
		t.Errorf("local deb metadata = (%q, %q), want (%q, 0.5.2)", gotName, gotVersion, debName)
	}

	if err := os.Remove(debPath); err != nil {
		t.Fatalf("remove local deb: %v", err)
	}
	gotName, gotVersion = resolveModeDebMetadata(packageName, "0.6.0")
	if gotName != packageName+"_0.6.0_amd64.deb" || gotVersion != "0.6.0" {
		t.Errorf("APT candidate metadata = (%q, %q), want (%q, 0.6.0)", gotName, gotVersion, packageName+"_0.6.0_amd64.deb")
	}

	gotName, gotVersion = resolveModeDebMetadata("m3tal-plugin-absent-install-mode-test", "")
	if gotName != "" || gotVersion != "" {
		t.Errorf("absent package metadata = (%q, %q), want empty", gotName, gotVersion)
	}
}

// TestBuildPluginCatalogDoesNotPersistModeDebMetadata guards the deep copy of
// modes in buildPluginCatalog. Without it, enriching one build writes the local
// .deb version into the package-level default catalog and later builds keep
// advertising an archive that no longer exists.
func TestBuildPluginCatalogDoesNotPersistModeDebMetadata(t *testing.T) {
	for _, path := range []string{
		"/home/m3tal/apps/m3tal-plugins",
		"/etc/m3tal/catalog.json",
		"/usr/share/m3tal/catalog.json",
	} {
		if _, err := os.Stat(path); err == nil {
			t.Skipf("global catalog path %s present; build test would not be hermetic", path)
		}
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	debDir := filepath.Join(home, "apps", "m3tal-plugins")
	if err := os.MkdirAll(debDir, 0755); err != nil {
		t.Fatalf("create deb dir: %v", err)
	}
	const packageName = "m3tal-plugin-catalog-build-test"
	const debName = packageName + "_0.5.2_amd64.deb"
	debPath := filepath.Join(debDir, debName)
	if err := os.WriteFile(debPath, []byte("!<arch>\n"), 0644); err != nil {
		t.Fatalf("write local deb: %v", err)
	}

	originalCatalog := defaultCatalogEntries
	defaultCatalogEntries = []CatalogPluginDTO{{
		Name:        "catalog-build-test",
		Title:       "Catalog Build Test",
		ProcessName: "m3tal-catalog-build-test",
		PackageName: packageName,
		Modes: []CatalogModeDTO{{
			ID:          "node",
			Label:       "Node",
			PackageName: packageName,
		}},
	}}
	defer func() { defaultCatalogEntries = originalCatalog }()

	h := NewPluginHandlers(plugins.NewManager("v0.25.3"))
	modeMetadata := func(entries []CatalogPluginDTO) (string, string) {
		for _, entry := range entries {
			if entry.Name != "catalog-build-test" {
				continue
			}
			for _, mode := range entry.Modes {
				if mode.ID == "node" {
					return mode.Version, mode.DebFilename
				}
			}
		}
		return "", ""
	}

	version, deb := modeMetadata(h.buildPluginCatalog(context.Background()))
	if version != "0.5.2" || !strings.Contains(deb, "0.5.2") {
		t.Fatalf("first catalog build mode metadata = (%q, %q), want 0.5.2", version, deb)
	}

	if err := os.Remove(debPath); err != nil {
		t.Fatalf("remove local deb: %v", err)
	}
	version, deb = modeMetadata(h.buildPluginCatalog(context.Background()))
	if version == "0.5.2" || strings.Contains(deb, "0.5.2") {
		t.Fatalf("mode metadata leaked into the package-level catalog: (%q, %q)", version, deb)
	}
}

// TestCatalogSourcesExcludeRetiredMeshClusterMode guards all three independent
// catalog owners: the generator, the embedded default catalog, and the GUI
// fallback. A retired mode reappearing in any one of them would otherwise
// escape tests that only exercise the API's default catalog.
func TestCatalogSourcesExcludeRetiredMeshClusterMode(t *testing.T) {
	sources := map[string]string{
		"catalog generator":        "../scripts/generate_catalog.py",
		"embedded default catalog": "plugins.go",
		"plugin UI fallback":       "../gui/src/pages/Plugins.jsx",
	}
	forbidden := []string{
		"m3tal-plugin-mesh-cluster",
		"mesh-cluster",
		`"cluster"`,
		`'cluster'`,
	}

	for label, path := range sources {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s (%s): %v", label, path, err)
		}
		for _, token := range forbidden {
			if strings.Contains(string(data), token) {
				t.Errorf("%s (%s) still references retired mesh cluster token %q", label, path, token)
			}
		}
	}
}

func TestCompareSemVer(t *testing.T) {
	tests := []struct {
		v1       string
		v2       string
		wantCmp  int
		wantType string
	}{
		{"0.5.1", "0.5.1", 0, "equal"},
		{"v0.5.1", "0.5.1", 0, "equal"},
		{"0.4.2", "0.5.1", -1, "minor"},
		{"0.5.0", "0.5.1", -1, "patch"},
		{"1.0.0", "0.5.1", 1, "major"},
		{"0.5.2", "0.5.1", 1, "patch"},
	}

	for _, tc := range tests {
		cmp, diffType := CompareSemVer(tc.v1, tc.v2)
		if cmp != tc.wantCmp || diffType != tc.wantType {
			t.Errorf("CompareSemVer(%q, %q) = (%d, %q), want (%d, %q)",
				tc.v1, tc.v2, cmp, diffType, tc.wantCmp, tc.wantType)
		}
	}
}

func TestStartPlugin_Discovered(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "m3tal-plugins-start-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	pDir := filepath.Join(tempDir, "mock-run")
	_ = os.MkdirAll(pDir, 0755)

	script := filepath.Join(pDir, "run.sh")
	scriptContent := `#!/bin/sh
while read -r line; do
  case "$line" in
    *'m3tal.init'*)
      echo '{"jsonrpc":"2.0","id":1,"result":{"name":"mock-run","version":"1.0.0","capabilities":["collector"]}}'
      ;;
    *)
      echo '{"jsonrpc":"2.0","id":99,"result":{}}'
      ;;
  esac
done
`
	_ = os.WriteFile(script, []byte(scriptContent), 0755)

	manifestYAML := fmt.Sprintf(`
apiVersion: m3tal.io/v1alpha1
kind: Plugin
metadata:
  name: mock-run
  version: 1.0.0
spec:
  command: %s
  capabilities:
    - collector
`, script)
	_ = os.WriteFile(filepath.Join(pDir, "plugin.yaml"), []byte(manifestYAML), 0644)

	mgr := plugins.NewManager("v0.2.0", tempDir)
	h := NewPluginHandlers(mgr)

	req := httptest.NewRequest("POST", "/api/v2/plugins/mock-run/start", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "mock-run")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	h.StartPlugin(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200 for discovered plugin start, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetPluginChangelog(t *testing.T) {
	mgr := plugins.NewManager("v0.2.0")
	h := NewPluginHandlers(mgr)

	pluginsToTest := []string{"docker-monitor", "compose", "stack-orchestrator", "ai-engine", "smart-disk"}
	for _, p := range pluginsToTest {
		req := httptest.NewRequest("GET", "/api/v2/plugins/"+p+"/changelog", nil)
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("name", p)
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		w := httptest.NewRecorder()
		h.GetPluginChangelog(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected 200 for plugin %s changelog, got %d: %s", p, w.Code, w.Body.String())
		}

		var resp struct {
			Status string `json:"status"`
			Data   struct {
				Name      string `json:"name"`
				Changelog string `json:"changelog"`
			} `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Errorf("failed to unmarshal changelog response for %s: %v", p, err)
		}
		if len(resp.Data.Changelog) == 0 {
			t.Errorf("expected non-empty changelog for %s", p)
		}
	}
}

// writeExtractedPluginPayload creates an extracted .deb plugin payload for
// tests. alias adds the manifest-name symlink real packages ship when the
// payload directory name differs from metadata.name.
func writeExtractedPluginPayload(t *testing.T, extractDir, dirName, manifestName, alias string) {
	t.Helper()
	dir := filepath.Join(extractDir, "usr", "lib", "m3tal", "plugins", dirName)
	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0755); err != nil {
		t.Fatalf("create payload dir: %v", err)
	}
	manifest := fmt.Sprintf("apiVersion: m3tal.io/v1alpha1\nkind: Plugin\nmetadata:\n  name: %s\n  version: \"0.7.1\"\nspec:\n  command: ./bin/%s\n", manifestName, manifestName)
	if err := os.WriteFile(filepath.Join(dir, "plugin.yaml"), []byte(manifest), 0644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	if alias != "" {
		if err := os.Symlink(dirName, filepath.Join(filepath.Dir(dir), alias)); err != nil {
			t.Fatalf("create alias symlink: %v", err)
		}
	}
}

// TestResolveExtractedPluginDirMeshNodePayload guards the Mesh -> Node
// user-space install path. The node package ships its payload as
// "m3tal-mesh-node" plus a "mesh-node" alias symlink, while the catalog mode
// id is "node". The resolver must return the real payload directory so the
// install does not copy a relative symlink that breaks in ~/.config.
func TestResolveExtractedPluginDirMeshNodePayload(t *testing.T) {
	extractDir := t.TempDir()
	writeExtractedPluginPayload(t, extractDir, "m3tal-mesh-node", "mesh-node", "mesh-node")

	for _, name := range []string{"mesh-node", "m3tal-mesh-node"} {
		got, err := resolveExtractedPluginDir(extractDir, name)
		if err != nil {
			t.Fatalf("resolve %q: %v", name, err)
		}
		info, err := os.Lstat(got)
		if err != nil {
			t.Fatalf("lstat %q: %v", got, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			t.Errorf("resolve %q returned the alias symlink %q; user-space install would copy a broken relative link", name, got)
		}
		if filepath.Base(got) != "m3tal-mesh-node" {
			t.Errorf("resolve %q = %q, want real payload directory m3tal-mesh-node", name, got)
		}
	}
}

func TestResolveExtractedPluginDirMeshViewerAlias(t *testing.T) {
	extractDir := t.TempDir()
	writeExtractedPluginPayload(t, extractDir, "m3tal-mesh", "mesh", "mesh")

	got, err := resolveExtractedPluginDir(extractDir, "mesh")
	if err != nil {
		t.Fatalf("resolve mesh: %v", err)
	}
	if filepath.Base(got) != "m3tal-mesh" {
		t.Errorf("resolve mesh = %q, want real payload directory m3tal-mesh", got)
	}
	if info, err := os.Lstat(got); err != nil {
		t.Fatalf("lstat %q: %v", got, err)
	} else if info.Mode()&os.ModeSymlink != 0 {
		t.Errorf("resolve mesh returned the alias symlink %q", got)
	}
}

// TestResolveExtractedPluginDirUsesProcessFolderName covers packages whose
// payload folder is named for the process rather than the catalog identity.
func TestResolveExtractedPluginDirUsesProcessFolderName(t *testing.T) {
	extractDir := t.TempDir()
	writeExtractedPluginPayload(t, extractDir, "m3tal-docker", "docker-monitor", "")

	got, err := resolveExtractedPluginDir(extractDir, "docker-monitor")
	if err != nil {
		t.Fatalf("resolve docker-monitor payload: %v", err)
	}
	if filepath.Base(got) != "m3tal-docker" {
		t.Errorf("resolved payload = %q, want m3tal-docker", got)
	}
}

func TestResolveExtractedPluginDirRejectsEscapingAlias(t *testing.T) {
	extractDir := t.TempDir()
	pluginsRoot := filepath.Join(extractDir, "usr", "lib", "m3tal", "plugins")
	if err := os.MkdirAll(pluginsRoot, 0755); err != nil {
		t.Fatalf("create plugins root: %v", err)
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "plugin.yaml"), []byte("kind: Plugin\n"), 0644); err != nil {
		t.Fatalf("write outside manifest: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(pluginsRoot, "mesh-node")); err != nil {
		t.Fatalf("create escaping symlink: %v", err)
	}

	if got, err := resolveExtractedPluginDir(extractDir, "mesh-node"); err == nil {
		t.Fatalf("resolve escaping alias = %q, want error", got)
	}
}

func TestResolveExtractedPluginDirRejectsSymlinkedPayloadRoot(t *testing.T) {
	extractDir := t.TempDir()
	outside := t.TempDir()
	if err := os.MkdirAll(filepath.Join(outside, "mesh-node", "bin"), 0755); err != nil {
		t.Fatalf("create outside payload: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outside, "mesh-node", "plugin.yaml"), []byte("kind: Plugin\n"), 0644); err != nil {
		t.Fatalf("write outside manifest: %v", err)
	}
	parent := filepath.Join(extractDir, "usr", "lib", "m3tal")
	if err := os.MkdirAll(parent, 0755); err != nil {
		t.Fatalf("create payload parent: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(parent, "plugins")); err != nil {
		t.Fatalf("create outside payload root symlink: %v", err)
	}

	if got, err := resolveExtractedPluginDir(extractDir, "mesh-node"); err == nil {
		t.Fatalf("resolve with symlinked payload root = %q, want error", got)
	}
}
