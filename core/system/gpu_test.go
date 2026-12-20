package system

import (
	"os"
	"path/filepath"
	"testing"
)

func writeSysfsFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestGetAMDGPUStatsFromSysfs_AMDGPU(t *testing.T) {
	drm := t.TempDir()
	dev := filepath.Join(drm, "card0", "device")

	writeSysfsFile(t, filepath.Join(dev, "vendor"), "0x1002\n")
	writeSysfsFile(t, filepath.Join(dev, "uevent"), "DRIVER=amdgpu\nPCI_SLOT_NAME=0000:01:00.0\n")
	writeSysfsFile(t, filepath.Join(dev, "gpu_busy_percent"), "42\n")
	writeSysfsFile(t, filepath.Join(dev, "mem_info_vram_used"), "1073741824\n")
	writeSysfsFile(t, filepath.Join(dev, "mem_info_vram_total"), "4294967296\n")
	writeSysfsFile(t, filepath.Join(dev, "hwmon", "hwmon0", "temp1_label"), "junction\n")
	writeSysfsFile(t, filepath.Join(dev, "hwmon", "hwmon0", "temp1_input"), "78000\n")
	writeSysfsFile(t, filepath.Join(dev, "hwmon", "hwmon0", "temp2_label"), "edge\n")
	writeSysfsFile(t, filepath.Join(dev, "hwmon", "hwmon0", "temp2_input"), "61000\n")

	res, ok := getAMDGPUStatsFromSysfs(drm, func(slot string) string {
		if slot == "0000:01:00.0" {
			return "AMD Radeon RX 580"
		}
		return ""
	})
	if !ok {
		t.Fatal("expected AMD GPU to be detected")
	}
	if res.model != "AMD Radeon RX 580" {
		t.Fatalf("unexpected model: %q", res.model)
	}
	if res.usage != 42 {
		t.Fatalf("expected usage 42, got %v", res.usage)
	}
	if res.temp != 61 {
		t.Fatalf("expected edge temp 61, got %v", res.temp)
	}
	if res.memUsed != 1024 || res.memTotal != 4096 {
		t.Fatalf("unexpected VRAM used/total: %v / %v", res.memUsed, res.memTotal)
	}
}

func TestGetAMDGPUStatsFromSysfs_LegacyRadeon(t *testing.T) {
	drm := t.TempDir()
	// Connector entry and Intel card should be ignored.
	writeSysfsFile(t, filepath.Join(drm, "card0-DP-1", "device", "vendor"), "0x1002\n")
	writeSysfsFile(t, filepath.Join(drm, "card0", "device", "vendor"), "0x8086\n")

	dev := filepath.Join(drm, "card1", "device")
	writeSysfsFile(t, filepath.Join(dev, "vendor"), "0x1002\n")
	writeSysfsFile(t, filepath.Join(dev, "uevent"), "DRIVER=radeon\nPCI_SLOT_NAME=0000:02:00.0\n")
	writeSysfsFile(t, filepath.Join(dev, "hwmon", "hwmon1", "temp1_input"), "54000\n")

	res, ok := getAMDGPUStatsFromSysfs(drm, func(slot string) string {
		return "AMD Radeon HD 7950"
	})
	if !ok {
		t.Fatal("expected legacy radeon GPU to be detected")
	}
	if res.model != "AMD Radeon HD 7950" {
		t.Fatalf("unexpected model: %q", res.model)
	}
	if res.temp != 54 {
		t.Fatalf("expected temp 54, got %v", res.temp)
	}
	if res.usage != 0 || res.memTotal != 0 {
		t.Fatalf("expected 0 usage/VRAM for legacy radeon, got %v/%v", res.usage, res.memTotal)
	}
}

func TestParseLSPCIModel(t *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{
			line: "01:00.0 VGA compatible controller: Advanced Micro Devices, Inc. " +
				"[AMD/ATI] Tahiti PRO [Radeon HD 7950/8950 OEM / R9 280]",
			want: "AMD Radeon HD 7950/8950 OEM / R9 280",
		},
		{
			line: "01:00.0 Display controller: Advanced Micro Devices, Inc. [AMD/ATI] Cedar (rev 00)",
			want: "AMD Cedar",
		},
		{
			line: "00:02.0 VGA compatible controller: Intel Corporation HD Graphics 530 (rev 06)",
			want: "Intel HD Graphics 530",
		},
	}
	for _, tc := range tests {
		if got := parseLSPCIModel(tc.line); got != tc.want {
			t.Errorf("parseLSPCIModel(%q) = %q, want %q", tc.line, got, tc.want)
		}
	}
}
