package plugins

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPluginDiscovery(t *testing.T) {
	tempDir := t.TempDir()

	mockPluginDir := filepath.Join(tempDir, "mock-plugin")
	if err := os.MkdirAll(mockPluginDir, 0755); err != nil {
		t.Fatalf("Failed to create mock plugin dir: %v", err)
	}

	manifestContent := `
apiVersion: m3tal.io/v1alpha1
kind: Plugin
metadata:
  name: test-sensor
  version: 0.1.0
  description: Temperature sensors
spec:
  command: ./sensor.sh
  capabilities:
    - collector
`
	if err := os.WriteFile(filepath.Join(mockPluginDir, "plugin.yaml"), []byte(manifestContent), 0644); err != nil {
		t.Fatalf("Failed to write plugin.yaml: %v", err)
	}

	mgr := NewManager("1.0.0", tempDir)
	discovered, err := mgr.Discover()
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}

	if len(discovered) != 1 {
		t.Fatalf("Expected 1 discovered plugin, got %d", len(discovered))
	}

	if discovered[0].Metadata.Name != "test-sensor" {
		t.Errorf("Expected name 'test-sensor', got %q", discovered[0].Metadata.Name)
	}
	if !discovered[0].HasCapability(CapabilityCollector) {
		t.Errorf("Expected capability 'collector'")
	}
}

func TestPluginSubprocessLifecycle(t *testing.T) {
	tempDir := t.TempDir()

	mockPluginDir := filepath.Join(tempDir, "echo-plugin")
	if err := os.MkdirAll(mockPluginDir, 0755); err != nil {
		t.Fatalf("Failed to create mock plugin dir: %v", err)
	}

	// Create a mock shell script that speaks JSON-RPC 2.0
	scriptContent := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    *'"method":"m3tal.init"'*)
      echo '{"jsonrpc":"2.0","id":1,"result":{"name":"echo-plugin","version":"1.0.0","capabilities":["collector"]}}'
      ;;
    *'"method":"m3tal.collect"'*)
      echo '{"jsonrpc":"2.0","id":2,"result":{"status":"ok","metrics":[{"name":"temp_celsius","value":42.5,"unit":"C"}]}}'
      ;;
    *)
      echo '{"jsonrpc":"2.0","id":0,"error":{"code":-32601,"message":"Method not found"}}'
      ;;
  esac
done
`
	scriptPath := filepath.Join(mockPluginDir, "run.sh")
	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("Failed to write mock script: %v", err)
	}

	manifest := PluginManifest{
		APIVersion: APIVersionV1Alpha1,
		Kind:       KindPlugin,
		Metadata: PluginMeta{
			Name: "echo-plugin",
		},
		Spec: PluginSpec{
			Command:      "./run.sh",
			Capabilities: []Capability{CapabilityCollector},
		},
		Dir: mockPluginDir,
	}

	inst := &PluginInstance{
		Manifest: manifest,
		State:    StateStopped,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := inst.Start(ctx, "1.0.0"); err != nil {
		t.Fatalf("Plugin start failed: %v", err)
	}

	if inst.State != StateRunning {
		t.Fatalf("Expected state StateRunning, got %s", inst.State)
	}

	// Test collect
	res, err := inst.Collect(ctx)
	if err != nil {
		t.Fatalf("Collect failed: %v", err)
	}

	if res.Status != "ok" {
		t.Errorf("Expected status ok, got %s", res.Status)
	}
	if len(res.Metrics) != 1 || res.Metrics[0].Value != 42.5 {
		t.Errorf("Expected metric temp_celsius=42.5, got %+v", res.Metrics)
	}

	// Clean up
	if err := inst.Stop(); err != nil {
		t.Fatalf("Plugin stop failed: %v", err)
	}

	if inst.State != StateStopped {
		t.Errorf("Expected state StateStopped after Stop(), got %s", inst.State)
	}
}

func TestDirectExecutionCanonicalName(t *testing.T) {
	tempDir := t.TempDir()
	mockPluginDir := filepath.Join(tempDir, "canonical-plugin")
	if err := os.MkdirAll(mockPluginDir, 0755); err != nil {
		t.Fatalf("Failed to create mock plugin dir: %v", err)
	}

	// Create binary named canonically m3tal-echo
	scriptContent := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    *'"method":"m3tal.init"'*)
      echo '{"jsonrpc":"2.0","id":1,"result":{"name":"echo","version":"1.0.0","capabilities":["collector"]}}'
      ;;
    *)
      echo '{"jsonrpc":"2.0","id":0,"result":{}}'
      ;;
  esac
done
`
	binaryPath := filepath.Join(mockPluginDir, "m3tal-echo")
	if err := os.WriteFile(binaryPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("Failed to write mock binary: %v", err)
	}

	manifest := PluginManifest{
		APIVersion: APIVersionV1Alpha1,
		Kind:       KindPlugin,
		Metadata: PluginMeta{
			Name: "echo",
		},
		Spec: PluginSpec{
			Command:      "./m3tal-echo",
			ProcessName:  "m3tal-echo",
			Capabilities: []Capability{CapabilityCollector},
		},
		Dir: mockPluginDir,
	}

	inst := &PluginInstance{
		Manifest: manifest,
		State:    StateStopped,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := inst.Start(ctx, "1.0.0"); err != nil {
		t.Fatalf("Plugin start failed: %v", err)
	}
	defer inst.Stop()

	if inst.State != StateRunning {
		t.Fatalf("Expected state StateRunning, got %s", inst.State)
	}
}

