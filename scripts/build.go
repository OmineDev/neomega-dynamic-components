// Build a Go object archive for one of the OMG release targets.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Keep this profile in sync with the OMG builder used for this example release.
const (
	hostTags = "private,builder,secure"
	gcFlags  = "-l -linkshared -d=noopendefer=1"
)

var targets = []string{"linux/amd64", "windows/amd64", "darwin/arm64", "android/arm64"}

func selectTargets(name string) ([]string, error) {
	if name == "all" {
		return targets, nil
	}
	if name == "" {
		osName, arch := os.Getenv("OMG_TARGET_OS"), os.Getenv("OMG_TARGET_ARCH")
		if osName == "" {
			osName = runtime.GOOS
		}
		if arch == "" {
			arch = runtime.GOARCH
		}
		name = osName + "/" + arch
	}
	if name == "macos" {
		name = "darwin"
	}
	for _, target := range targets {
		osName, _, _ := strings.Cut(target, "/")
		if name == target || name == osName {
			return []string{target}, nil
		}
	}
	return nil, fmt.Errorf("没有 %s 对应的 OMG 发行目标，请选择 %s", name, strings.Join(targets, ", "))
}

// Resolve the SDK through the consumer module so both releases and local replacements work.
func selectToolchain(goCmd string) ([]string, error) {
	env := append(os.Environ(), "GO111MODULE=on", "GOWORK=off", "GOTOOLCHAIN=auto")
	list := exec.Command(goCmd, "list", "-mod=readonly", "-find", "-f", "{{.Module.Dir}}",
		"github.com/OmineDev/neomega-plugin-sdk/frame")
	list.Env, list.Stderr = env, os.Stderr
	dir, err := list.Output()
	if err != nil {
		return nil, fmt.Errorf("定位插件 SDK: %w", err)
	}
	data, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(dir)), ".go-version"))
	if err != nil {
		return nil, fmt.Errorf("读取 SDK 工具链版本: %w", err)
	}
	want := "go" + strings.TrimSpace(string(data))
	env = append(env, "GOTOOLCHAIN="+want)
	probe := exec.Command(goCmd, "env", "GOVERSION")
	probe.Env, probe.Stderr = env, os.Stderr
	version, err := probe.Output()
	if err != nil {
		return nil, fmt.Errorf("选择 SDK 要求的工具链 %s: %w", want, err)
	}
	if got := strings.TrimSpace(string(version)); got != want {
		return nil, fmt.Errorf("SDK 要求 %s，实际编译器为 %s", want, got)
	}
	fmt.Printf("SDK 工具链: %s\n", want)
	return env, nil
}

func build(goCmd string, env []string, target, pkg, out string) error {
	osName, arch, _ := strings.Cut(target, "/")
	if out == "" {
		name := filepath.Base(pkg) + ".a"
		out = filepath.Join("buildenv", osName+"-"+arch, name)
	}
	if err := os.MkdirAll(filepath.Dir(out), 0755); err != nil {
		return err
	}
	cmd := exec.Command(goCmd, "build", "-mod=readonly", "-buildmode=archive", "-buildvcs=false",
		"-trimpath", "-tags="+hostTags, "-gcflags="+gcFlags, "-o", out, pkg)
	cmd.Env = append(env, "GOOS="+osName, "GOARCH="+arch, "CGO_ENABLED=0", "GOAMD64=v1", "GOARM64=v8.0",
		"GOENV=off", "GOFLAGS=", "GOEXPERIMENT=")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	fmt.Printf("%s  →  %s\n", target, out)
	return cmd.Run()
}

func run() error {
	pkg := flag.String("package", "./repeater", "要编译的 Go 包")
	out := flag.String("out", "", "指定单个目标的归档输出路径")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "用法: build [选项] [linux|windows|macos|android|all]（默认本机平台）")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	selected, err := selectTargets(flag.Arg(0))
	if err != nil {
		return err
	}
	if len(selected) > 1 && *out != "" {
		return fmt.Errorf("all 会生成多个归档，不能共用一个 -out 路径")
	}
	goCmd := os.Getenv("GO")
	if goCmd == "" {
		goCmd = "go"
	}
	env, err := selectToolchain(goCmd)
	if err != nil {
		return err
	}
	for _, target := range selected {
		if err := build(goCmd, env, target, *pkg, *out); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
