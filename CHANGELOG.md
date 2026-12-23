# Changelog

All notable changes to **M3TAL Core** are documented in this file following the [Keep a Changelog](https://keepachangelog.com/) format and [Semantic Versioning](https://semver.org/).

---

## [Unreleased]

## [0.29.1] - 2026-12-23

Release v0.29.1 includes 1 commit.

### 🏗️ Architecture & Core System Primitives
- **docs: update m3tal-core core_version example to 0.29.0 (#186)** (`107c7c3c`): Update docs/PLUGIN_AUTHORING.md core_version example from 0.25.8 to 0.29.0 to match VERSION.

---

## [0.29.0] - 2026-12-21

### Fixed

- Added display-server (Wayland/X11) and desktop-environment detection to `m3tal-gui`, including `XAPP_FORCE_GTKWINDOW_ICON` for Linux Mint XFCE/Cinnamon/MATE window icons, `MOZ_ENABLE_WAYLAND=1` / `--ozone-platform-hint=auto` on Wayland, and `StartupNotify=true` in `m3tal.desktop`.

Release v0.29.0 includes 2 commits.

### 🎨 Web GUI & Dashboard
- **Merge pull request #184 from jakej985-rgb/feat/gui-launcher-de-wayland** (`33dad4f0`): feat(gui-launcher): detect desktop environment and Wayland/X11 session
- **feat(gui-launcher): detect desktop environment and Wayland/X11 session** (`44d8a093`)

---

## [0.28.0] - 2026-12-20

### Changed

- Updated the M3TAL Core desktop icon and GUI favicon to the pink-and-orange hexagonal `M` emblem (transparent squircle, installed as both SVG and 256×256 PNG).

### Added

- Expanded `m3tal-gui` browser detection to include `google-chrome-stable`, `brave`, Microsoft Edge, Vivaldi, Opera (`--app` mode), and Firefox / `firefox-esr` / LibreWolf (chromeless dedicated profile with `--class=m3tal`).

Release v0.28.0 includes 17 commits.

### 🚀 New Features & Capabilities
- **Merge pull request #182 from jakej985-rgb/feat/pink-orange-app-icon** (`791d99c4`): feat(branding): update app icon and favicon to pink-and-orange emblem
- **Merge remote-tracking branch 'origin/main' into feat/pink-orange-app-icon** (`7ebeb5aa`): # Conflicts: #	CHANGELOG.md
- **feat(branding): update app icon and favicon to pink-and-orange emblem** (`03d3284f`)
- **Merge pull request #180 from jakej985-rgb/release/v0.27.0** (`7396b3bd`): chore(release): bump version to v0.27.0
- **chore(release): bump version to v0.27.0** (`3ed975ba`)

### 🎨 Web GUI & Dashboard
- **Merge pull request #181 from jakej985-rgb/feat/m3tal-gui-firefox-fallback** (`0e2a6c48`): feat(gui-launcher): add Firefox chromeless window fallback
- **fix(gui-launcher): pass --name=m3tal to Firefox for Wayland grouping** (`4a354e3b`)
- **feat(gui-launcher): add common stock Linux browsers** (`e51346c6`)
- **feat(gui-launcher): include Microsoft Edge in app-mode detection** (`52524898`)
- **feat(gui-launcher): add Firefox chromeless window fallback** (`15e16cf9`)
- **Merge pull request #177 from jakej985-rgb/feat/restore-standalone-gui-launcher** (`91c43040`): feat(packaging): restore standalone m3tal-gui app-window launcher
- **fix(gui-launcher): support API_PORT env and user gui.env override** (`8fb8298b`)
- **feat(packaging): restore standalone m3tal-gui app-window launcher** (`8cdb66ef`)

### 🐛 Bug Fixes & Stability
- **Merge pull request #178 from jakej985-rgb/fix/release-changelog-generator** (`ac87eaee`): fix(scripts): promote [Unreleased] notes and drop changelog boilerplate
- **fix(scripts): match optional v-prefix in changelog release headings** (`682e728a`)
- **fix(ci): drop [skip ci] from bump PR commits so changelog runs** (`0c50990c`)
- **fix(scripts): promote [Unreleased] notes and drop changelog boilerplate** (`e9464305`)

---

## [0.27.0] - 2026-12-20

### Changed

- Scoped `make test`, `make vet`, and CI Go checks (`scripts/test-go.sh`, `scripts/vet-go.sh`) to this module's own packages, excluding Go code vendored under `gui/node_modules`.

### Added

- Plugin catalog now discovers plugins automatically from `m3tal-plugins/*/plugin.yaml` manifests and the APT `m3tal-plugin-*` index, so new plugins appear on the Plugins page without a hardcoded list; `generate_catalog.py` does the same.
- Settings endpoint now returns the primary API token (`api_token`) from the key store without persisting it to the settings file.

### Fixed
- Restored the standalone branded app-window launcher (`m3tal-gui` with Chromium/Chrome/Brave `--app` mode and `StartupWMClass=m3tal`, falling back to `xdg-open`) for the desktop entry instead of opening a plain browser tab.
- Fixed dashboard GPU temperature showing raw template syntax instead of the Fahrenheit value, and tidied temp/VRAM wrapping on the GPU stat card.
- Fixed System Specs reporting `1 Cores` on Linux by using `cpu.Counts(false)` for physical core count instead of `cpu.Info()[0].Cores`.
- Added Linux DRM/hwmon AMD GPU detection (supporting both `amdgpu` and legacy `radeon` drivers) and a generic `lspci` display controller fallback when `nvidia-smi` is unavailable.
- Use the neutral `docs/m3tal_logo.svg` icon path in Debian packaging.
- Plugin catalog loading verifies `catalog.json` against a pinned public key; unsigned, tampered, or re-signed-with-another-key files are rejected, logged once per path, and the built-in catalog is used instead.
- Build the CLI and API for the AMD64 v1 baseline with cgo disabled, and gate Debian releases on package installation and AVX-less API startup checks.
- Validate plugin names and package/mode parameters against path traversal before filesystem and `dpkg` operations (`api/validate.go`); reject `..`, separators, and oversized names at every `{name}` endpoint.
- `findPluginDeb` rejects traversal names and no longer searches the process working directory (`./plugins`); `M3TAL_PLUGINS_DIR` is now the supported override for extra plugin directories.
- Plugin discovery no longer scans `./plugins`, so running the binary from a repository checkout cannot auto-start planted plugins.
- Plugin subprocesses inherit a filtered environment (allowlisted variables only) instead of `os.Environ()`.
- `NormalizePermissions` rejects empty or unknown scopes instead of silently granting `*` full access.
- `KillProcess` refuses PID 1, the API's own PID, and protected system processes.
- HTTP server now sets `ReadHeaderTimeout`, `ReadTimeout`, and `IdleTimeout`; WebSocket `CheckOrigin` validates same-origin and `M3TAL_WS_ALLOWED_ORIGINS` instead of accepting any origin.
- API token comparisons use constant-time comparison.
- API listener supports direct TLS via `M3TAL_TLS_CERT`/`M3TAL_TLS_KEY` and warns on plaintext startup.
- Plugin UI static routes (`/plugins/{name}/...`) now require API authentication; an `m3tal_ui_token` cookie scoped to `/plugins/` covers iframe subresources.
- Plugin subprocesses receive a dedicated scoped API key (`m3tal-plugin-runtime`) instead of the primary full-access key when the state store is active.
- Request logger sanitizes control characters in URL paths to prevent log forging.
- GitHub Actions pinned to commit SHAs; `push-m3tal-api` authenticates via ephemeral `http.extraheader` (token no longer embedded in the remote URL) and uses `--force-with-lease` against the observed remote tip.
- API token is no longer accepted via `?token=` query parameter; browsers authenticate through an HttpOnly `m3tal_session` cookie (SameSite=Strict, `Secure` under TLS) that the server sets after the first header-authenticated request. The GUI keeps its token in memory only — `localStorage` is no longer used.
- Plugin manifest `metadata.name`, `spec.process_name`, and relative `spec.command` paths are validated at discovery/start; unsafe names are rejected instead of flowing into filesystem paths, symlink targets, and URLs.
- Legacy API keys with empty/unparseable permission columns are migrated to full access once at startup; `parsePermissions` now fails closed on corrupt data.
- Process naming uses `/proc/self/comm` instead of `unsafe`+`prctl`.
- Plugin install/uninstall no longer accepts sudo passwords over the API: `method: "system"` (alias `"sudo"`) runs `dpkg`/`apt-get` directly since the service executes as root; payloads are re-validated and staged under a private directory so package-manager argv contains only literal paths. `method: "user"` is unchanged.
- Plugin manifests may set `spec.autostart: false` to opt out of automatic startup (global `M3TAL_PLUGINS_AUTOSTART=0` also disables it).
- Plugin manifest `spec.command` and UI wildcard paths are validated before filesystem/exec use.

Release v0.27.0 includes 7 commits.

### 🎨 Web GUI & Dashboard
- **Merge pull request #177 from jakej985-rgb/feat/restore-standalone-gui-launcher** (`91c43040`): feat(packaging): restore standalone m3tal-gui app-window launcher
- **fix(gui-launcher): support API_PORT env and user gui.env override** (`8fb8298b`)
- **feat(packaging): restore standalone m3tal-gui app-window launcher** (`8cdb66ef`)

### 🐛 Bug Fixes & Stability
- **Merge pull request #178 from jakej985-rgb/fix/release-changelog-generator** (`ac87eaee`): fix(scripts): promote [Unreleased] notes and drop changelog boilerplate
- **fix(scripts): match optional v-prefix in changelog release headings** (`682e728a`)
- **fix(ci): drop [skip ci] from bump PR commits so changelog runs** (`0c50990c`)
- **fix(scripts): promote [Unreleased] notes and drop changelog boilerplate** (`e9464305`)

---

## [0.26.1] - 2026-12-20

### Overview & Release Highlights
Release v0.26.1 delivers updates across 2 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 📦 Packaging & Debian Distribution
- **Merge pull request #175 from jakej985-rgb/fix/pub-deb-catalog-poll** (`d642c908`):
  - *What Changed*: fix(ci): retry plugin catalog verification until Pages matches
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🐛 Bug Fixes & Stability
- **fix(ci): retry plugin catalog verification until Pages matches** (`3afe34df`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.26.0] - 2026-12-20

### Overview & Release Highlights
Release v0.26.0 delivers updates across 47 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🚀 New Features & Capabilities
- **refactor(system): parse GPU floats directly and reuse readTrimmed** (`85f09299`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **chore: apply changelog entry for PR 167** (`d32e62ad`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### ⚠️ Breaking Changes & Migrations
- **Merge pull request #150 from jakej985-rgb/codex/remove-mesh-cluster-mode** (`1932c751`):
  - *What Changed*: fix(catalog): remove retired mesh cluster mode
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(catalog): remove retired mesh cluster mode** (`2b8f6646`):
  - *What Changed*: Remove the cluster variant from the embedded catalog and plugin UI, route the mesh alias to m3tal-plugin-mesh, and keep Node installs on their own package.  🤖 Generated with Codebuff Co-Authored-By: Codebuff <noreply@codebuff.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(catalog): remove mesh cluster mode from generator and docs** (`6ad88432`):
  - *What Changed*: Drop the retired cluster variant from the catalog generator, update the validation fixture, and remove the current documentation references. The embedded catalog and GUI changes follow separately.  🤖 Generated with Codebuff Co-Authored-By: Codebuff <noreply@codebuff.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🏗️ Architecture & Core System Primitives
- **Merge pull request #171 from jakej985-rgb/feat/settings-api-token** (`042e74c2`):
  - *What Changed*: feat(settings): expose primary API token from store in settings
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **Merge branch 'main' into feat/settings-api-token** (`205dcee0`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **Merge pull request #169 from jakej985-rgb/feat/dynamic-plugin-catalog** (`34b19fd9`):
  - *What Changed*: feat(plugins): discover catalog from plugin.yaml manifests and APT index
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **feat(plugins): discover catalog from plugin.yaml manifests and APT index** (`727f6e05`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **Merge pull request #168 from jakej985-rgb/docs/update-m3tal-core-example-version** (`ec73370e`):
  - *What Changed*: docs: update stale m3tal-core core_version examples to 0.25.8
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **feat(settings): expose primary API token from store in settings** (`27c34994`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs: update stale m3tal-core core_version examples to 0.25.8** (`78b19bd2`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **chore: trigger-core-example-update helper workflow** (`7702b397`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🎨 Web GUI & Dashboard
- **docs: link the changelog guard from the development guide (#164)** (`cdfae152`):
  - *What Changed*: docs: link the changelog guard from the development guide
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs: link the changelog guard from the development guide** (`ba956aeb`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 📦 Packaging & Debian Distribution
- **Merge pull request #167 from jakej985-rgb/chore/neutral-package-icon** (`8a697c22`):
  - *What Changed*: * chore(packaging): use a neutral name for the package icon  Rename docs/goback_logo.svg to docs/m3tal_logo.svg, update the reference in scripts/build-deb.sh and packaging/nfpm.yaml, and drop godash-compose.yml from the archived repo layout note.  * chore: apply changelog entry for PR 167  * docs(changelog): note neutral package icon path  * ci: rerun pull request checks  ---------  Co-authored-by: github-actions[bot] <41898282+github-actions[bot]@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **chore(ci): scope go test and vet scripts to module packages** (`fbf6f335`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs(changelog): note neutral package icon path** (`509ba1b5`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **chore(packaging): use a neutral name for the package icon** (`2f5c6d5c`):
  - *What Changed*: Rename docs/goback_logo.svg to docs/m3tal_logo.svg, update the reference in scripts/build-deb.sh and packaging/nfpm.yaml, and drop godash-compose.yml from the archived repo layout note.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🐛 Bug Fixes & Stability
- **Merge pull request #173 from jakej985-rgb/fix/gpu-telemetry-and-cpu-cores** (`b889b764`):
  - *What Changed*: fix(system): fix GPU temp formatting, CPU core count, and AMD GPU detection
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(system): fix GPU temp formatting, CPU core count, and AMD GPU detection** (`101abbf2`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(settings): restore changelog entries and clean up review slop** (`9ad37207`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(settings): gate api_token exposure behind keys:manage scope** (`c1fd2ffb`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(scripts): guard cd with || exit 1** (`c48dd83f`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(plugins): address PR #169 review findings and add discovery tests** (`ac3db146`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix: restore command reference text and generator mode** (`6ef15c40`):
  - *What Changed*: Restore the two accidentally corrupted lines in the command reference and keep the catalog generator executable, matching main's file mode.  🤖 Generated with Codebuff Co-Authored-By: Codebuff <noreply@codebuff.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **chore: apply mesh-cluster removal patch (fix gzip step)** (`6db8a9a1`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **chore: apply mesh-cluster removal patch** (`97ba1f86`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🛠️ Developer Toolchains & CI/CD
- **refactor(settings): deduplicate test helpers and flatten loadAllSettings** (`b2e7e860`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **Merge pull request #170 from jakej985-rgb/chore/go-test-vet-scripts** (`249d1779`):
  - *What Changed*: chore(ci): scope go test and vet scripts to module packages
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **Merge branch 'main' into chore/go-test-vet-scripts** (`7387dc25`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs(changelog): document scoped Go test and vet scripts** (`6c10051d`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **Merge pull request #172 from jakej985-rgb/ci/add-m3tal-review** (`6bd1b72e`):
  - *What Changed*: ci: add m3tal-review PR review workflow
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci: add m3tal-review PR review workflow** (`8ffec0d3`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci: rerun pull request checks** (`df4f187e`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci: run the changelog check once per pull request (#161)** (`1e4be568`):
  - *What Changed*: Drop the pull_request_target trigger. The pull_request run already reports the check for old branches.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci: run the changelog check once per pull request** (`325cd109`):
  - *What Changed*: Drop the pull_request_target trigger. The old-branch test showed the pull_request run already reports the check, so the second trigger only made a duplicate run.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci: allow a skip-changelog label to opt out of the guard (#159)** (`9e864137`):
  - *What Changed*: The label suits a pull request with no user-facing effect. Label adds and removals re-run the check.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci: run the changelog check for old branches that lack the workflow (#158)** (`90d64de7`):
  - *What Changed*: Add pull_request_target so the check runs from the copy on main. Old branches without the workflow file now report the required check.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci: let a skip-changelog label opt out of the guard** (`54b32f35`):
  - *What Changed*: The label suits a pull request with no user-facing effect. The run then passes and posts a notice that it skipped. Label adds and removals re-run the check, so a wrong label can be taken off.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci: run the changelog check from the base branch too** (`1a2e06bd`):
  - *What Changed*: pull_request_target reads the workflow on main, so a pull request from an old branch without the workflow file still reports the required changelog check. pull_request stays, so this file's own pull request gets the check.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci: fail PRs that change user-facing code without a changelog bullet (#156)** (`691f3adc`):
  - *What Changed*: Add the changelog guard script and workflow. Docs, tests, agent notes, workflow metadata and release scripts are exempt.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci: fail PRs that change user-facing code without a changelog bullet** (`b62a37d0`):
  - *What Changed*: Add scripts/check_changelog.py and a Changelog Check workflow. The check diffs the pull request against its merge base and fails when user-facing files change without a new [Unreleased] bullet in CHANGELOG.md. Docs, tests, agent notes, workflow metadata and release scripts are ignored.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 📚 Documentation & Specifications
- **docs: say how to start the changelog check when it stays Expected (#166)** (`69eaef79`):
  - *What Changed*: docs: say how to start the changelog check when it stays Expected
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs: say how to start the changelog check when it stays Expected** (`a1be9202`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs: explain the changelog guard and the skip-changelog label (#163)** (`c5c436d4`):
  - *What Changed*: docs: explain the changelog guard and the skip-changelog label
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs: explain the changelog guard and the skip-changelog label** (`292be5b4`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.25.8] - 2026-12-09

### Overview & Release Highlights
Release v0.25.8 delivers updates across 2 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **docs(changelog): note pinned-key plugin catalog verification (#155)** (`c375b035`):
  - *What Changed*: PR #154 merged without its changelog bullet. Add it under [Unreleased] Fixed.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs(changelog): note pinned-key plugin catalog verification** (`52520d2c`):
  - *What Changed*: PR #154 merged without its changelog bullet. Add it under [Unreleased] Fixed, covering the pinned key check and the fallback to the built-in catalog.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.25.7] - 2026-12-09

### Overview & Release Highlights
Release v0.25.7 delivers updates across 7 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **test(plugins): cover list and tabs endpoints during plugin start and stop** (`42715a1a`):
  - *What Changed*: Guard the last unguarded read in GetAllSettings with SnapshotPlugin, and add a test that calls the plugin list and tabs handlers while a plugin starts and stops. With the guard removed, the race detector fails the new test.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🐛 Bug Fixes & Stability
- **fix(plugins): verify the signed plugin catalog (#154)** (`13445085`):
  - *What Changed*: Blocks unsigned and tampered catalog.json files, guards plugin instance state reads with the instance lock, and adds a race-detector test that starts, stops and rediscovers a plugin while the API endpoints read it.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(plugins): read manifest and state under the instance lock everywhere** (`772eb17c`):
  - *What Changed*: ListPlugins, GetPlugin and InstallPlugin still read inst.Manifest and existing.State without the instance lock. Match manifests through MatchesName, build the plugin list from SnapshotPlugin, and move the install running check into pluginRunning, which reads state through Snapshot. The race test now calls pluginRunning while the plugin starts, stops and is rediscovered.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(plugins): snapshot plugin state for list and tab endpoints** (`e73c7ead`):
  - *What Changed*: ListPlugins and GetAllTabs read instance state, capabilities, tabs and manifest fields without the instance mutex. Return the reported fields from SnapshotPlugin under the lock, so the list and tabs endpoints cannot read a state that another goroutine is changing.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(plugins): guard plugin state and reader swaps with the instance lock** (`db3191a9`):
  - *What Changed*: Auto-discovery and the API read and replaced PluginInstance state without the instance mutex, so the race detector flagged races between Discover, Stop and Start. Read state through Snapshot and replace the manifest, the stop flag, the pending map and the stdout reader under the mutex.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(plugins): verify the signed plugin catalog** (`9ca620db`):
  - *What Changed*: Reject unsigned or tampered catalog files and fall back to the built-in catalog. Pin the catalog signing key and log a rejection once per path so a bad file does not spam the journal.  Also fail the release when the catalog signature is missing, and verify that GitHub Pages serves the signed catalog after deploy.  🤖 Generated with Codebuff Co-Authored-By: Codebuff <noreply@codebuff.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🛠️ Developer Toolchains & CI/CD
- **ci: run Go tests with the race detector** (`787e80fa`):
  - *What Changed*: Run go test -race in the pull request job, so data races in the catalog cache and the signature verifier fail the PR instead of the release.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.25.6] - 2026-12-09

### Overview & Release Highlights
Release v0.25.6 delivers updates across 2 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### ⚠️ Breaking Changes & Migrations
- **docs: remove stale consolidated plugin refs and link GitHub Wiki** (`ffd2d9c1`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 📚 Documentation & Specifications
- **Merge pull request #153 from jakej985-rgb/docs/cleanup-stale-refs** (`e3aed058`):
  - *What Changed*: docs: remove stale consolidated plugin refs and link GitHub Wiki
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.25.5] - 2026-12-09

### Overview & Release Highlights
Release v0.25.5 delivers updates across 3 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 📦 Packaging & Debian Distribution
- **fix: install the package the plugin card asks for** (`a3389081`):
  - *What Changed*: Resolve system and user installs from the requested mode or package instead of the parent card, so the Node card cannot install the Mesh viewer .deb, and keep the root-gated system path testable without root.  Build the GUI install target once from the active mode, so the install name, package, archive, version and request all point at the mode package (e.g. mesh-node) instead of the card name. Match installed plugins by their mode package so an installed mesh-node gets its own update.  Retire the mesh cluster mode from the GUI fallback, the catalog generator and the docs, share pathWithinDir in validate, extend the catalog tests, and run the GUI install-target test in the deb CI job.  🤖 Generated with Codebuff Co-Authored-By: Codebuff <noreply@codebuff.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🐛 Bug Fixes & Stability
- **Merge pull request #152 from jakej985-rgb/fix/node-card-system-install** (`eaf54438`):
  - *What Changed*: fix: install the package the plugin card asks for
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🛠️ Developer Toolchains & CI/CD
- **ci: update GitHub Actions to Node 24 versions** (`6cdbf274`):
  - *What Changed*: Bump checkout to v7.0.1, setup-node to v7.2.0 and setup-go to v7.1.0. These versions run on Node 24, so the Node 20 deprecation warnings are gone. Remove the FORCE_JAVASCRIPT_ACTIONS_TO_NODE24 override.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.25.4] - 2026-12-02

### Overview & Release Highlights
Release v0.25.4 delivers updates across 6 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🛠️ Developer Toolchains & CI/CD
- **ci: pin one-off catalog signing workflow to current catalog [skip ci]** (`37c6274b`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci(sign): pin artifact action and pass expected hash via env [skip ci]** (`066c509f`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci(sign): accept whitespace and gzip catalog payloads [skip ci]** (`c49449a5`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **ci(sign): add one-off catalog signing workflow [skip ci]** (`ef7ec611`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 📚 Documentation & Specifications
- **Merge pull request #151 from jakej985-rgb/docs/wiki-user-manual** (`02891c44`):
  - *What Changed*: docs(wiki): add User Manual section
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs(wiki): add User Manual section** (`93d3b9bc`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.25.3] - 2026-11-29

### Overview & Release Highlights
Release v0.25.3 delivers updates across 2 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🛠️ Developer Toolchains & CI/CD
- **Merge pull request #149 from jakej985-rgb/docs/github-wiki** (`1e198023`):
  - *What Changed*: docs(wiki): add GitHub Wiki pages and sync workflow
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs(wiki): add GitHub Wiki pages and sync workflow** (`00b6a6f9`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.25.2] - 2026-11-11

### Overview & Release Highlights
Release v0.25.2 delivers updates across 7 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🚀 New Features & Capabilities
- **Apply 2 edits across 1 file** (`56b5e6e`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **Apply 3 edits across 1 file** (`d02a416`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **Apply 6 edits across 3 files** (`7a40daa`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **Apply 10 edits across 6 files** (`fe54c4d`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **Apply 8 edits across 2 files** (`b1b83b5`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🏗️ Architecture & Core System Primitives
- **security: harden API auth, plugin trust, and install paths** (`59ea38a`):
  - *What Changed*: Cross-validated against independent manual audit plus m3tal-review; residual findings reduced from 28 to 6 (all true/by-design).  Auth & transport: - Session cookie (m3tal_session) set on token auth; WS + plugin UI +   downloads authenticate via cookie/headers; ?token= query auth removed - Constant-time token compare; HTTP timeouts on server - Native TLS via M3TAL_TLS_CERT/M3TAL_TLS_KEY + plaintext warning - Plugin UI routes (/plugins/{name}/*) now behind auth middleware - WebSocket origins restricted (M3TAL_WS_ALLOWED_ORIGINS)  Plugin trust: - Discovery restricted to trusted dirs (no ./plugins); manifest name,   process_name, and command validated with containment checks - Dedicated scoped plugin runtime key replaces injected primary API key - spec.autostart: false per-plugin opt-out + M3TAL_PLUGINS_AUTOSTART=0 - Plugin env restricted to allowlist - Sanitize request paths and panic output before logging  Package management: - Remove sudo/password channel; dpkg/apt-get exec directly as root - Install payloads re-validated and staged to fixed private path so   privileged argv is literal; literal-vector dpkg-deb usage - KillProcess PID/comm guards; unsafe prctl replaced with   /proc/self/comm write  Permissions: - Legacy empty-scope API key permissions migrated once at startup;   parsePermissions fails closed on bad data  CI/CD: - All GitHub Actions pinned to commit SHAs - push-m3tal-api no longer embeds token in git remote URL; uses   guarded --force-with-lease  GUI: - Token kept in module memory only (no localStorage); ?token= page   param bootstraps session once; WS URLs carry no credentials  Docs updated across README, SECURITY, OPERATIONS, PLUGIN_AUTHORING, DIAGNOSTICS, ENVIRONMENT_VARIABLES, COMMAND_REFERENCE, CHANGELOG.  Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🐛 Bug Fixes & Stability
- **Merge pull request #148 from jakej985-rgb/security/hardening-audit-fixes** (`7fdc29e`):
  - *What Changed*: * security: harden API auth, plugin trust, and install paths  Cross-validated against independent manual audit plus m3tal-review; residual findings reduced from 28 to 6 (all true/by-design).  Auth & transport: - Session cookie (m3tal_session) set on token auth; WS + plugin UI +   downloads authenticate via cookie/headers; ?token= query auth removed - Constant-time token compare; HTTP timeouts on server - Native TLS via M3TAL_TLS_CERT/M3TAL_TLS_KEY + plaintext warning - Plugin UI routes (/plugins/{name}/*) now behind auth middleware - WebSocket origins restricted (M3TAL_WS_ALLOWED_ORIGINS)  Plugin trust: - Discovery restricted to trusted dirs (no ./plugins); manifest name,   process_name, and command validated with containment checks - Dedicated scoped plugin runtime key replaces injected primary API key - spec.autostart: false per-plugin opt-out + M3TAL_PLUGINS_AUTOSTART=0 - Plugin env restricted to allowlist - Sanitize request paths and panic output before logging  Package management: - Remove sudo/password channel; dpkg/apt-get exec directly as root - Install payloads re-validated and staged to fixed private path so   privileged argv is literal; literal-vector dpkg-deb usage - KillProcess PID/comm guards; unsafe prctl replaced with   /proc/self/comm write  Permissions: - Legacy empty-scope API key permissions migrated once at startup;   parsePermissions fails closed on bad data  CI/CD: - All GitHub Actions pinned to commit SHAs - push-m3tal-api no longer embeds token in git remote URL; uses   guarded --force-with-lease  GUI: - Token kept in module memory only (no localStorage); ?token= page   param bootstraps session once; WS URLs carry no credentials  Docs updated across README, SECURITY, OPERATIONS, PLUGIN_AUTHORING, DIAGNOSTICS, ENVIRONMENT_VARIABLES, COMMAND_REFERENCE, CHANGELOG.  Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>  * Apply 8 edits across 2 files  * Apply 10 edits across 6 files  * Apply 6 edits across 3 files  * Apply 3 edits across 1 file  * Apply 2 edits across 1 file  ---------  Co-authored-by: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.25.1] - 2026-11-10

### Overview & Release Highlights
Release v0.25.1 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### ⚠️ Breaking Changes & Migrations
- **chore: remove leftover Entire CLI hook template and checkpoint ref from changelog** (`6683b06`):
  - *What Changed*: Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.25.0] - 2026-11-10

### Overview & Release Highlights
Release v0.25.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **feat(api): request validation, permissions tests, and plugin host updates** (`9ebc9b2`):
  - *What Changed*: Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.24.7] - 2026-11-06

### Overview & Release Highlights
Release v0.24.7 delivers updates across 2 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 📚 Documentation & Specifications
- **Merge pull request #147 from jakej985-rgb/docs/ecosystem-overhaul** (`3fb8f4d`):
  - *What Changed*: docs: ecosystem-wide documentation overhaul
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs: ecosystem-wide documentation overhaul** (`88af6cc`):
  - *What Changed*: Rewrite user/operator docs to match implemented behavior (API v2 on port 5050, m3tal-api.service, state.db, plugin env injection, SIGHUP discovery) and add OPERATIONS, SECURITY, DEVELOPMENT, PLUGIN_AUTHORING, and RELEASE guides. Sync plugin catalog generator, GUI fallback catalog, audit capabilities, and agent docs with the real plugin protocol. Disclaim unimplemented M3TAL_PLUGINS_DIR and Core-side m3tal.shutdown.  Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.24.6] - 2026-11-05

### Overview & Release Highlights
Release v0.24.6 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🚀 New Features & Capabilities
- **⚡ Bolt: parallelize SystemMonitor poll requests (#146)** (`285a2de`):
  - *What Changed*: * ⚡ Bolt: parallelize SystemMonitor poll requests  fetchData awaited metrics, history, processes, and specs sequentially every 3.5s — wall-clock per refresh was the sum of all latencies. Promise.all collapses it to the slowest call; tab-conditional fetches resolve to null when skipped.  Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>  * chore: remove dead EventBus publish-subscribe code  core/events.EventBus had zero non-test callers — the live websocket path uses ChannelEventBus exclusively. Removing ~150 lines of dead code including its test file.  Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>  ---------  Co-authored-by: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.24.5] - 2026-11-05

### Overview & Release Highlights
Release v0.24.5 delivers updates across 2 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🚀 New Features & Capabilities
- **⚡ Bolt: polling-path performance batch (#145)** (`0c20e9a`):
  - *What Changed*: * perf(api): dedupe API key lookup on authenticated requests  Authenticate() called LookupAPIKey() and then ValidateAPIKey(), which re-ran the same SELECT internally — two identical queries per request, plus the last_used_at UPDATE. Extract RecordAPIKeyUsage() so the auth middleware stamps usage on the record it already holds.  Queries per authenticated request drop from 2 SELECTs (+1 UPDATE when stale) to 1 SELECT (+1 UPDATE when stale); on the common throttled path (last use <60s ago, e.g. dashboard polling) it halves DB round-trips.  Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>  * docs(journal): record auth double-lookup learning [skip ci]  * perf: batch of polling-path optimizations across API and GUI  Backend: - Cache plugin catalog responses for 30s (was: manifest discovery +   hundreds of .deb/CHANGELOG filesystem probes per 12s poll); invalidated   on install/uninstall/repo changes via InvalidateAptCache - Serve ListPlugins/buildPluginCatalog from the Manager's discovery   snapshot (refreshed by the 5s auto-discovery loop) instead of   rescanning plugin dirs per request - Cache apt-cache search results for 60s alongside the existing policy cache - Add chi Compress for JSON API responses (~5-10x smaller poll payloads) - Cache nvidia-smi results for 5s and inxi -m for process lifetime;   specs endpoint uses the cached GPU path too - Derive process memory percent from a single MemoryInfo read + one   VirtualMemory call instead of gopsutil's per-process double read - Log only errors and >200ms requests (polling emitted ~3 log lines/sec) - Immutable Cache-Control on fingerprinted /assets  Frontend: - Dashboard fires its 4 poll requests concurrently and fetches the   immutable version once instead of every 5s - fetchAPI gains a 30s AbortController timeout  Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>  * docs(journal): record polling-path optimization learnings [skip ci]  * fix(plugins): single stdout reader with ID demux for JSON-RPC calls  callLocked spawned a ReadBytes goroutine per call; on context timeout the goroutine survived and kept reading, leaking goroutines and racing the next call's reader — a late response could be consumed and discarded by the zombie, corrupting the following call.  A single readLoop goroutine now owns plugin stdout for the process lifetime and demuxes responses to pending callers by request ID. Calls are serialized by p.mu so at most one is in flight; ID-mismatched responses fall back to the sole pending call for compatibility with sloppy plugins. On stdout EOF/error all pending calls are failed immediately instead of hanging until context cancellation.  Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>  * docs(journal): record JSON-RPC reader demux learning [skip ci]  ---------  Co-authored-by: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🏗️ Architecture & Core System Primitives
- **⚡ Bolt: dedupe API key lookup on authenticated requests (#144)** (`d3b13b0`):
  - *What Changed*: * perf(api): dedupe API key lookup on authenticated requests  Authenticate() called LookupAPIKey() and then ValidateAPIKey(), which re-ran the same SELECT internally — two identical queries per request, plus the last_used_at UPDATE. Extract RecordAPIKeyUsage() so the auth middleware stamps usage on the record it already holds.  Queries per authenticated request drop from 2 SELECTs (+1 UPDATE when stale) to 1 SELECT (+1 UPDATE when stale); on the common throttled path (last use <60s ago, e.g. dashboard polling) it halves DB round-trips.  Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>  * docs(journal): record auth double-lookup learning [skip ci]  ---------  Co-authored-by: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.24.4] - 2026-11-05

### Overview & Release Highlights
Release v0.24.4 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 📦 Packaging & Debian Distribution
- **fix(ci): drop stale xdotool Recommends assertion from DEB compare step** (`a7f0883`):
  - *What Changed*: The strip-core refactor removed recommends: xdotool from both packagers; the CI assertion was left behind and failed silently (test produces no output). Verified locally that nfpm and dpkg-deb packages are identical.  Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.24.3] - 2026-11-05

### Overview & Release Highlights
Release v0.24.3 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **chore(plugins): rename samba-manager catalog entry to samba-nfs (#142)** (`72f88e9`):
  - *What Changed*: The Samba/NFS share plugin shipped as m3tal-samba-nfs (m3tal-plugins feat/samba-nfs-plugin). Update the built-in catalog, plugin alias map, GUI fallback list, catalog generator, roadmap doc, and agent docs to match the new name, package, process identity, and valid capabilities.  Generated with [Devin](https://devin.ai)  Co-authored-by: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.24.2] - 2026-11-05

### Overview & Release Highlights
Release v0.24.2 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🎨 Web GUI & Dashboard
- **refactor: strip core to web dashboard, system monitor, and plugin host (#141)** (`4f21b7e`):
  - *What Changed*: * docs: add comprehensive Docker and container orchestration guide  * refactor: strip core to web dashboard, system monitor, and plugin host  M3TAL Core is now only the embedded Web GUI, host/GPU telemetry, system monitor, settings/API keys, and the external plugin supervisor. All workload features (Docker, Compose, stacks, Traefik, VPN, agents, reconcile, doctor, queue, CLI/TUI/tray) are removed from core and left to external plugins.  - Delete cli/, pkg/client|config|output|cmdutil|registry|compose, and   core workload packages (agents, docker, doctor, networking,   orchestrator, preflight, queue, stack, traefik) - Slim API to core routes: version, system stats/metrics/health/   processes/specs/network, plugins, settings, repositories, API keys,   and the events WebSocket - Remove TUI plugin protocol (tui_widget, m3tal.render) and stale models - Reduce state store to API-key persistence; drop route/stack/middleware - Clean GUI of Docker/stack/VPN/maintenance calls and dead widgets - Build/package only m3tal-api; systemd unit no longer depends on Docker - Update .env.example, scripts, and docs to match the new boundary  Generated with [Devin](https://devin.ai)  Co-Authored-By: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>  ---------  Co-authored-by: Devin <158243242+devin-ai-integration[bot]@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.24.1] - 2026-11-05

### Overview & Release Highlights
Release v0.24.1 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🚀 New Features & Capabilities
- **⚡ Bolt: optimize disk partition label resolution in GetDiskPartitions (#140)** (`79ddc5b`):
  - *What Changed*: Batch scan /dev/disk/by-label once before partition inspection loop to eliminate repeated O(N*M) filesystem directory reads and os.Readlink syscalls on every metrics poll.  Co-authored-by: google-labs-jules[bot] <161369871+google-labs-jules[bot]@users.noreply.github.com> Co-authored-by: jakej985-rgb <224218482+jakej985-rgb@users.noreply.github.com>
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.24.0] - 2026-11-01

### Overview & Release Highlights
Release v0.24.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **feat(auth): Jellyfin-style API key manager and plugin sync (#139)** (`e3bf1d5`):
  - *What Changed*: * feat(auth): add Jellyfin-style API key manager with server generation and plugin inheritance  * fix(review): remediate auth validation, atomic file sync, test isolation, and key resolution  * fix(review): deduplicate auth token validation and unify primary key sync  * fix(review): isolate migrations, return ErrAPIKeyNotFound, and clean temp files  * style(plugins): format pkg/plugins/host.go with gofmt
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.23.0] - 2026-10-31

### Overview & Release Highlights
Release v0.23.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🚀 New Features & Capabilities
- **feat(agents): align push-gatekeeper for main releases and review-orchestrator for feature loop** (`7fe5586`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.22.0] - 2026-10-31

### Overview & Release Highlights
Release v0.22.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **feat(review): integrate multi-agent review engine and push gatekeeper hooks** (`512fab0`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.21.0] - 2026-10-31

### Overview & Release Highlights
Release v0.21.0 delivers updates across 7 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **Merge pull request #138 from jakej985-rgb/feat/plugin-dpkg-triggers** (`d67a6cc`):
  - *What Changed*: feat(packaging): add dpkg trigger support for plugins
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **feat(plugins): handle SIGHUP for immediate plugin rediscovery on dpkg triggers** (`2174c7d`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 📦 Packaging & Debian Distribution
- **fix(plugins): register SIGHUP handler in RunServer instead of package init** (`0c59b2b`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(plugins): register SIGHUP early and target systemd unit safely** (`35f93e8`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(packaging): prevent trigger restart cgroup termination and clean packaging files** (`8f7fd82`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **feat(packaging): add dpkg trigger support for plugins** (`86604de`):
  - *What Changed*: Register interest-noawait on /usr/lib/m3tal/plugins in packaging/nfpm.yaml and packaging/deb/DEBIAN/triggers. Add trigger handler in postinst scripts to restart m3tal services on plugin changes.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🐛 Bug Fixes & Stability
- **fix(plugins): initialize SIGHUP in init and reuse shared GlobalPluginManager** (`6ad17ec`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.20.7] - 2026-10-29

### Overview & Release Highlights
Release v0.20.7 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🐛 Bug Fixes & Stability
- **fix(plugins): preserve custom action payload fields** (`8c8d1de`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.20.6] - 2026-10-28

### Overview & Release Highlights
Release v0.20.6 delivers updates across 4 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🚀 New Features & Capabilities
- **Merge pull request #137 from jakej985-rgb/codex/mesh-pairing-download** (`d55fd6a`):
  - *What Changed*: fix(plugins): download the selected mode package
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 📦 Packaging & Debian Distribution
- **fix(plugins): prefer versioned package archives** (`7a79d58`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(plugins): find exact package archives** (`934a721`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(plugins): download the selected mode package** (`b26d1bc`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.20.5] - 2026-10-27

### Overview & Release Highlights
Release v0.20.5 delivers updates across 5 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🎨 Web GUI & Dashboard
- **fix(build): include process lock on macOS** (`866e0e0`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(deb): build API for AMD64 v1 baseline** (`0da3fe4`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 📦 Packaging & Debian Distribution
- **Merge pull request #136 from jakej985-rgb/codex/deb-cpu-compatibility** (`dbf023f`):
  - *What Changed*: fix(deb): build API for AMD64 v1 baseline
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(release): reject reused Debian versions** (`648a4a4`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(deb): address compatibility trail findings** (`b443104`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.20.4] - 2026-10-27

### Overview & Release Highlights
Release v0.20.4 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 📦 Packaging & Debian Distribution
- **docs: add Debian package CPU compatibility fix plan** (`a8621d0`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.20.3] - 2026-10-27

### Overview & Release Highlights
Release v0.20.3 delivers updates across 3 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🐛 Bug Fixes & Stability
- **Merge pull request #135 from jakej985-rgb/codex/fix-core-workflows** (`e54906f`):
  - *What Changed*: fix(ci): resolve release and catalog test failures
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **fix(ci): resolve release and catalog test failures** (`62d8aa9`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 📚 Documentation & Specifications
- **Update standardization_spec.md** (`4e1e2cc`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.20.2] - 2026-10-26

### Overview & Release Highlights
Release v0.20.2 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🐛 Bug Fixes & Stability
- **fix(plugins): add automatic dependency recovery on unmet dependencies** (`d9df72ee`):
  - *What Changed*: If low-level dpkg -i encounters unmet dependencies, automatically invoke sudo apt-get install -f -y to resolve, download, and configure missing dependencies directly from the APT keyring.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.20.1] - 2026-10-26

### Overview & Release Highlights
Release v0.20.1 resolves mode and package resolution for plugin installation across the Web GUI and daemon API, ensuring accurate targeting for multi-variant plugin packages like `m3tal-plugin-mesh`.

### 🐛 Bug Fixes & Improvements
- **fix(plugins): resolve mode and explicit package name targeting during installation**:
  - *What Changed*: Updated `gui/src/pages/Plugins.jsx` to pass `package` and `mode` from `getActiveMode(installTarget)` to `api.installPlugin`. Updated `api/plugins.go` `InstallPlugin` handler to parse `package` and `mode` payload fields and prioritize searching explicit package and mode target variations (`<package>`, `<mode>`, `<name>-<mode>`, `m3tal-<name>-<mode>`, `m3tal-plugin-<name>-<mode>`) when resolving the `.deb` archive.
  - *Why*: Multi-variant plugins (such as Mesh, Mesh Node, and Mesh Cluster) require targeted package identification rather than relying solely on the base plugin name during installation and mode switching.

---

## [0.20.0] - 2026-10-26

### Overview & Release Highlights
Release v0.20.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **feat(plugins): implement dynamic APT candidate discovery and repository management** (`da0eface`):
  - *What Changed*: - Eliminate hardcoded plugin versions from Core source code (api/plugins.go, gui/src/pages/Plugins.jsx) - Implement dynamic APT candidate version discovery in api/apt.go using apt-cache policy with in-memory caching and cache invalidation - Implement Plugin Repositories management API in api/repositories.go (GET/POST/DELETE repositories, POST refresh) and register routes in api/server.go - Add Plugin Repositories section to gui/src/pages/Settings.jsx with keyring status, release channel toggle, live discovered APT candidate table, and custom repository modal - Add Check for Updates live APT polling button to gui/src/pages/Plugins.jsx
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.19.1] - 2026-10-26

### Overview & Release Highlights
Release v0.19.1 enhances the plugin management ecosystem and runtime lifecycle, introducing seamless 1-click plugin updates with graceful termination and automatic restarts, multi-mode plugin variant selection for `m3tal-mesh`, and catalog synchronization for `docker-monitor` at v0.6.0.

### 🚀 Enhancements & Packaging
- **Docker Monitor Catalog Sync**:
  - Synchronized default catalog entry and fallback for `docker-monitor` to v0.6.0 (matching the active APT repository package release) ensuring accurate "Up to Date" status reporting.
- **Mesh Multi-Mode Selection**:
  - Added explicit mode selection (`cluster` for Full Peer, `mesh` for Viewer, `node` for Headless Sender) across API catalog and GUI with custom sub-labels, descriptions, and dynamic install/download routing.

### 🐛 Bug Fixes & Stability
- **fix(plugins): implement clean plugin update lifecycle with automatic restart and zero host downtime** (`23f62a1b`):
  - *What Changed*: Gracefully stops plugin subprocess before dpkg extraction to prevent ETXTBSY binary lock and stale code execution; automatically restarts running plugins with the newly installed version after package installation and manifest re-discovery; ensures zero host downtime for host telemetry, WebSocket streams, and independent plugins during upgrades.
  - *Why*: Eliminates binary lock errors during live package upgrades and ensures uninterrupted service.

---

## [0.19.0] - 2026-10-26

### Overview & Release Highlights
Release v0.19.0 introduces the **Dynamic Core Version System** and the **Smart Versioning Engine** for M3TAL Core and the Plugin Manager. It eliminates all hardcoded version labels across the platform, exposes canonical version endpoints, powers intelligent SemVer evaluation for external plugins with capability diff inspection, and enables 1-click plugin upgrades directly from the GUI.

### 🚀 New Features & Capabilities
- **Dynamic Core Version System**:
  - Implemented `pkg/version` package providing `GetVersion()` and `GetInfo()` with multi-tiered resolution: `/etc/m3tal/VERSION`, working directory paths, executable directory lookup, and fallback default.
  - Added public `/version` and `/api/v2/version` REST endpoints returning structured version metadata (`version`, `display`, `api_version`, `codename`).
  - Dynamic Web GUI integration in `gui/src/App.jsx`, `TopBarWidget.jsx`, and `Dashboard.jsx`, displaying live versioning (`v0.19.0`) and eliminating obsolete `v2.0` labels.
  - CLI version resolution in `cli/main.go` hooked directly into `pkg/version`.
- **Smart Versioning Engine for Plugins**:
  - Added `CompareSemVer` in `api/plugins.go` and SemVer evaluation in `GetPluginCatalog` to calculate `update_status` (`up_to_date`, `update_available`, `dev_ahead`), `update_type` (`patch`, `minor`, `major`, `dev`), and `capabilities_diff`.
  - Enriched Plugin Manager GUI (`gui/src/pages/Plugins.jsx`) with dynamic status badges, transition indicators (`vInstalled → vCatalog`), and capability diff tags highlighting new capabilities introduced in updated releases.
  - Upgraded Plugin Install Modal to support 1-click plugin upgrades with version transition details and customized action styling.

### 🏗️ Architecture & Core System Primitives
- **Debian Packaging & Systemd Integration**:
  - Staged `/etc/m3tal/VERSION` and `/usr/share/m3tal/VERSION` across Debian package generation (`scripts/build-deb.sh` and `packaging/nfpm.yaml`).
  - Automated version bump synchronization across `VERSION`, `gui/package.json`, `pkg/version/version.go`, and `CHANGELOG.md`.

### 🛡️ Governance & Agent Systems
- Added `plugin-widget-builder` governance agent and updated `plugin-director` orchestration flow for dashboard widget micro-frontends.

### 🧪 Tests & Quality Assurance
- Added unit tests in `api/version_test.go` and `pkg/version/version_test.go`.
- Added SemVer comparison tests in `api/plugins_test.go` (`TestCompareSemVer`).

---

## [0.18.0] - 2026-10-26

### Overview & Release Highlights
Release v0.18.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **feat(settings): implement dedicated settings page and dynamic plugin settings architecture** (`3e7cea8a`):
  - *What Changed*: Introduce dedicated Settings page with core host maintenance and preferences alongside dynamic registration and config dispatch for plugins declaring CapabilitySettings.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.17.0] - 2026-10-26

### Overview & Release Highlights
Release v0.17.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🎨 Web GUI & Dashboard
- **feat(gui): implement uniform modular block grid with strict multi-span multiples** (`0fe79f1c`):
  - *What Changed*: - Exact, uniform 1x1 base unit dimensions (H = 260px, W = 1 column in a 4-column responsive grid) - Pixel-identical 1x1 stat cards (CPU, RAM, GPU, Root Disk) with integrated VRAM badge and sparkline - Strict multi-span multiples: 1x1 (260px), 2x1 (260px), 4x2 (544px), and 4x3 (828px) - TopBarWidget and Edit Mode Banner hoisted above the modular grid as a full-width header - Grid container configured with auto-rows-[260px]
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.16.0] - 2026-10-26

### Overview & Release Highlights
Release v0.16.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🎨 Web GUI & Dashboard
- **feat(plugins): establish plugin widget ownership and decouple container fleet widget from core dashboard** (`5fdfa8a5`):
  - *What Changed*: - Decouple container fleet widget from DEFAULT_LAYOUT in core host dashboard - Dynamically mount docker-fleet widget via PluginWidgetSlot when provided by m3tal-docker - Standardize ui_widget capability and schema in plans/plugin/standardization_spec.md - Update plugin governance agents (.agents/agents/plugin-*) to enforce widget ownership, 4-column grid constraints, and optionality
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.15.0] - 2026-10-26

### Overview & Release Highlights
Release v0.15.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🎨 Web GUI & Dashboard
- **feat(gui): implement dashboard edit mode and grid layout persistence** (`bb5952b1`):
  - *What Changed*: - Add edit mode toggle (Edit Grid / Done Editing) in TopBarWidget - Implement reorder controls (move left/right) and hide action with amber toolbar across all widgets - Add drag-and-drop widget reordering and hidden widget management in Dashboard - Persist custom widget layout and visibility preferences in localStorage with reset option - Update WidgetCard, StatCardWidget, StorageDetailedWidget, FleetMiniOverview, NetworkSummary, EventLogWidget, and PluginWidgetSlot
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.14.0] - 2026-10-26

### Overview & Release Highlights
Release v0.14.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🎨 Web GUI & Dashboard
- **feat(dashboard): overhaul container fleet status overview and host network stats widget** (`c8ac2d19`):
  - *What Changed*: - Add color-coded status badges in FleetMiniOverview for healthy, action required, and crashed/version conflicts - Transform network summary into dedicated host network telemetry widget with interface list, IP assignments, and RX/TX bandwidth metrics - Introduce GET /api/v2/system/network endpoint and include network interfaces in DetailedStats
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.13.0] - 2026-10-26

### Overview & Release Highlights
Release v0.13.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🎨 Web GUI & Dashboard
- **feat(dashboard): modular 4-column widget grid and comprehensive storage management** (`4a7b9e44`):
  - *What Changed*: - introduce modular 4-column responsive grid layout on dashboard - add StatCardWidget, TopBarWidget, StorageDetailedWidget, and EventLogWidget - support dynamic plugin widgets with ui_widget capability and schema in protocol - implement safe USB drive unmount endpoint with protected system directory guards - filter mountpoint noise (docker, proc, sys, efi/boot) and group physical storage partitions
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.12.1] - 2026-10-26

### Overview & Release Highlights
Release v0.12.1 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **style: apply gofmt -s formatting to plugins_test.go and protocol.go** (`364ab6c8`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.12.0] - 2026-10-26

### Overview & Release Highlights
Release v0.12.0 delivers updates across 2 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🚀 New Features & Capabilities
- **feat(catalog): add m3tal-mesh cluster entry with segmented mode selector** (`87f686b`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 📦 Packaging & Debian Distribution
- **refactor(packaging): purge legacy stack templates, /docker symlink, and duplicate service** (`b793b9e`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.11.0] - 2026-10-24

### Overview & Release Highlights
Release v0.11.0 delivers updates across 2 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🎨 Web GUI & Dashboard
- **feat(gui): group Fleet and Compose plugins under Containers with top sub-tabs** (`ef20e9f`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🐛 Bug Fixes & Stability
- **fix(plugins): map roadmap aliases to plugin folders and synthesize changelog specs** (`93891bd`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.10.0] - 2026-10-24

### Overview & Release Highlights
Release v0.10.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **feat(plugins): enhance plugin catalog with roadmap specs, modern icons, and apt commands** (`69b283b`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.9.0] - 2026-10-24

### Overview & Release Highlights
Release v0.9.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🎨 Web GUI & Dashboard
- **feat(gui): implement dynamic plugin category grouping and top sub-tab switcher** (`e2d7de3`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.8.2] - 2026-10-24

### Overview & Release Highlights
Release v0.8.2 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 📚 Documentation & Specifications
- **docs(spec): document direct execution for canonical binaries and runtime symlinks** (`3fcaa5d`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.8.1] - 2026-10-24

### Overview & Release Highlights
Release v0.8.1 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🐛 Bug Fixes & Stability
- **fix(plugins): execute canonical binaries directly and prefer runtime directory for symlinks** (`18f1e74`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.8.0] - 2026-10-24

### Overview & Release Highlights
Release v0.8.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🎨 Web GUI & Dashboard
- **feat(plugins): implement dynamic plugin UI file server and iframe mounting** (`64d5fcf`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.7.0] - 2026-10-24

### Overview & Release Highlights
Release v0.7.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **feat(system): rename chrome processes to m3tal-chrome-* and differentiate renderers by client ID** (`ae6efe2`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.6.0] - 2026-10-24

### Overview & Release Highlights
Release v0.6.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🐛 Bug Fixes & Stability
- **feat(system): differentiate sandboxed zygote (SB) and fix crashpad process labeling** (`11e3f4d`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.5.0] - 2026-10-24

### Overview & Release Highlights
Release v0.5.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **feat(plugins): implement auto-sensing and auto-start for newly installed plugins** (`587a684`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.4.2] - 2026-10-24

### Overview & Release Highlights
Release v0.4.2 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🎨 Web GUI & Dashboard
- **refactor(cli): decouple plugin catalog generation and purge legacy tui_widget capability** (`96e251d`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.4.1] - 2026-10-24

### Overview & Release Highlights
Release v0.4.1 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🐛 Bug Fixes & Stability
- **fix(cli): add 'plugin catalog --export' command for CI release automation** (`f549cbe`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.4.0] - 2026-10-24

### Overview & Release Highlights
Release v0.4.0 delivers updates across 8 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **style(api): format Go files according to gofmt** (`4b2d3aad`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **feat(plugins): add plugin catalog & install endpoints and update plugin-author workflow** (`77a1c6d6`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **chore(ci): update plugin catalog repo reference to m3tal-plugins** (`df50ce09`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🎨 Web GUI & Dashboard
- **feat(gui): add changelog modal, deb download, and sudo install confirmation to plugins page** (`898fcdee`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs(plugins): require CHANGELOG.md across plugin spec and agent suite** (`82523dcc`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **feat(plugins): enforce canonical process naming m3tal-<process> across supervisor and agent suite** (`641ff4bb`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **docs(plugins): align agent suite and specs with m3tal-plugins monorepo and m3tal-apt-key signing** (`629db631`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.
- **feat(agents): add M3TAL plugin agent suite (director, auditor, author, tester, packager)** (`9fff7c6f`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.3.0] - 2026-10-23

### Overview & Release Highlights
Release v0.3.0 delivers updates across 1 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **feat(plugins)!: purge legacy plugin remnants and standardize on pkg/plugins.Manager** (`12e2850e`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.2.0] - 2026-10-23

### Overview & Release Highlights
Release v0.2.0 delivers updates across 2 commits, providing system orchestration primitives, Debian distribution, and ecosystem automation.

### 🏗️ Architecture & Core System Primitives
- **chore(plugins): purge bundled plugins from core and document plugin catalog/standardization spec (v0.1.19)** (`d4993650`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

### 🎨 Web GUI & Dashboard
- **feat(dashboard): integrate expandable host info & subsystem health into top bar, purge legacy deploy plugins & catalog (v0.1.20)** (`68c3294b`):
  - *What Changed*: Implemented changes described in commit.
  - *Why*: Enhanced system reliability, packaging compliance, or workflow automation.

---

## [0.1.1] - 2026-10-21

### Overview & Release Highlights
Release v0.1.1 establishes the automated release pipeline linking M3tal Core to M3tal-Hub and the central APT keyring repository.

### 📦 Packaging & Debian Distribution
- **feat(ci): auto-sync changelog and version to M3tal-Hub and publish deb to central APT repository** (`0e00b749`):
  - *What Changed*: Automated Debian package publishing via repository dispatch to `jakej985-rgb/m3tal-apt-key` and synchronized version/changelog updates to `M3tal-Hub/apps/manifest.yml`.
  - *Why*: Eliminates manual repo management and ensures seamless distribution across Debian/Ubuntu nodes.

### 🛠️ Developer Toolchains & CI/CD
- **chore: auto-bump version to v0.1.1 [skip ci]** (`cd15a049`):
  - *What Changed*: Incremented patch version following initial release tag setup.
  - *Why*: Synchronizes tags with GitHub release assets and package registry indices.

---

## [0.1.0] - 2026-10-20

### Overview & Release Highlights
Initial repository reset establishing clean v0.1.0 baseline for M3TAL Core — DEB-first infrastructure orchestration platform.

### 🚀 New Features & Capabilities
- **Core CLI & Orchestration Engine**:
  - *What Changed*: Native Go binary `m3tal` providing daemon management, plugin catalog integration, and container orchestration commands.
  - *Why*: Foundation CLI for homelab and edge infrastructure.
- **Embedded Web GUI**:
  - *What Changed*: Vite + React dashboard embedded directly into the control-plane binary and Debian distribution.
  - *Why*: Single-binary deployment with modern visual management console.
- **Debian Distribution & Systemd Integration**:
  - *What Changed*: Standardized packaging via `scripts/build-deb.sh` with systemd unit files (`m3tal.service`, `m3tal-api.service`).
  - *Why*: Production-grade Linux service management out of the box.
