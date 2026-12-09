package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/jakej985-rgb/m3tal-core/pkg/plugins"
)

func TestAptInstallPackageCandidates(t *testing.T) {
	tests := []struct {
		name      string
		mode      string
		requested string
		want      []string
	}{
		{"mesh-node", "", "m3tal-plugin-mesh-node", []string{"m3tal-plugin-mesh-node"}},
		{"mesh-node", "", "", []string{"m3tal-plugin-mesh-node"}},
		{"mesh", "node", "", []string{"m3tal-plugin-mesh-node", "m3tal-plugin-mesh", "m3tal-plugin-node"}},
		{"mesh", "mesh", "", []string{"m3tal-plugin-mesh"}},
		{"docker-monitor", "", "", []string{"m3tal-plugin-docker-monitor"}},
		{"m3tal-docker", "", "", []string{"m3tal-plugin-docker-monitor", "m3tal-plugin-docker"}},
	}
	for _, tt := range tests {
		got := aptInstallPackageCandidates(tt.name, tt.mode, tt.requested)
		if strings.Join(got, ",") != strings.Join(tt.want, ",") {
			t.Errorf("aptInstallPackageCandidates(%q, %q, %q) = %v, want %v",
				tt.name, tt.mode, tt.requested, got, tt.want)
		}
	}
}

func writeTestExecutable(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0755); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func fakeAptEnvironment(t *testing.T, debSource string) {
	t.Helper()
	fakeBin := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(fakeBin, 0755); err != nil {
		t.Fatalf("create fake bin: %v", err)
	}
	writeTestExecutable(t, filepath.Join(fakeBin, "apt-cache"), `#!/bin/sh
set -eu
	pkg="${2:-}"
if [ -z "$pkg" ]; then
  echo "missing package" >&2
  exit 2
fi
case "$pkg" in
  m3tal-plugin-mesh-node|m3tal-plugin-apt-download-test) ;;
  *)
    echo "N: Unable to locate package $pkg" >&2
    exit 100
    ;;
esac
cat <<EOF
$pkg:
  Installed: (none)
  Candidate: 1.2.3
  Version table:
     1.2.3 500
        500 https://example.invalid stable/main amd64 Packages
EOF
`)
	writeTestExecutable(t, filepath.Join(fakeBin, "apt-get"), `#!/bin/sh
set -eu
if [ "${1:-}" != "download" ] || [ -z "${2:-}" ]; then
  echo "unexpected args" >&2
  exit 2
fi
cp "$FAKE_DEB_SOURCE" "$PWD/${2}_1.2.3_amd64.deb"
`)
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_DEB_SOURCE", debSource)
}

func TestDownloadAptPluginDeb(t *testing.T) {
	fakeBin := t.TempDir()
	source := filepath.Join(t.TempDir(), "source.deb")
	if err := os.WriteFile(source, []byte("deb-bytes"), 0644); err != nil {
		t.Fatalf("write source deb: %v", err)
	}
	writeTestExecutable(t, filepath.Join(fakeBin, "apt-get"), `#!/bin/sh
set -eu
if [ "${1:-}" != "download" ] || [ -z "${2:-}" ]; then
  echo "unexpected args" >&2
  exit 2
fi
cp "$FAKE_DEB_SOURCE" "$PWD/${2}_1.2.3_amd64.deb"
`)
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_DEB_SOURCE", source)

	outDir := filepath.Join(t.TempDir(), "apt")
	gotPath, gotName, err := downloadAptPluginDeb(context.Background(), outDir, "m3tal-plugin-apt-test")
	if err != nil {
		t.Fatalf("downloadAptPluginDeb: %v", err)
	}
	if gotName != "m3tal-plugin-apt-test_1.2.3_amd64.deb" {
		t.Errorf("downloaded name = %q, want m3tal-plugin-apt-test_1.2.3_amd64.deb", gotName)
	}
	if filepath.Dir(gotPath) != outDir {
		t.Errorf("downloaded path = %q, want under %q", gotPath, outDir)
	}
	data, err := os.ReadFile(gotPath)
	if err != nil {
		t.Fatalf("read downloaded deb: %v", err)
	}
	if string(data) != "deb-bytes" {
		t.Errorf("downloaded bytes = %q, want deb-bytes", data)
	}
}

func TestDownloadAptPluginDebFailure(t *testing.T) {
	fakeBin := t.TempDir()
	writeTestExecutable(t, filepath.Join(fakeBin, "apt-get"), `#!/bin/sh
echo "E: Unable to locate package" >&2
exit 100
`)
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))

	_, _, err := downloadAptPluginDeb(context.Background(), t.TempDir(), "m3tal-plugin-missing")
	if err == nil || !strings.Contains(err.Error(), "apt-get download") {
		t.Fatalf("expected apt-get download error, got %v", err)
	}
}

