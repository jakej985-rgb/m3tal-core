package system

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const amdPCIVendor = "0x1002"

var (
	pciSlotRe   = regexp.MustCompile(`^[0-9a-fA-F]{4}:[0-9a-fA-F]{2}:[0-9a-fA-F]{2}\.[0-9a-fA-F]$`)
	pciRevRe    = regexp.MustCompile(`\s*\(rev [0-9a-fA-F]+\)$`)
	radeonTagRe = regexp.MustCompile(`\[((?:Radeon|RX|Vega|FirePro)[^\]]*)\]`)
)

func getGPUStats() (usage float64, temp float64, memUsed float64, memTotal float64, model string) {
	if res, ok := getNvidiaGPUStats(); ok {
		return res.usage, res.temp, res.memUsed, res.memTotal, res.model
	}
	if res, ok := getAMDGPUStatsFromSysfs("/sys/class/drm", lookupPCIModel); ok {
		return res.usage, res.temp, res.memUsed, res.memTotal, res.model
	}
	if m := getGenericGPUModel(); m != "" {
		return 0, 0, 0, 0, m
	}
	return 0, 0, 0, 0, "No GPU Detected"
}

func getNvidiaGPUStats() (gpuStatsResult, bool) {
	cmd := exec.Command(
		"nvidia-smi",
		"--query-gpu=utilization.gpu,temperature.gpu,memory.used,memory.total,name",
		"--format=csv,noheader,nounits",
	)
	out, err := cmd.Output()
	if err != nil {
		return gpuStatsResult{}, false
	}
	parts := strings.Split(strings.TrimSpace(string(out)), ",")
	if len(parts) < 5 {
		return gpuStatsResult{}, false
	}
	var res gpuStatsResult
	res.usage = parseFloatField(parts[0])
	res.temp = parseFloatField(parts[1])
	res.memUsed = parseFloatField(parts[2])
	res.memTotal = parseFloatField(parts[3])
	res.model = strings.TrimSpace(parts[4])
	if res.model == "" {
		res.model = "NVIDIA GPU"
	}
	return res, true
}

// getAMDGPUStatsFromSysfs discovers AMD GPUs via Linux DRM sysfs and hwmon.
// It supports both amdgpu (usage, VRAM, temp) and legacy radeon (temp, model)
// without requiring rocm-smi.
func getAMDGPUStatsFromSysfs(drmDir string, resolveModel func(slot string) string) (gpuStatsResult, bool) {
	matches, err := filepath.Glob(filepath.Join(drmDir, "card[0-9]*", "device"))
	if err != nil || len(matches) == 0 {
		return gpuStatsResult{}, false
	}
	sort.Strings(matches)

	var fallback gpuStatsResult
	found := false

	for _, devDir := range matches {
		cardName := filepath.Base(filepath.Dir(devDir))
		if strings.Contains(cardName, "-") {
			continue
		}
		if !strings.EqualFold(readTrimmed(filepath.Join(devDir, "vendor")), amdPCIVendor) {
			continue
		}
		res := readAMDCard(devDir, resolveModel)
		if !found {
			fallback = res
			found = true
		}
		if res.memTotal > 0 || res.temp > 0 {
			return res, true
		}
	}
	return fallback, found
}

func readAMDCard(devDir string, resolveModel func(slot string) string) gpuStatsResult {
	var res gpuStatsResult
	if resolveModel != nil {
		slot := readUEValue(filepath.Join(devDir, "uevent"), "PCI_SLOT_NAME")
		if slot != "" {
			res.model = resolveModel(slot)
		}
	}
	if res.model == "" {
		res.model = "AMD GPU"
	}
	if v, ok := readFloatFile(filepath.Join(devDir, "gpu_busy_percent")); ok {
		res.usage = v
	}
	if v, ok := readFloatFile(filepath.Join(devDir, "mem_info_vram_used")); ok {
		res.memUsed = v / (1024 * 1024)
	}
	if v, ok := readFloatFile(filepath.Join(devDir, "mem_info_vram_total")); ok {
		res.memTotal = v / (1024 * 1024)
	}
	res.temp = readHWMonTemp(filepath.Join(devDir, "hwmon"))
	return res
}

func readHWMonTemp(hwmonDir string) float64 {
	inputs, err := filepath.Glob(filepath.Join(hwmonDir, "hwmon*", "temp*_input"))
	if err != nil || len(inputs) == 0 {
		return 0
	}
	sort.Strings(inputs)

	var firstValid float64
	for _, input := range inputs {
		raw, ok := readFloatFile(input)
		if !ok {
			continue
		}
		celsius := raw / 1000.0
		if celsius <= 0 || celsius > 150 {
			continue
		}
		if firstValid == 0 {
			firstValid = celsius
		}
		labelPath := strings.TrimSuffix(input, "_input") + "_label"
		if strings.EqualFold(readTrimmed(labelPath), "edge") {
			return celsius
		}
	}
	return firstValid
}

func lookupPCIModel(slot string) string {
	if !pciSlotRe.MatchString(slot) {
		return ""
	}
	out, err := exec.Command("lspci", "-s", slot).Output()
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(string(out))
	if line == "" {
		return ""
	}
	return parseLSPCIModel(line)
}

func getGenericGPUModel() string {
	out, err := exec.Command("lspci").Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, "VGA compatible controller:") ||
			strings.Contains(line, "3D controller:") ||
			strings.Contains(line, "Display controller:") {
			if model := parseLSPCIModel(line); model != "" {
				return model
			}
		}
	}
	return ""
}

func parseLSPCIModel(line string) string {
	idx := strings.Index(line, ": ")
	if idx < 0 {
		return ""
	}
	desc := strings.TrimSpace(line[idx+2:])
	desc = pciRevRe.ReplaceAllString(desc, "")
	desc = strings.TrimSpace(desc)

	if strings.Contains(desc, "Advanced Micro Devices") || strings.Contains(desc, "[AMD/ATI]") {
		if m := radeonTagRe.FindStringSubmatch(desc); len(m) == 2 {
			return "AMD " + strings.TrimSpace(m[1])
		}
		desc = strings.ReplaceAll(desc, "Advanced Micro Devices, Inc. [AMD/ATI]", "")
		desc = strings.ReplaceAll(desc, "Advanced Micro Devices, Inc.", "")
		desc = strings.TrimSpace(desc)
		if desc == "" {
			return "AMD GPU"
		}
		return "AMD " + desc
	}
	desc = strings.Replace(desc, "Intel Corporation ", "Intel ", 1)
	return strings.TrimSpace(desc)
}

func readTrimmed(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func parseFloatField(s string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0
	}
	return v
}

func readFloatFile(path string) (float64, bool) {
	s := readTrimmed(path)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func readUEValue(path, key string) string {
	content := readTrimmed(path)
	if content == "" {
		return ""
	}
	prefix := key + "="
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(line, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(line, prefix))
		}
	}
	return ""
}
