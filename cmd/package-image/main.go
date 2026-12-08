package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"debug/elf"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

const (
	imageName = "jiangguan"
	// version 每次改动代码后加 1（v1.0 → v1.1 → v1.2），并同步 compose.yaml 的镜像和容器版本。
	version     = "v2.89"
	imageTag    = imageName + ":" + version
	archiveName = imageName + "-" + version + ".tar"
	gamePort    = "28647"
)

var (
	packageFile = regexp.MustCompile(`^jiangguan-v\d+\.\d+\.tar$`)
	oldRelease  = regexp.MustCompile(`^jiangguan(-duel)?-[0-9]{8}-[0-9]{6}([.-][0-9]{3})?$`)
)

func main() {
	if err := packageImage(); err != nil {
		fmt.Fprintln(os.Stderr, "打包失败", err)
		os.Exit(1)
	}
}

func packageImage() error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(root, "Dockerfile")); err != nil {
		return fmt.Errorf("请从江关对弈的项目目录执行: %w", err)
	}
	dist := filepath.Join(root, "dist")
	if err := os.MkdirAll(dist, 0755); err != nil {
		return err
	}
	resolved, err := filepath.EvalSymlinks(dist)
	if err != nil {
		return err
	}
	if rel, err := filepath.Rel(root, resolved); err != nil || rel != "dist" {
		return errors.New("dist 必须是项目中的打包目录")
	}

	stage, err := os.MkdirTemp(root, ".jiangguan-build-")
	if err != nil {
		return err
	}
	binaryPath := filepath.Join(stage, "jiangguan")
	stageArchive := filepath.Join(stage, archiveName)
	defer func() {
		_ = os.Remove(stageArchive)
		_ = os.Remove(binaryPath)
		_ = os.Remove(stage)
	}()

	goName := "go"
	if runtime.GOOS == "windows" {
		goName += ".exe"
	}
	build := exec.Command(filepath.Join(runtime.GOROOT(), "bin", goName), "build", "-buildvcs=false", "-trimpath", "-ldflags=-s -w", "-o", binaryPath, "./cmd/jiangguan")
	build.Dir = root
	build.Env = append(os.Environ(), "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		return fmt.Errorf("构建 linux/amd64: %w", err)
	}
	binary, err := os.ReadFile(binaryPath)
	if err != nil {
		return err
	}
	program, err := elf.NewFile(bytes.NewReader(binary))
	if err != nil {
		return fmt.Errorf("读取 Linux 可执行文件: %w", err)
	}
	if program.Machine != elf.EM_X86_64 {
		return errors.New("可执行文件架构不是 amd64")
	}
	for _, segment := range program.Progs {
		if segment.Type == elf.PT_INTERP {
			return errors.New("scratch 镜像需要静态链接的可执行文件")
		}
	}

	sum, err := writeImage(stageArchive, binary)
	if err != nil {
		return err
	}
	target := filepath.Join(dist, archiveName)
	if err := os.Rename(stageArchive, target); err != nil {
		return fmt.Errorf("发布镜像包: %w", err)
	}
	if err := cleanOldArchives(dist); err != nil {
		return fmt.Errorf("新镜像已生成，清理旧包失败: %w", err)
	}
	fmt.Printf("已生成 %s\nSHA-256 %s\n", target, sum)
	return nil
}