// TestInstallPluginUserDownloadsAptDeb covers the deployment case where the
// umbrella repo has no locally built mesh-node package: the user-space install
// must fetch the same package from APT and still resolve the deb's
// mesh-node -> m3tal-mesh-node payload alias.
func TestInstallPluginUserDownloadsAptDeb(t *testing.T) {
	for _, dir := range pluginDebCandidateDirs() {
		if matches, _ := filepath.Glob(filepath.Join(dir, "m3tal-plugin-mesh-node*.deb")); len(matches) > 0 {
			t.Skipf("local mesh-node deb present in %s; APT fallback would not be exercised", dir)
		}
	}
	if _, err := exec.LookPath("dpkg-deb"); err != nil {
		t.Skip("dpkg-deb not installed")
	}

	work := t.TempDir()
	pkgRoot := filepath.Join(work, "pkg")
	pluginsRoot := filepath.Join(pkgRoot, "usr", "lib", "m3tal", "plugins")
	payload := filepath.Join(pluginsRoot, "m3tal-mesh-node")
	if err := os.MkdirAll(filepath.Join(payload, "bin"), 0755); err != nil {
		t.Fatalf("create payload: %v", err)
	}
	manifest := `apiVersion: m3tal.io/v1
kind: Plugin
metadata:
  name: mesh-node
  version: 1.2.3
spec:
  process:
    command: ["./bin/mesh-node"]
`
	if err := os.WriteFile(filepath.Join(payload, "plugin.yaml"), []byte(manifest), 0644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(payload, "bin", "mesh-node"), []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("write binary: %v", err)
	}
	if err := os.Symlink("m3tal-mesh-node", filepath.Join(pluginsRoot, "mesh-node")); err != nil {
		t.Fatalf("create payload alias: %v", err)
	}
	controlDir := filepath.Join(pkgRoot, "DEBIAN")
	if err := os.MkdirAll(controlDir, 0755); err != nil {
		t.Fatalf("create control dir: %v", err)
	}
	control := "Package: m3tal-plugin-mesh-node\nVersion: 1.2.3\nArchitecture: amd64\nMaintainer: Test <test@example.com>\nDescription: mesh node install test\n"
	if err := os.WriteFile(filepath.Join(controlDir, "control"), []byte(control), 0644); err != nil {
		t.Fatalf("write control: %v", err)
	}
	debPath := filepath.Join(work, "mesh-node.deb")
	if out, err := exec.Command("dpkg-deb", "--build", pkgRoot, debPath).CombinedOutput(); err != nil {
		t.Fatalf("build test deb: %v: %s", err, out)
	}

	fakeAptEnvironment(t, debPath)
	InvalidateAptCache()
	t.Cleanup(InvalidateAptCache)

	cases := []struct {
		name string
		body string
	}{
		{"explicit package", `{"method":"user","package":"m3tal-plugin-mesh-node","mode":"node"}`},
		{"mode only", `{"method":"user","mode":"node"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			parentDir := filepath.Join(home, "apps", "m3tal-plugins")
			if err := os.MkdirAll(parentDir, 0755); err != nil {
				t.Fatalf("create parent package dir: %v", err)
			}
			// A local Mesh viewer package must not satisfy a request for the
			// Node package just because the route name is the parent item.
			if err := os.WriteFile(filepath.Join(parentDir, "m3tal-plugin-mesh_9.9.9_amd64.deb"), []byte("not a real deb"), 0644); err != nil {
				t.Fatalf("write parent decoy deb: %v", err)
			}

			h := NewPluginHandlers(plugins.NewManager("v0.25.3"))
			req := httptest.NewRequest(http.MethodPost, "/api/v2/plugins/mesh/install", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("name", "mesh")
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			rec := httptest.NewRecorder()
			h.InstallPlugin(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("install status = %d, body = %s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), "m3tal-plugin-mesh-node_1.2.3_amd64.deb") {
				t.Errorf("response did not report the downloaded package: %s", rec.Body.String())
			}
			var resp struct {
				Data struct {
					Name string `json:"name"`
				} `json:"data"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("decode install response: %v", err)
			}
			if resp.Data.Name != "mesh-node" {
				t.Errorf("installed name = %q, want mesh-node", resp.Data.Name)
			}

			target := filepath.Join(home, ".config", "m3tal", "plugins", "mesh-node")
			info, err := os.Lstat(filepath.Join(target, "plugin.yaml"))
			if err != nil {
				t.Fatalf("installed manifest: %v", err)
			}
			if !info.Mode().IsRegular() {
				t.Errorf("installed manifest is not a regular file: mode %v", info.Mode())
			}
			info, err = os.Stat(filepath.Join(target, "bin", "mesh-node"))
			if err != nil || info.Mode().Perm()&0100 == 0 {
				t.Errorf("installed binary missing or not executable: info=%v err=%v", info, err)
			}
		})
	}
}

