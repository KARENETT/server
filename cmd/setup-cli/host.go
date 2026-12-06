package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
)

func hostCard() [][2]string {
	host, _ := os.Hostname()
	rows := [][2]string{
		{"Хост", host},
		{"Система", firstMatchingValue("/etc/os-release", "PRETTY_NAME", "=")},
		{"Ядро", firstMatchingValue("/proc/sys/kernel/osrelease", "", "")},
		{"CPU", fmt.Sprintf("%s · %d логических CPU", runtime.GOARCH, runtime.NumCPU())},
	}
	if raw := firstMatchingValue("/proc/meminfo", "MemTotal", ":"); raw != "" {
		var memory uint64
		if _, err := fmt.Sscan(raw, &memory); err == nil {
			rows = append(rows, [2]string{"Память", fmt.Sprintf("%.1f GiB", float64(memory)/(1024*1024))})
		}
	}
	var disk syscall.Statfs_t
	if err := syscall.Statfs("/", &disk); err == nil {
		const gib = 1024 * 1024 * 1024
		rows = append(rows, [2]string{"Диск /", fmt.Sprintf("%.1f / %.1f GiB доступно", float64(disk.Bavail)*float64(disk.Bsize)/gib, float64(disk.Blocks)*float64(disk.Bsize)/gib)})
	}
	return rows
}

func firstMatchingValue(path, key, separator string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		line := scan.Text()
		if key == "" {
			return strings.TrimSpace(line)
		}
		left, right, found := strings.Cut(line, separator)
		if found && left == key {
			return strings.Trim(strings.TrimSpace(right), `"`)
		}
	}
	return ""
}