func writeImage(path string, executable []byte) (string, error) {
	var layer bytes.Buffer
	diff := sha256.New()
	compressed := gzip.NewWriter(&layer)
	rootfs := tar.NewWriter(io.MultiWriter(diff, compressed))
	if err := errors.Join(
		addEntry(rootfs, tar.Header{Name: "data/", Typeflag: tar.TypeDir, Mode: 0755, Uid: 10001, Gid: 10001}, nil),
		addEntry(rootfs, tar.Header{Name: "data/.keep", Mode: 0644, Uid: 10001, Gid: 10001}, nil),
		addEntry(rootfs, tar.Header{Name: "jiangguan", Mode: 0755, Uid: 10001, Gid: 10001}, executable),
		rootfs.Close(), compressed.Close(),
	); err != nil {
		return "", err
	}

	created := time.Now().UTC().Format(time.RFC3339)
	config, err := json.Marshal(map[string]any{
		"architecture": "amd64",
		"os":           "linux",
		"created":      created,
		"history":      []map[string]string{{"created": created, "created_by": "Build Jiangguan with Go"}},
		"rootfs":       map[string]any{"type": "layers", "diff_ids": []string{fmt.Sprintf("sha256:%x", diff.Sum(nil))}},
		"config": map[string]any{
			"User":         "10001:10001",
			"Entrypoint":   []string{"/jiangguan"},
			"Env":          []string{"LISTEN_ADDR=:" + gamePort, "DATA_DIR=/data"},
			"ExposedPorts": map[string]struct{}{gamePort + "/tcp": {}},
			"Volumes":      map[string]struct{}{"/data": {}},
			"Healthcheck": map[string]any{
				"Test":        []string{"CMD", "/jiangguan", "healthcheck"},
				"Interval":    30 * time.Second,
				"Timeout":     5 * time.Second,
				"StartPeriod": 5 * time.Second,
				"Retries":     3,
			},
		},
	})
	if err != nil {
		return "", err
	}
	configName := fmt.Sprintf("%x.json", sha256.Sum256(config))
	layerName := fmt.Sprintf("%x.tar.gz", sha256.Sum256(layer.Bytes()))
	manifest, err := json.Marshal([]map[string]any{{
		"Config": configName, "RepoTags": []string{imageTag}, "Layers": []string{layerName},
	}})
	if err != nil {
		return "", err
	}
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	archive := tar.NewWriter(io.MultiWriter(file, hash))
	if err := errors.Join(
		addEntry(archive, tar.Header{Name: configName, Mode: 0644}, config),
		addEntry(archive, tar.Header{Name: layerName, Mode: 0644}, layer.Bytes()),
		addEntry(archive, tar.Header{Name: "manifest.json", Mode: 0644}, manifest),
		archive.Close(), file.Close(),
	); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func addEntry(writer *tar.Writer, header tar.Header, data []byte) error {
	header.Size = int64(len(data))
	if err := writer.WriteHeader(&header); err != nil {
		return err
	}
	_, err := writer.Write(data)
	return err
}

func cleanOldArchives(dist string) error {
	entries, err := os.ReadDir(dist)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		path := filepath.Join(dist, name)
		if entry.Type().IsRegular() && name != archiveName && isPackage(name) {
			if err := os.Remove(path); err != nil {
				return err
			}
			continue
		}
		if !entry.IsDir() || !oldRelease.MatchString(name) {
			continue
		}
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
		if rel, err := filepath.Rel(dist, resolved); err != nil || rel != name {
			continue
		}
		files, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		hasPackage, generatedOnly := false, true
		for _, file := range files {
			child := file.Name()
			isArchive := isPackage(child)
			hasPackage = hasPackage || isArchive
			generatedOnly = generatedOnly && file.Type().IsRegular() &&
				(isArchive || child == "docker-compose.yml" || child == "compose.yaml" || child == "SHA256SUMS.txt")
		}
		if !hasPackage || !generatedOnly {
			continue
		}
		for _, file := range files {
			if err := os.Remove(filepath.Join(path, file.Name())); err != nil {
				return err
			}
		}
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return nil
}

func isPackage(name string) bool {
	if packageFile.MatchString(name) {
		return true
	}
	return name == "jiangguan-duel.tar" || (strings.HasPrefix(name, "jiangguan-duel_") &&
		(strings.HasSuffix(name, "_linux_amd64.tar") || strings.HasSuffix(name, "_linux_arm64.tar")))
}