// TestDownloadPluginDebFallsBackToApt covers the card's APT-only download
// link: when no local .deb is staged, the endpoint must serve the APT package
// instead of returning DEB_NOT_FOUND.
func TestDownloadPluginDebFallsBackToApt(t *testing.T) {
	source := filepath.Join(t.TempDir(), "download.deb")
	if err := os.WriteFile(source, []byte("deb-download-bytes"), 0644); err != nil {
		t.Fatalf("write download source: %v", err)
	}
	fakeAptEnvironment(t, source)
	home := t.TempDir()
	t.Setenv("HOME", home)
	InvalidateAptCache()
	t.Cleanup(InvalidateAptCache)

	h := NewPluginHandlers(plugins.NewManager("v0.25.3"))
	req := httptest.NewRequest(http.MethodGet, "/api/v2/plugins/m3tal-plugin-apt-download-test/download", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "m3tal-plugin-apt-download-test")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()
	h.DownloadPluginDeb(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("download status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); got != "deb-download-bytes" {
		t.Errorf("downloaded body = %q, want deb-download-bytes", got)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "m3tal-plugin-apt-download-test_1.2.3_amd64.deb") {
		t.Errorf("Content-Disposition = %q, want downloaded filename", cd)
	}
}

// systemInstallFixture is an isolated environment for the method=system
// install path: a temp HOME with a Node .deb and a newer Mesh viewer decoy, a
// fake dpkg that records its argv and staged payload, failing apt stubs, and a
// private staging root. The real dpkg and APT never run, so the test needs
// neither root, network access, nor a real system install.
type systemInstallFixture struct {
	handler   *PluginHandlers
	home      string
	stageRoot string
	argsPath  string
	payload   string
	calls     string
}

func newSystemInstallFixture(t *testing.T) *systemInstallFixture {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, dir := range pluginDebCandidateDirs() {
		if matches, _ := filepath.Glob(filepath.Join(dir, "m3tal-plugin-mesh-node_*.deb")); len(matches) > 0 {
			t.Skipf("real mesh-node package present in %s; install would not be hermetic", dir)
		}
	}

	debDir := filepath.Join(home, "apps", "m3tal-plugins")
	if err := os.MkdirAll(debDir, 0755); err != nil {
		t.Fatalf("create package dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(debDir, "m3tal-plugin-mesh-node_1.2.3_amd64.deb"), []byte("node-package-bytes"), 0644); err != nil {
		t.Fatalf("write node deb: %v", err)
	}
	// The newer Mesh viewer .deb shares the card name and must never win a
	// Node install.
	if err := os.WriteFile(filepath.Join(debDir, "m3tal-plugin-mesh_9.9.9_amd64.deb"), []byte("mesh-viewer-bytes"), 0644); err != nil {
		t.Fatalf("write mesh viewer decoy deb: %v", err)
	}

	recordDir := t.TempDir()
	binDir := filepath.Join(recordDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatalf("create fake bin: %v", err)
	}
	f := &systemInstallFixture{
		home:      home,
		stageRoot: filepath.Join(t.TempDir(), "stage"),
		argsPath:  filepath.Join(recordDir, "dpkg.args"),
		payload:   filepath.Join(recordDir, "dpkg.payload"),
		calls:     filepath.Join(recordDir, "dpkg.calls"),
	}
	writeTestExecutable(t, filepath.Join(binDir, "dpkg"), `#!/bin/sh
set -eu
printf '%s\n' "$@" > "$FAKE_DPKG_ARGS"
cp "$2" "$FAKE_DPKG_PAYLOAD"
printf 'call\n' >> "$FAKE_DPKG_CALLS"
`)
	// A local Node .deb must always satisfy the request; if lookup ever misses
	// it, fail fast instead of reaching the host package manager.
	for _, tool := range []string{"apt-cache", "apt-get"} {
		writeTestExecutable(t, filepath.Join(binDir, tool), `#!/bin/sh
echo "unexpected apt call: $0 $*" >&2
exit 1
`)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_DPKG_ARGS", f.argsPath)
	t.Setenv("FAKE_DPKG_PAYLOAD", f.payload)
	t.Setenv("FAKE_DPKG_CALLS", f.calls)

	prevStage, prevEUID := pluginStageRoot, pluginInstallEUID
	pluginStageRoot = f.stageRoot
	pluginInstallEUID = func() int { return 0 }
	t.Cleanup(func() {
		pluginStageRoot = prevStage
		pluginInstallEUID = prevEUID
	})

	// A private plugin dir keeps manager discovery off the host state.
	f.handler = NewPluginHandlers(plugins.NewManager("v0.25.3", t.TempDir()))
	return f
}

func (f *systemInstallFixture) install(t *testing.T, routeName, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v2/plugins/"+routeName+"/install", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", routeName)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()
	f.handler.InstallPlugin(rec, req)
	return rec
}

// TestInstallPluginSystemModeNodeStagesNodePackage covers the Node card's
// default install request: method "system" with the Node package and mode.
// The parent Mesh viewer .deb sits first in the package directory, so a lookup
// that falls back to the route name hands the wrong package to dpkg. Both the
// card body and a mode-only body must install the Node package.
func TestInstallPluginSystemModeNodeStagesNodePackage(t *testing.T) {
	cases := []struct {
		name  string
		route string
		body  string
	}{
		{"card request", "mesh-node", `{"method":"system","package":"m3tal-plugin-mesh-node","mode":"node"}`},
		{"legacy card route", "mesh", `{"method":"system","package":"m3tal-plugin-mesh-node","mode":"node"}`},
		{"mode only", "mesh", `{"method":"system","mode":"node"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newSystemInstallFixture(t)
			rec := f.install(t, tc.route, tc.body)

			if rec.Code != http.StatusOK {
				t.Fatalf("system install status = %d, body = %s", rec.Code, rec.Body.String())
			}
			var resp struct {
				Data struct {
					Name      string `json:"name"`
					Method    string `json:"method"`
					Package   string `json:"package"`
					Installed bool   `json:"installed"`
				} `json:"data"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("decode install response: %v", err)
			}
			if resp.Data.Name != "mesh-node" || !resp.Data.Installed || resp.Data.Method != "system" {
				t.Errorf("install response = %+v, want mesh-node installed via system", resp.Data)
			}
			if resp.Data.Package != "m3tal-plugin-mesh-node_1.2.3_amd64.deb" {
				t.Errorf("installed package = %q, want the Node package", resp.Data.Package)
			}

			args, err := os.ReadFile(f.argsPath)
			if err != nil {
				t.Fatalf("read recorded dpkg args: %v", err)
			}
			wantArgs := "-i\n" + filepath.Join(f.stageRoot, "install.deb") + "\n"
			if string(args) != wantArgs {
				t.Errorf("dpkg argv = %q, want %q", args, wantArgs)
			}
			calls, err := os.ReadFile(f.calls)
			if err != nil {
				t.Fatalf("read dpkg call log: %v", err)
			}
			if string(calls) != "call\n" {
				t.Errorf("dpkg call log = %q, want one call", calls)
			}
			staged, err := os.ReadFile(f.payload)
			if err != nil {
				t.Fatalf("read staged payload: %v", err)
			}
			if !bytes.Equal(staged, []byte("node-package-bytes")) {
				t.Errorf("staged payload = %q, want the Node package bytes", staged)
			}
			if _, err := os.Stat(filepath.Join(f.home, ".config", "m3tal", "plugins", "mesh-node")); !os.IsNotExist(err) {
				t.Errorf("system install must not write a user plugin dir: err=%v", err)
			}
		})
	}
}

// TestInstallPluginSystemRejectsNonRoot guards the privilege half of the
// system path: without root, the request must fail before staging or running
// dpkg, even when the package is present locally.
func TestInstallPluginSystemRejectsNonRoot(t *testing.T) {
	f := newSystemInstallFixture(t)
	pluginInstallEUID = func() int { return 1000 }

	rec := f.install(t, "mesh-node", `{"method":"system","package":"m3tal-plugin-mesh-node","mode":"node"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-root system install status = %d, want 403; body = %s", rec.Code, rec.Body.String())
	}
	var resp APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if resp.Error == nil || resp.Error.Code != "ROOT_REQUIRED" {
		t.Errorf("error response = %+v, want ROOT_REQUIRED", resp.Error)
	}
	if _, err := os.Stat(f.argsPath); !os.IsNotExist(err) {
		t.Errorf("dpkg ran for a non-root system install: err=%v", err)
	}
	if _, err := os.Stat(f.stageRoot); !os.IsNotExist(err) {
		t.Errorf("staging directory created for a non-root system install: err=%v", err)
	}
}