func TestManagerFullLifecycleIntegration(t *testing.T) {
	tempDir := t.TempDir()
	mockPluginDir := filepath.Join(tempDir, "mock-manager-plugin")
	if err := os.MkdirAll(mockPluginDir, 0755); err != nil {
		t.Fatalf("Failed to create mock plugin dir: %v", err)
	}

	manifestContent := `
apiVersion: m3tal.io/v1alpha1
kind: Plugin
metadata:
  name: mock-manager
  version: 1.0.0
  title: "Mock Manager"
spec:
  command: ./run.sh
  capabilities:
    - collector
    - ui_view
  ui:
    tabs:
      - id: mock-tab
        title: "Mock Tab"
`
	if err := os.WriteFile(filepath.Join(mockPluginDir, "plugin.yaml"), []byte(manifestContent), 0644); err != nil {
		t.Fatalf("Failed to write plugin.yaml: %v", err)
	}

	scriptContent := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    *'"method":"m3tal.init"'*)
      echo '{"jsonrpc":"2.0","id":1,"result":{"name":"mock-manager","version":"1.0.0","capabilities":["collector","ui_view"],"tabs":[{"id":"mock-tab","title":"Mock Tab"}]}}'
      ;;
    *'"method":"m3tal.collect"'*)
      echo '{"jsonrpc":"2.0","id":2,"result":{"status":"ok","tables":[{"name":"mock_table","columns":["a","b"],"rows":[["1","2"]]}]}}'
      ;;
    *)
      echo '{"jsonrpc":"2.0","id":0,"error":{"code":-32601,"message":"Method not found"}}'
      ;;
  esac
