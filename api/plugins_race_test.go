package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jakej985-rgb/m3tal-core/pkg/plugins"
)

// TestPluginEndpointsWithStartStop calls the plugin list and tabs endpoints
// while a plugin starts, stops and is rediscovered. The race detector fails
// this test if an endpoint reads plugin instance state without the instance
// lock.
func TestPluginEndpointsWithStartStop(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "race-plugin")
	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		t.Fatalf("mkdir plugin dir: %v", err)
	}

	script := filepath.Join(pluginDir, "run.sh")
	scriptBody := "#!/bin/sh\nwhile read -r line; do\n  echo '{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"capabilities\":[\"collector\"],\"tabs\":[{\"id\":\"race-tab\",\"title\":\"Race\"}]}}'\ndone\n"
	if err := os.WriteFile(script, []byte(scriptBody), 0755); err != nil {
		t.Fatalf("write plugin script: %v", err)
	}

	manifest := fmt.Sprintf("apiVersion: m3tal.io/v1alpha1\nkind: Plugin\nmetadata:\n  name: race-plugin\n  version: 0.1.0\nspec:\n  command: %s\n  capabilities:\n    - collector\n", script)
	if err := os.WriteFile(filepath.Join(pluginDir, "plugin.yaml"), []byte(manifest), 0644); err != nil {
		t.Fatalf("write plugin manifest: %v", err)
	}

	mgr := plugins.NewManager("test", dir)
	if _, err := mgr.Discover(); err != nil {
		t.Fatalf("discover: %v", err)
	}
	h := NewPluginHandlers(mgr)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Keep starting, stopping and rediscovering the plugin for the whole
	// request loop, so the endpoint reads and the state writes overlap.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 5; i++ {
			_ = mgr.StartPlugin(ctx, "race-plugin")
			time.Sleep(5 * time.Millisecond)
			_ = mgr.StopPlugin("race-plugin")
			time.Sleep(5 * time.Millisecond)
			// Discovery replaces the manifest of a stopped plugin.
			_, _ = mgr.Discover()
		}
	}()

	endpoints := map[string]http.HandlerFunc{
		"list": h.ListPlugins,
		"tabs": h.ListTabs,
	}
	requests := 0
	for {
		select {
		case <-done:
			if requests == 0 {
				t.Fatal("no endpoint requests ran")
			}
			return
		default:
		}
		for name, handler := range endpoints {
			rec := httptest.NewRecorder()
			handler(rec, httptest.NewRequest(http.MethodGet, "/api/v2/plugins", nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("%s endpoint returned %d", name, rec.Code)
			}
			requests++
		}

		// Same lookup the collect and action handlers make, and the same
		// running check InstallPlugin makes: GetPlugin matches the manifest,
		// then reads the instance state.
		_ = h.pluginRunning("race-plugin")
	}
}
