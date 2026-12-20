package api

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/jakej985-rgb/m3tal-core/pkg/plugins"
	"gopkg.in/yaml.v3"
)

// catalogManifest is the subset of plugin.yaml needed to build a catalog
// entry. package_name is optional metadata not carried by plugins.PluginMeta.
type catalogManifest struct {
	Metadata struct {
		Name        string `yaml:"name"`
		Version     string `yaml:"version"`
		Title       string `yaml:"title"`
		Description string `yaml:"description"`
		PackageName string `yaml:"package_name"`
	} `yaml:"metadata"`
	Spec struct {
		ProcessName  string               `yaml:"process_name"`
		Capabilities []plugins.Capability `yaml:"capabilities"`
		UI           struct {
			Category      string `yaml:"category"`
			CategoryTitle string `yaml:"category_title"`
		} `yaml:"ui"`
	} `yaml:"spec"`
}

// catalogManifestDirs returns repos that hold <plugin>/plugin.yaml manifests.
func catalogManifestDirs() []string {
	home, _ := os.UserHomeDir()
	dirs := []string{}
	if env := os.Getenv("M3TAL_PLUGINS_REPO"); env != "" {
		dirs = append(dirs, env)
	}
	dirs = append(dirs,
		"/home/m3tal/apps/m3tal-plugins",
		filepath.Join(home, "apps", "m3tal-plugins"),
	)
	return dirs
}

// discoverManifestCatalogEntries builds catalog entries from */plugin.yaml.
func discoverManifestCatalogEntries(dirs []string) []CatalogPluginDTO {
	seen := map[string]bool{}
	var out []CatalogPluginDTO
	for _, dir := range dirs {
		matches, _ := filepath.Glob(filepath.Join(dir, "*", "plugin.yaml"))
		for _, mf := range matches {
			data, err := os.ReadFile(mf)
			if err != nil {
				continue
			}
			var m catalogManifest
			if yaml.Unmarshal(data, &m) != nil || m.Metadata.Name == "" {
				continue
			}
			if seen[m.Metadata.Name] {
				continue
			}
			seen[m.Metadata.Name] = true

			pkg := m.Metadata.PackageName
			if pkg == "" {
				pkg = "m3tal-plugin-" + m.Metadata.Name
			}
			proc := m.Spec.ProcessName
			if proc == "" {
				proc = "m3tal-" + m.Metadata.Name
			}
			title := m.Metadata.Title
			if title == "" {
				title = m.Metadata.Name
			}
			cat := m.Spec.UI.CategoryTitle
			if cat == "" {
				cat = titleCase(m.Spec.UI.Category)
			}
			if cat == "" {
				cat = "General"
			}
			out = append(out, CatalogPluginDTO{
				Name:         m.Metadata.Name,
				Title:        title,
				ProcessName:  proc,
				PackageName:  pkg,
				Category:     cat,
				Description:  m.Metadata.Description,
				Capabilities: m.Spec.Capabilities,
				Version:      "", // real version comes from APT candidate below
				Status:       "planned",
				AptCommand:   "sudo apt install -y " + pkg,
			})
		}
	}
	return out
}

// mergeCatalogEntries appends extra entries not already present in base.
// Entries match on name, process name or package name.
func mergeCatalogEntries(base, extra []CatalogPluginDTO) []CatalogPluginDTO {
	known := map[string]bool{}
	add := func(e CatalogPluginDTO) {
		for _, k := range []string{e.Name, e.ProcessName, e.PackageName} {
			if k != "" {
				known[k] = true
				known[strings.TrimPrefix(k, "m3tal-")] = true
			}
		}
		for _, m := range e.Modes {
			if m.PackageName != "" {
				known[m.PackageName] = true
			}
		}
	}
	for _, e := range base {
		add(e)
	}
	for _, e := range extra {
		if known[e.Name] || known[e.ProcessName] || known[e.PackageName] {
			continue
		}
		base = append(base, e)
		add(e)
	}
	return base
}

// discoverAptCatalogEntries synthesizes entries for m3tal-plugin-* packages in
// the APT index that no manifest or catalog entry covers. Packages that are
// variants of an existing entry (e.g. mesh-node for mesh) are skipped.
func discoverAptCatalogEntries(ctx context.Context, existing []CatalogPluginDTO) []CatalogPluginDTO {
	pkgs, err := DiscoverAptPlugins(ctx, false)
	if err != nil {
		return nil
	}
	var out []CatalogPluginDTO
	for _, p := range pkgs {
		if p.CandidateVersion == "" && p.InstalledVersion == "" {
			continue
		}
		covered := false
		for _, e := range existing {
			if e.PackageName == p.PackageName || strings.HasPrefix(p.PackageName, e.PackageName+"-") {
				covered = true
				break
			}
		}
		if covered {
			continue
		}
		name := strings.TrimPrefix(p.PackageName, "m3tal-plugin-")
		out = append(out, CatalogPluginDTO{
			Name:        name,
			Title:       titleCase(strings.ReplaceAll(name, "-", " ")),
			ProcessName: "m3tal-" + name,
			PackageName: p.PackageName,
			Category:    "General",
			Description: "M3TAL plugin " + name + " (discovered from APT).",
			Status:      "available",
			AptCommand:  "sudo apt install -y " + p.PackageName,
		})
	}
	return out
}

func titleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		runes := []rune(w)
		runes[0] = unicode.ToUpper(runes[0])
		words[i] = string(runes)
	}
	return strings.Join(words, " ")
}