done
`
	scriptPath := filepath.Join(mockPluginDir, "run.sh")
	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("Failed to write mock script: %v", err)
	}

	mgr := NewManager("2.0.0", tempDir)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := mgr.LoadAndStart(ctx); err != nil {
		t.Fatalf("LoadAndStart failed: %v", err)
	}
	defer mgr.StopAll()

	active := mgr.GetAllPlugins()
	if len(active) == 0 {
		t.Fatalf("Expected at least 1 active plugin, found none")
	}

	var mockInst *PluginInstance
	for _, p := range active {
		if p.Manifest.Metadata.Name == "mock-manager" {
			mockInst = p
			break
		}
	}

	if mockInst == nil {
		t.Fatalf("mock-manager plugin not found in active plugins")
	}

	if mockInst.State != StateRunning {
		t.Fatalf("mock-manager not running, state=%s (error: %s)", mockInst.State, mockInst.LastError)
	}

	tabs := mgr.GetAllTabs()
	if len(tabs) == 0 {
		t.Errorf("Expected plugin tabs registered, got 0")
	}

	// Test Collect
	res, err := mockInst.Collect(ctx)
	if err != nil {
		t.Fatalf("mockInst.Collect failed: %v", err)
	}
	if len(res.Tables) == 0 {
		t.Errorf("Expected tables in collect result")
	}

}

func TestAutoDiscoveryAndAutoStart(t *testing.T) {
	tempDir := t.TempDir()

	mgr := NewManager("1.0.0", tempDir)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mgr.StartAutoDiscovery(ctx, 50*time.Millisecond)
	defer mgr.StopAll()

	if len(mgr.GetAllPlugins()) != 0 {
		t.Fatalf("expected 0 plugins initially")
	}

	// Dynamically add a new plugin while manager is running
	mockPluginDir := filepath.Join(tempDir, "auto-plugin")
	if err := os.MkdirAll(mockPluginDir, 0755); err != nil {
		t.Fatalf("Failed to create mock plugin dir: %v", err)
	}

	mockScript := filepath.Join(mockPluginDir, "run.sh")
	scriptContent := `#!/bin/sh
while read -r line; do
  case "$line" in
    *'m3tal.init'*)
      echo '{"jsonrpc":"2.0","id":1,"result":{"name":"auto-plugin","version":"0.1.0","capabilities":["collector"]}}'
      ;;
    *)
      echo '{"jsonrpc":"2.0","id":99,"result":{}}'
      ;;
  esac
done
`
	if err := os.WriteFile(mockScript, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("Failed to write mock script: %v", err)
	}

	manifestContent := fmt.Sprintf(`
apiVersion: m3tal.io/v1alpha1
kind: Plugin
metadata:
  name: auto-plugin
  version: 0.1.0
spec:
  command: %s
  capabilities:
    - collector
