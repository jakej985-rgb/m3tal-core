package api

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverManifestCatalogEntries(t *testing.T) {
	tmp := t.TempDir()
	pluginDir := filepath.Join(tmp, "m3tal-ops-console")
	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	manifest := `apiVersion: m3tal.io/v1alpha1
kind: Plugin
metadata:
  name: ops-console
  version: "0.1.2"
  title: "Ops Console"
  description: "Terminal and SSH console"
  package_name: "m3tal-plugin-ops-console"
spec:
  process_name: "m3tal-ops-console"
  capabilities:
    - collector
    - ui_view
  ui:
    category: "operations"
    category_title: "Operations"
`
	if err := os.WriteFile(filepath.Join(pluginDir, "plugin.yaml"), []byte(manifest), 0644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}

	entries := discoverManifestCatalogEntries([]string{tmp})
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	got := entries[0]
	if got.Name != "ops-console" || got.Title != "Ops Console" || got.PackageName != "m3tal-plugin-ops-console" {
		t.Fatalf("unexpected entry: %+v", got)
	}
	if got.ProcessName != "m3tal-ops-console" || got.Category != "Operations" || got.Status != "planned" {
		t.Fatalf("unexpected spec fields: %+v", got)
	}
	if len(got.Capabilities) != 2 {
		t.Fatalf("expected 2 capabilities, got %v", got.Capabilities)
	}
}

func TestMergeCatalogEntries_Deduplicates(t *testing.T) {
	base := []CatalogPluginDTO{
		{
			Name:        "mesh",
			ProcessName: "m3tal-mesh",
			PackageName: "m3tal-plugin-mesh",
			Modes: []CatalogModeDTO{
				{ID: "node", PackageName: "m3tal-plugin-mesh-node"},
			},
		},
	}
	extra := []CatalogPluginDTO{
		{Name: "mesh", ProcessName: "m3tal-mesh", PackageName: "m3tal-plugin-mesh"},
		{Name: "mesh-node", ProcessName: "m3tal-mesh-node", PackageName: "m3tal-plugin-mesh-node"},
		{Name: "ops-console", ProcessName: "m3tal-ops-console", PackageName: "m3tal-plugin-ops-console"},
	}

	merged := mergeCatalogEntries(base, extra)
	if len(merged) != 2 {
		t.Fatalf("expected 2 merged entries, got %d: %+v", len(merged), merged)
	}
	if merged[1].Name != "ops-console" {
		t.Fatalf("expected ops-console appended, got %s", merged[1].Name)
	}
}

func TestTitleCase(t *testing.T) {
	if got := titleCase("ops console"); got != "Ops Console" {
		t.Fatalf("titleCase(\"ops console\") = %q", got)
	}
	if got := titleCase(""); got != "" {
		t.Fatalf("titleCase(\"\") = %q", got)
	}
}
