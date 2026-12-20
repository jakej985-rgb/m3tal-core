#!/usr/bin/env python3
"""
M3TAL External Plugin Catalog Generator
Generates catalog.json for the m3tal-plugins repository.
"""
import argparse
import glob
import json
import os
import sys

DEFAULT_CATALOG = [
    {
        "name": "docker-monitor",
        "title": "Containers",
        "process_name": "m3tal-docker",
        "package_name": "m3tal-plugin-docker-monitor",
        "category": "Container Management",
        "description": "Docker container fleet monitor, log inspector, container lifecycle controls, and image pruning.",
        "capabilities": ["collector", "actions", "ui_view", "ui_widget", "settings"],
        "version": "0.8.1",
        "status": "available",
        "apt_command": "sudo apt install -y m3tal-plugin-docker-monitor",
    },
    {
        "name": "compose",
        "title": "Compose Editor",
        "process_name": "m3tal-compose",
        "package_name": "m3tal-plugin-compose",
        "category": "Container Management",
        "description": "Docker Compose visual editor, syntax validator, and multi-container stack lifecycle manager.",
        "capabilities": ["collector", "actions", "ui_view", "settings"],
        "version": "0.6.0",
        "status": "available",
        "apt_command": "sudo apt install -y m3tal-plugin-compose",
    },
    {
        "name": "mesh",
        "title": "Mesh Fleet",
        "process_name": "m3tal-mesh",
        "package_name": "m3tal-plugin-mesh",
        "category": "Networking & Fleet",
        "description": "Local network discovery, multi-node clustering, and telemetry federation across M3TAL workstations, servers, and NAS nodes.",
        "capabilities": ["collector", "actions", "ui_view", "settings"],
        "version": "0.5.0",
        "status": "available",
        "apt_command": "sudo apt install -y m3tal-plugin-mesh",
        "modes": [
            {
                "id": "mesh",
                "label": "Mesh",
                "sub_label": "Viewer",
                "description": "Reader and dashboard UI. Scans LAN to view and monitor other connected M3TAL nodes from your desktop.",
                "package_name": "m3tal-plugin-mesh",
                "apt_command": "sudo apt install -y m3tal-plugin-mesh",
                "process_name": "m3tal-mesh",
            },
            {
                "id": "node",
                "label": "Node",
                "sub_label": "Sender",
                "description": "Headless sender daemon. Broadcasts CPU, GPU, and disk metrics without running a GUI. Ideal for servers and NAS.",
                "package_name": "m3tal-plugin-mesh-node",
                "apt_command": "sudo apt install -y m3tal-plugin-mesh-node",
                "process_name": "m3tal-mesh-node",
            },
        ],
    },
    {
        "name": "samba-nfs",
        "title": "File Shares",
        "process_name": "m3tal-samba-nfs",
        "package_name": "m3tal-plugin-samba-nfs",
        "category": "File Sharing",
        "description": "Graphical Samba (SMB/CIFS) and NFS share manager: share provisioning, user credentials, guest permissions, active client monitoring, and network mounts.",
        "capabilities": ["collector", "actions", "ui_view", "settings"],
        "version": "0.1.0",
        "status": "developing",
    },
    {
        "name": "ai-engine",
        "title": "Local AI Assistant",
        "process_name": "m3tal-ai",
        "package_name": "m3tal-plugin-ai",
        "category": "Local AI & LLM",
        "description": "In-progress M3TAL assistant/RAG prototype. Not yet a complete installable Core plugin.",
        "capabilities": ["collector", "actions", "ui_view"],
        "status": "developing",
    },
    {
        "name": "stack-orchestrator",
        "title": "Compose Template DB",
        "process_name": "m3tal-stacks",
        "package_name": "m3tal-plugin-stacks",
        "category": "Compose Stacks",
        "description": "Planned curated database of verified Docker Compose templates, argument presets, and community stacks.",
        "capabilities": ["actions", "ui_view"],
        "status": "planned",
    },
    {
        "name": "smart-disk",
        "title": "Smart Disk Telemetry",
        "process_name": "m3tal-smart",
        "package_name": "m3tal-plugin-smart",
        "category": "Hardware Diagnostics",
        "description": "Planned drive health telemetry, NVMe wear life, S.M.A.R.T. self-tests, and temperature history.",
        "capabilities": ["collector", "ui_widget"],
        "status": "planned",
    },
    {
        "name": "traefik-gateway",
        "title": "Traefik Gateway",
        "process_name": "m3tal-traefik",
        "package_name": "m3tal-plugin-traefik",
        "category": "Networking & Proxy",
        "description": "Planned Traefik reverse proxy, automated TLS certificates, and dynamic routing manager.",
        "capabilities": ["actions", "ui_view", "settings"],
        "status": "planned",
    },
    {
        "name": "gluetun-vpn",
        "title": "VPN Tunnel",
        "process_name": "m3tal-vpn",
        "package_name": "m3tal-plugin-vpn",
        "category": "Network Privacy",
        "description": "Planned WireGuard/OpenVPN tunnel connectivity with container egress routing and leak protection.",
        "capabilities": ["collector", "actions", "ui_view", "settings"],
        "status": "planned",
    },
    {
        "name": "system-bench",
        "title": "System Benchmarks",
        "process_name": "m3tal-bench",
        "package_name": "m3tal-plugin-bench",
        "category": "Diagnostics",
        "description": "Planned one-click benchmarking for CPU multi-threading, GPU compute, and disk I/O throughput.",
        "capabilities": ["actions", "ui_view"],
        "status": "planned",
    },
]