`, mockScript)

	if err := os.WriteFile(filepath.Join(mockPluginDir, "plugin.yaml"), []byte(manifestContent), 0644); err != nil {
		t.Fatalf("Failed to write plugin.yaml: %v", err)
	}

	// Wait for auto-discovery tick
	var p *PluginInstance
	for i := 0; i < 20; i++ {
		time.Sleep(25 * time.Millisecond)
		p = mgr.GetPlugin("auto-plugin")
		if p != nil {
			if state, _, _ := p.Snapshot(); state == StateRunning {
				break
			}
		}
	}

	if p == nil {
		t.Fatalf("auto-plugin was not sensed by auto-discovery")
	}
	if state, _, lastErr := p.Snapshot(); state != StateRunning {
		t.Fatalf("expected auto-plugin to auto-start, got state=%s (error: %s)", state, lastErr)
	}

	// Test explicit stop: should stay stopped and not be auto-restarted
	if err := mgr.StopPlugin("auto-plugin"); err != nil {
		t.Fatalf("failed to stop plugin: %v", err)
	}
	if state, _, _ := p.Snapshot(); state != StateStopped {
		t.Fatalf("expected state stopped, got %s", state)
	}

	time.Sleep(150 * time.Millisecond)
	if state, _, _ := p.Snapshot(); state != StateStopped {
		t.Fatalf("expected explicitly stopped plugin to remain stopped, got %s", state)
	}

	// Test explicit start: should start and clear ExplicitlyStopped
	if err := mgr.StartPlugin(ctx, "auto-plugin"); err != nil {
		t.Fatalf("failed to restart plugin: %v", err)
	}
	if state, _, _ := p.Snapshot(); state != StateRunning {
		t.Fatalf("expected state running after explicit start, got %s", state)
	}
}

func TestResolveCoreAPIKey(t *testing.T) {
	origKey := os.Getenv("M3TAL_API_KEY")
	origToken := os.Getenv("M3TAL_API_TOKEN")
	origApiToken := os.Getenv("API_TOKEN")
	defer func() {
		if origKey != "" {
			os.Setenv("M3TAL_API_KEY", origKey)
		} else {
			os.Unsetenv("M3TAL_API_KEY")
		}
		if origToken != "" {
			os.Setenv("M3TAL_API_TOKEN", origToken)
		} else {
			os.Unsetenv("M3TAL_API_TOKEN")
		}
		if origApiToken != "" {
			os.Setenv("API_TOKEN", origApiToken)
		} else {
			os.Unsetenv("API_TOKEN")
		}
	}()

	// 1. M3TAL_API_KEY takes top precedence
	os.Setenv("M3TAL_API_KEY", "key-from-m3tal-api-key")
	os.Setenv("M3TAL_API_TOKEN", "key-from-m3tal-api-token")
	os.Setenv("API_TOKEN", "key-from-api-token")
	if k := resolveCoreAPIKey(); k != "key-from-m3tal-api-key" {
		t.Errorf("expected key-from-m3tal-api-key, got %s", k)
	}

	// 2. M3TAL_API_TOKEN precedence when M3TAL_API_KEY is empty
	os.Unsetenv("M3TAL_API_KEY")
	if k := resolveCoreAPIKey(); k != "key-from-m3tal-api-token" {
		t.Errorf("expected key-from-m3tal-api-token, got %s", k)
	}

	// 3. API_TOKEN precedence when M3TAL_* are empty
	os.Unsetenv("M3TAL_API_TOKEN")
	if k := resolveCoreAPIKey(); k != "key-from-api-token" {
		t.Errorf("expected key-from-api-token, got %s", k)
	}

	// 4. File fallback
	os.Unsetenv("API_TOKEN")
	tempHome := t.TempDir()
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", tempHome)
	defer os.Setenv("HOME", origHome)

	configDir := filepath.Join(tempHome, ".config", "m3tal")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	cfgFile := filepath.Join(configDir, "api_keys.json")
	if err := os.WriteFile(cfgFile, []byte(`{"primary_token": "file-token-12345"}`), 0600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if k := resolveCoreAPIKey(); k != "file-token-12345" {
		t.Errorf("expected file-token-12345, got %s", k)
	}
}

func TestValidateManifestName(t *testing.T) {
	valid := []string{"docker", "mesh-node", "ai.bridge_2", "m3tal-plugin-x"}
	for _, n := range valid {
		if err := validateManifestName(n); err != nil {
			t.Errorf("validateManifestName(%q) = %v; want nil", n, err)
		}
	}
	invalid := []string{"", ".", "..", "a/b", `a\b`, "../evil", "a..b", "a b", "a;b", string([]byte{0}) + "x", "a\x7fb"}
	for _, n := range invalid {
		if err := validateManifestName(n); err == nil {
			t.Errorf("validateManifestName(%q) = nil; want error", n)
		}
	}
}

func TestDiscoverSkipsUnsafeManifestName(t *testing.T) {
	tempDir := t.TempDir()
	searchDir := filepath.Join(tempDir, "plugins")

	for _, name := range []string{"evil/../escape", "bad name", ".."} {
		dir := filepath.Join(searchDir, "p"+name[:1])
		_ = os.MkdirAll(dir, 0755)
		manifest := "apiVersion: m3tal.io/v1alpha1\nkind: Plugin\nmetadata:\n  name: " + name + "\nspec:\n  command: ./run.sh\n"
		if err := os.WriteFile(filepath.Join(dir, "plugin.yaml"), []byte(manifest), 0644); err != nil {
			t.Fatal(err)
		}
	}

	m := NewManager("test", searchDir)
	discovered, err := m.Discover()
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}
	for _, man := range discovered {
		if err := validateManifestName(man.Metadata.Name); err != nil {
			t.Errorf("discovered unsafe manifest name %q", man.Metadata.Name)
		}
	}
}
