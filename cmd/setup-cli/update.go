package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/KARENETT/server/internal/setup"
)

const binaryPath = "/usr/local/bin/setup-cli"
const releasesAPI = "https://api.github.com/repos/KARENETT/server/releases/latest"
const releasesBase = "https://github.com/KARENETT/server/releases/download/"

var updateHTTP = &http.Client{Timeout: 45 * time.Second}

var startupHTTP = &http.Client{Timeout: 2 * time.Second}

func fetch(client *http.Client, url string) (io.ReadCloser, error) {
	r, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	if r.StatusCode != http.StatusOK {
		r.Body.Close()
		return nil, fmt.Errorf("HTTP %d: %s", r.StatusCode, url)
	}
	return r.Body, nil
}

func versionNumber(v string) ([3]int, bool) {
	var n [3]int
	base, _, _ := strings.Cut(strings.TrimPrefix(v, "v"), "-")
	fields := strings.Split(base, ".")
	if len(fields) != 3 {
		return n, false
	}
	for i, s := range fields {
		x, e := strconv.Atoi(s)
		if e != nil || x < 0 || strconv.Itoa(x) != s {
			return n, false
		}
		n[i] = x
	}
	return n, true
}

func newer(local, remote string) bool {
	x, ok := versionNumber(local)
	if !ok {
		return false
	}
	y, ok := versionNumber(remote)
	if !ok {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return y[i] > x[i]
		}
	}
	return strings.Contains(local, "-") && !strings.Contains(remote, "-")
}

func latestRelease(client *http.Client) (string, error) {
	body, err := fetch(client, releasesAPI)
	if err != nil {
		return "", err
	}
	defer body.Close()
	var release struct {
		Tag string `json:"tag_name"`
	}
	if err = json.NewDecoder(io.LimitReader(body, 1<<20)).Decode(&release); err != nil {
		return "", err
	}
	v, ok := versionNumber(release.Tag)
	if !ok || release.Tag != fmt.Sprintf("v%d.%d.%d", v[0], v[1], v[2]) {
		return "", fmt.Errorf("неверный тег релиза: %q", release.Tag)
	}
	return release.Tag, nil
}

func autoUpdate(e *setup.Env, latest func() (string, error), install func(string) error, restart func() error) {
	tag, err := latest()
	if err != nil {
		fmt.Fprintf(e.Err, "Не удалось проверить обновления setup-cli: %v\n", err)
		return
	}
	if !newer(version, tag) {
		return
	}
	fmt.Fprintf(e.Out, "Обновление setup-cli: %s → %s\n", version, tag)
	if err := install(tag); err != nil {
		fmt.Fprintf(e.Err, "Не удалось обновить setup-cli: %v\n", err)
		return
	}
	if err := restart(); err != nil {
		fmt.Fprintf(e.Err, "Версия %s установлена, но не запустилась: %v\n", tag, err)
	}
}

func restartSetupCLI() error {
	return syscall.Exec(binaryPath, os.Args, os.Environ())
}

func update(e *setup.Env, apply bool) error {
	tag, err := latestRelease(updateHTTP)
	if err != nil {
		return err
	}
	if !newer(version, tag) {
		fmt.Fprintf(e.Out, "Установлена версия %s, последняя версия %s.\n", version, tag)
		return nil
	}
	fmt.Fprintf(e.Out, "Доступна версия %s.\n", tag)
	if !apply {
		return nil
	}
	if err := installTag(tag); err != nil {
		return err
	}
	fmt.Fprintf(e.Out, "Установлена версия %s. Запустите setup-cli снова, чтобы перейти на неё.\n", tag)
	return nil
}

func installTag(tag string) error {
	if runtime.GOOS != "linux" || (runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64") {
		return errors.New("поддерживается только Linux amd64 и arm64")
	}
	asset := "setup-cli-linux-" + runtime.GOARCH
	return installRelease(releasesBase+tag+"/", asset, binaryPath)
}

func installRelease(base, asset, target string) error {
	sums, err := fetch(updateHTTP, base+"SHA256SUMS")
	if err != nil {
		return err
	}
	defer sums.Close()
	text, err := io.ReadAll(io.LimitReader(sums, 64<<10))
	if err != nil {
		return err
	}
	var expected string
	for _, line := range strings.Split(string(text), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == asset {
			expected = fields[0]
			break
		}
	}
	if len(expected) != 64 {
		return errors.New("нет SHA-256 для бинарника")
	}
	src, err := fetch(updateHTTP, base+asset)
	if err != nil {
		return err
	}
	defer src.Close()
	file, err := os.CreateTemp(filepath.Dir(target), ".setup-cli-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(src, 64<<20))
	if err != nil {
		file.Close()
		return err
	}
	if size == 0 || size == 64<<20 || fmt.Sprintf("%x", hash.Sum(nil)) != expected {
		file.Close()
		return errors.New("контрольная сумма бинарника не совпала")
	}
	if err = file.Chmod(0755); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), target)
}