def _parse_plugin_yaml_fallback(text):
    """Minimal stdlib parser for plugin.yaml metadata/spec when PyYAML is absent."""
    doc = {"metadata": {}, "spec": {"capabilities": [], "ui": {}}}
    section = None
    sub = None
    in_caps = False
    multiline_key = None
    multiline_indent = 0

    for raw in text.splitlines():
        if not raw.strip() or raw.lstrip().startswith("#"):
            continue
        indent = len(raw) - len(raw.lstrip(" "))
        stripped = raw.strip()

        if multiline_key and indent > multiline_indent:
            prev = doc["metadata"].get(multiline_key, "")
            doc["metadata"][multiline_key] = (prev + " " + stripped).strip()
            continue
        multiline_key = None

        if indent == 0 and stripped.endswith(":"):
            section = stripped[:-1]
            sub = None
            in_caps = False
            continue
        if section not in ("metadata", "spec"):
            continue

        if section == "spec" and indent == 2 and stripped.endswith(":"):
            key = stripped[:-1]
            in_caps = key == "capabilities"
            sub = "ui" if key == "ui" else None
            continue

        if in_caps and stripped.startswith("- "):
            doc["spec"]["capabilities"].append(stripped[2:].strip().strip("\"'"))
            continue
        if indent <= 2:
            in_caps = False

        if ":" not in stripped:
            continue
        k, v = stripped.split(":", 1)
        k = k.strip()
        v = v.strip().strip("\"'")

        if section == "metadata" and indent == 2:
            if v in ("", "|", ">"):
                if k == "description":
                    multiline_key = k
                    multiline_indent = indent
            else:
                doc["metadata"][k] = v
        elif section == "spec":
            if sub == "ui" and indent == 4:
                doc["spec"]["ui"][k] = v
            elif indent == 2 and v:
                doc["spec"][k] = v
    return doc


def _load_plugin_manifest(path):
    with open(path, encoding="utf-8") as f:
        text = f.read()
    try:
        import yaml

        return yaml.safe_load(text) or {}
    except ImportError:
        return _parse_plugin_yaml_fallback(text)


def discover_manifest_entries(repo_dirs):
    """Build catalog entries from <repo>/*/plugin.yaml (no hardcoded list)."""
    found = []
    for rdir in repo_dirs:
        for path in sorted(glob.glob(os.path.join(rdir, "*", "plugin.yaml"))):
            try:
                doc = _load_plugin_manifest(path)
            except Exception:
                continue
            meta = doc.get("metadata") or {}
            spec = doc.get("spec") or {}
            ui = spec.get("ui") or {}
            name = meta.get("name")
            if not name:
                continue
            pkg = meta.get("package_name") or f"m3tal-plugin-{name}"
            found.append({
                "name": name,
                "title": meta.get("title") or name,
                "process_name": spec.get("process_name") or f"m3tal-{name}",
                "package_name": pkg,
                "category": ui.get("category_title") or (ui.get("category") or "General").title(),
                "description": meta.get("description", ""),
                "capabilities": spec.get("capabilities") or [],
                "version": str(meta.get("version", "")),
                "status": "planned",
                "apt_command": f"sudo apt install -y {pkg}",
            })
    return found


def generate_catalog(output_path=None, search_dirs=None):
    entries = [dict(item) for item in DEFAULT_CATALOG]
    known = {e["name"] for e in entries} | {e.get("package_name") for e in entries}
    repo_dirs = [d for d in (".", "plugin-repo", "/home/m3tal/apps/m3tal-plugins") if os.path.isdir(d)]
    for e in discover_manifest_entries(repo_dirs):
        if e["name"] not in known and e["package_name"] not in known:
            entries.append(e)
            known.update({e["name"], e["package_name"]})
    if search_dirs is None:
        search_dirs = [
            ".",
            "plugin-repo",
            "/home/m3tal/apps/m3tal-plugins",
            "/home/m3tal/apps/m3tal-plugins/dist/packages",
        ]

    for entry in entries:
        package_name = entry.get("package_name", "")
        if not package_name:
            continue
        for sdir in search_dirs:
            if not os.path.isdir(sdir):
                continue
            debs = glob.glob(os.path.join(sdir, f"{package_name}_*.deb"))
            exact = os.path.join(sdir, f"{package_name}.deb")
            if not debs and os.path.isfile(exact):
                debs = [exact]
            if debs:
                entry["has_deb"] = True
                entry["deb_filename"] = os.path.basename(debs[0])
                entry["download_url"] = f"/api/v2/plugins/{entry['name']}/download"
                entry["status"] = "available"
                break

    content = json.dumps(entries, indent=2) + "\n"
    if output_path:
        out_dir = os.path.dirname(output_path)
        if out_dir:
            os.makedirs(out_dir, exist_ok=True)
        with open(output_path, "w", encoding="utf-8") as f:
            f.write(content)
        print(f"Generated plugin catalog with {len(entries)} items at {output_path}")
    else:
        sys.stdout.write(content)


def main():
    parser = argparse.ArgumentParser(description="Generate M3TAL external plugin catalog JSON")
    parser.add_argument("--output", "-o", help="Target output file path (e.g. plugin-repo/catalog.json)")
    args = parser.parse_args()
    generate_catalog(output_path=args.output)


if __name__ == "__main__":
    main()
